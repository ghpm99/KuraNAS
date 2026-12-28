package systemmonitor

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"nas-go/api/pkg/applog"
)

const (
	systemLogReadInterval    = time.Minute
	systemLogReadTimeout     = 30 * time.Second
	systemLogFailuresAllowed = 5
	evidenceTolerance        = 30 * time.Second
	evidenceRetryAge         = 5 * time.Minute
	linkLossEventID          = 27
	adapterResetEventID      = 10400
)

var errSystemLogUnavailable = errors.New("system log unavailable")

// SystemLogEvent is one entry of the operating system log.
type SystemLogEvent struct {
	RecordID   int64
	Provider   string
	EventID    int
	Level      int
	OccurredAt time.Time
	Device     string
	Message    string
}

type eventSubject string

const (
	subjectDisk       eventSubject = "disk"
	subjectNetwork    eventSubject = "network"
	subjectPower      eventSubject = "power"
	subjectHardware   eventSubject = "hardware"
	subjectIrrelevant eventSubject = ""
)

var (
	diskProviderPrefixes = []string{
		"disk", "ntfs", "microsoft-windows-ntfs", "storahci", "stornvme", "storport", "iastor",
		"volmgr", "volsnap", "partmgr", "microsoft-windows-storagespaces", "nvme",
	}
	networkProviderPrefixes = []string{
		"microsoft-windows-ndis", "ndis", "netadaptercx", "tcpip", "microsoft-windows-dhcp", "netbt",
		"e1", "e2", "rt6", "rtwlan", "rtux", "rt25", "netw", "b57", "killer", "kfe", "athr", "bcm", "l2nd", "ax88",
	}
	hardwareProviderPrefixes = []string{"microsoft-windows-whea"}
	relevantPowerEventIDs    = []int{41, 42, 107, 109, 506, 507}
)

func (event SystemLogEvent) subject() eventSubject {
	provider := strings.ToLower(event.Provider)
	switch {
	case provider == strings.ToLower(kernelPowerProvider):
		if slices.Contains(relevantPowerEventIDs, event.EventID) {
			return subjectPower
		}
		return subjectIrrelevant
	case provider == "eventlog":
		return subjectPower
	case hasAnyPrefix(provider, diskProviderPrefixes):
		return subjectDisk
	case hasAnyPrefix(provider, networkProviderPrefixes):
		return subjectNetwork
	case hasAnyPrefix(provider, hardwareProviderPrefixes):
		return subjectHardware
	default:
		return subjectIrrelevant
	}
}

func (event SystemLogEvent) isLinkLoss() bool {
	return event.subject() == subjectNetwork && (event.EventID == linkLossEventID || event.EventID == adapterResetEventID)
}

func (event SystemLogEvent) evidence() Evidence {
	description := event.Message
	if firstLine, _, hasMoreLines := strings.Cut(event.Message, "\n"); hasMoreLines {
		description = strings.TrimSpace(firstLine)
	}
	origin := fmt.Sprintf("%s %d", event.Provider, event.EventID)
	if description == "" {
		description = origin
	}
	return Evidence{ObservedAt: event.OccurredAt, Source: origin, Description: description, RawText: event.Message}
}

func hasAnyPrefix(name string, prefixes []string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(name, prefix) })
}

// systemLogWatch copies the relevant entries of the operating system log to the
// incidents they explain.
type systemLogWatch struct {
	reader       SystemLogReaderInterface
	repository   RepositoryInterface
	recorder     *Recorder
	sources      *sourceRegistry
	now          func() time.Time
	lastRecordID int64
	recentEvents []SystemLogEvent
	failures     int
}

func (watch *systemLogWatch) isDisabled() bool {
	return watch.failures >= systemLogFailuresAllowed
}

func (watch *systemLogWatch) poll(ctx context.Context) {
	readCtx, cancel := context.WithTimeout(ctx, systemLogReadTimeout)
	defer cancel()

	err := watch.readNewEvents(readCtx)
	if err != nil {
		applog.Warn("system monitor: failed to copy the system log", "error", err.Error())
	}
	if errors.Is(err, errSystemLogUnavailable) {
		watch.countFailure()
		return
	}
	watch.failures = 0
	watch.sources.markAvailable(sourceSystemLog)
}

func (watch *systemLogWatch) countFailure() {
	watch.failures++
	if watch.isDisabled() {
		watch.sources.markUnavailable(sourceSystemLog, "SYSTEM_MONITOR_SOURCE_READ_FAILED")
	}
}

func (watch *systemLogWatch) readNewEvents(ctx context.Context) error {
	if _, _, err := watch.repository.GetState(); err != nil {
		return err
	}
	latestRecordID, err := watch.reader.LatestRecordID(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", errSystemLogUnavailable, err)
	}
	if latestRecordID < watch.lastRecordID {
		applog.Warn("system monitor: system log was cleared, there is a gap in the evidence",
			"last_read_record", watch.lastRecordID, "latest_record", latestRecordID)
		watch.lastRecordID = 0
	}
	newEvents := []SystemLogEvent{}
	if latestRecordID > watch.lastRecordID {
		newEvents, err = watch.reader.ReadAfter(ctx, watch.lastRecordID)
		if err != nil && !errors.Is(err, errUnreadableSystemLog) {
			return fmt.Errorf("%w: %w", errSystemLogUnavailable, err)
		}
		if err != nil {
			applog.ErrorWithStack("system monitor: skipping unreadable system log entries", err)
		}
	}
	if err := watch.recordEvents(newEvents); err != nil {
		return err
	}
	return watch.advanceTo(nextRecordID(newEvents, latestRecordID))
}

func nextRecordID(newEvents []SystemLogEvent, latestRecordID int64) int64 {
	if len(newEvents) == 0 {
		return latestRecordID
	}
	lastReadID := newEvents[len(newEvents)-1].RecordID
	if len(newEvents) >= windowsLogBatchSize {
		return lastReadID
	}
	return max(lastReadID, latestRecordID)
}

func (watch *systemLogWatch) advanceTo(recordID int64) error {
	if recordID == watch.lastRecordID {
		return nil
	}
	if err := watch.repository.UpdateLastEventRecordID(recordID); err != nil {
		return err
	}
	watch.lastRecordID = recordID
	return nil
}

func (watch *systemLogWatch) recordEvents(newEvents []SystemLogEvent) error {
	watch.recorder.Flush()
	for _, event := range newEvents {
		if err := watch.recordEvent(event); err != nil {
			return err
		}
	}
	watch.recorder.Flush()
	return watch.attachRecentEvidence(newEvents)
}

func (watch *systemLogWatch) recordEvent(event SystemLogEvent) error {
	if event.subject() == subjectDisk {
		diskName := event.Device
		if diskName == "" {
			diskName = event.Provider
		}
		watch.recorder.RecordRepeatable(KindDiskError, diskName, event.OccurredAt, event.OccurredAt, event.evidence())
		return nil
	}
	if !event.isLinkLoss() {
		return nil
	}
	hasLinkIncident, err := watch.repository.HasIncidentNear(KindLinkDown, event.OccurredAt, evidenceTolerance)
	if err != nil || hasLinkIncident {
		return err
	}
	watch.recorder.RecordFinished(KindLinkDown, event.Provider, event.OccurredAt, event.OccurredAt, event.evidence())
	return nil
}

func (watch *systemLogWatch) attachRecentEvidence(newEvents []SystemLogEvent) error {
	candidateEvents := append(watch.recentEvents, newEvents...)
	watch.recentEvents = nil
	for _, event := range candidateEvents {
		if event.subject() == subjectIrrelevant {
			continue
		}
		if err := watch.repository.AttachEvidenceNearby(event.evidence(), evidenceTolerance); err != nil {
			return err
		}
		if watch.now().Sub(event.OccurredAt) < evidenceRetryAge {
			watch.recentEvents = append(watch.recentEvents, event)
		}
	}
	return nil
}
