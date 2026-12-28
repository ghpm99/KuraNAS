package systemmonitor

import (
	"time"

	"nas-go/api/pkg/i18n"
)

const (
	heartbeatInterval  = time.Second
	freezeThreshold    = 3 * time.Second
	evidenceSourceSelf = "kuranas"
)

// watchHeartbeat beats once per second and reports every gap long enough to
// mean that the process, or the whole machine, stopped running. It never touches
// disk, network or database, which would make it freeze for other reasons.
func watchHeartbeat(stop <-chan struct{}, onFreeze func(lastBeat time.Time, resumedAt time.Time)) {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()

	lastBeat := time.Now()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
		beat := time.Now()
		if beat.Sub(lastBeat) >= freezeThreshold {
			onFreeze(lastBeat, beat)
		}
		lastBeat = beat
	}
}

func freezeEvidence(lastBeat time.Time, resumedAt time.Time) Evidence {
	return Evidence{
		ObservedAt:  resumedAt,
		Source:      evidenceSourceSelf,
		Description: i18n.Translate("SYSTEM_MONITOR_EVIDENCE_FREEZE", durationText(resumedAt.Sub(lastBeat))),
	}
}
