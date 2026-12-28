package systemmonitor

import (
	"context"
	"sync"
	"time"

	"nas-go/api/pkg/i18n"
)

const (
	linkCheckInterval      = time.Second
	gatewayCheckInterval   = 2 * time.Second
	gatewayAnswerTimeout   = 1500 * time.Millisecond
	gatewayFailuresAllowed = 2
	gatewayCheckGapAllowed = gatewayCheckInterval + gatewayAnswerTimeout + time.Second
)

// networkWatch turns the checks of the active network interface into link-down
// and network-isolated incidents.
type networkWatch struct {
	probe    NetworkProbeInterface
	recorder *Recorder
	sources  *sourceRegistry

	mu                sync.Mutex
	interfaceName     string
	isLinkDown        bool
	hasGatewayReplied bool
	gatewayFailures   int
	firstFailureAt    time.Time
	lastGatewayCheck  time.Time
}

func newNetworkWatch(probe NetworkProbeInterface, recorder *Recorder, sources *sourceRegistry) *networkWatch {
	return &networkWatch{probe: probe, recorder: recorder, sources: sources}
}

func (watch *networkWatch) checkLink(checkedAt time.Time) {
	watch.mu.Lock()
	defer watch.mu.Unlock()

	if !watch.isLinkDown {
		watch.followActiveInterface()
	}
	if watch.interfaceName == "" {
		watch.sources.markUnavailable(sourceNetworkLink, "SYSTEM_MONITOR_SOURCE_NO_NETWORK_INTERFACE")
		return
	}
	isLinkUp, err := watch.probe.IsLinkUp(watch.interfaceName)
	if err != nil {
		watch.sources.markUnavailable(sourceNetworkLink, "SYSTEM_MONITOR_SOURCE_READ_FAILED")
		return
	}
	watch.sources.markAvailable(sourceNetworkLink)
	watch.isLinkDown = !isLinkUp
	if isLinkUp {
		watch.recorder.Close(KindLinkDown, watch.interfaceName, checkedAt)
		return
	}
	watch.forgetGatewayFailures()
	watch.recorder.Close(KindNetworkIsolated, watch.interfaceName, checkedAt)
	watch.recorder.Open(KindLinkDown, watch.interfaceName, checkedAt, Evidence{
		ObservedAt:  checkedAt,
		Source:      evidenceSourceSelf,
		Description: i18n.Translate("SYSTEM_MONITOR_EVIDENCE_LINK_DOWN", watch.interfaceName),
	})
}

func (watch *networkWatch) followActiveInterface() {
	activeName, err := watch.probe.ActiveInterfaceName()
	if err != nil || activeName == watch.interfaceName {
		return
	}
	watch.interfaceName = activeName
	watch.hasGatewayReplied = false
	watch.forgetGatewayFailures()
}

func (watch *networkWatch) checkGateway(ctx context.Context, startedAt time.Time, now func() time.Time) {
	answerCtx, cancel := context.WithTimeout(ctx, gatewayAnswerTimeout)
	defer cancel()
	isReachable, err := watch.probe.IsGatewayReachable(answerCtx)
	finishedAt := now()

	watch.mu.Lock()
	defer watch.mu.Unlock()

	wasInterrupted := !watch.lastGatewayCheck.IsZero() && finishedAt.Sub(watch.lastGatewayCheck) > gatewayCheckGapAllowed
	watch.lastGatewayCheck = finishedAt
	switch {
	case err != nil:
		watch.sources.markUnavailable(sourceGateway, "SYSTEM_MONITOR_SOURCE_NO_GATEWAY")
	case isReachable:
		watch.hasGatewayReplied = true
		watch.sources.markAvailable(sourceGateway)
		watch.forgetGatewayFailures()
		watch.recorder.Close(KindNetworkIsolated, watch.interfaceName, finishedAt)
	case !watch.hasGatewayReplied:
		watch.sources.markUnavailable(sourceGateway, "SYSTEM_MONITOR_SOURCE_GATEWAY_SILENT")
	case watch.isLinkDown || wasInterrupted || watch.recorder.WasFrozenDuring(startedAt, finishedAt):
		watch.forgetGatewayFailures()
	default:
		watch.countGatewayFailure(startedAt)
	}
}

func (watch *networkWatch) countGatewayFailure(failedAt time.Time) {
	if watch.gatewayFailures == 0 {
		watch.firstFailureAt = failedAt
	}
	watch.gatewayFailures++
	if watch.gatewayFailures <= gatewayFailuresAllowed {
		return
	}
	watch.recorder.Open(KindNetworkIsolated, watch.interfaceName, watch.firstFailureAt, Evidence{
		ObservedAt:  failedAt,
		Source:      evidenceSourceSelf,
		Description: i18n.Translate("SYSTEM_MONITOR_EVIDENCE_GATEWAY_SILENT", watch.gatewayFailures),
	})
}

func (watch *networkWatch) forgetGatewayFailures() {
	watch.gatewayFailures = 0
}
