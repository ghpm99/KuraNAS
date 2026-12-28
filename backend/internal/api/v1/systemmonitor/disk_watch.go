package systemmonitor

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"nas-go/api/internal/roots"
	"nas-go/api/pkg/i18n"
)

// diskWatch records the disk failures other parts of the system run into. It
// never reads a disk by itself, so it does not wake one up.
type diskWatch struct {
	recorder *Recorder
	now      func() time.Time
}

// ObserveError records err when it is a failure of the disk itself, not a
// missing file or a denied permission.
func (watch *diskWatch) ObserveError(err error) {
	var systemCode syscall.Errno
	if !errors.As(err, &systemCode) || !diskFailureCodes[systemCode] {
		return
	}
	failedPath := pathOfError(err)
	if failedPath == "" {
		return
	}
	failedAt := watch.now()
	watch.recorder.RecordRepeatable(KindDiskError, diskNameOf(failedPath), failedAt, failedAt, Evidence{
		ObservedAt:  failedAt,
		Source:      evidenceSourceSelf,
		Description: i18n.Translate("SYSTEM_MONITOR_EVIDENCE_DISK_ERROR", filepath.Base(failedPath)),
		RawText:     systemCode.Error(),
	})
}

// ObserveRoots records the enabled roots that became unavailable and the ones
// that came back.
func (watch *diskWatch) ObserveRoots(available []roots.Root, missing []roots.Root) {
	observedAt := watch.now()
	missingNames := make([]string, 0, len(missing))
	for _, root := range missing {
		missingNames = append(missingNames, root.Label)
		watch.recorder.Open(KindVolumeMissing, root.Label, observedAt, Evidence{
			ObservedAt:  observedAt,
			Source:      evidenceSourceSelf,
			Description: i18n.Translate("SYSTEM_MONITOR_EVIDENCE_VOLUME_MISSING", root.Label),
		})
	}
	for _, component := range watch.recorder.OngoingComponents(KindVolumeMissing) {
		if !slices.Contains(missingNames, component) {
			watch.recorder.Close(KindVolumeMissing, component, observedAt)
		}
	}
}

func pathOfError(err error) string {
	var pathError *fs.PathError
	if errors.As(err, &pathError) {
		return pathError.Path
	}
	var linkError *os.LinkError
	if errors.As(err, &linkError) {
		return linkError.New
	}
	return ""
}

func diskNameOf(path string) string {
	if owner, isOwned := roots.OwnerOf(path); isOwned && owner.Label != "" {
		return owner.Label
	}
	if volumeName := filepath.VolumeName(path); volumeName != "" {
		return volumeName
	}
	return string(filepath.Separator)
}
