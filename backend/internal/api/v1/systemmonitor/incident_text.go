package systemmonitor

import (
	"fmt"
	"time"

	"nas-go/api/pkg/i18n"
)

const incidentInstantLayout = "02/01 15:04:05"

func durationText(duration time.Duration) string {
	wholeSeconds := int(duration.Round(time.Second).Seconds())
	hours, minutes, seconds := wholeSeconds/3600, wholeSeconds%3600/60, wholeSeconds%60
	switch {
	case hours > 0:
		return fmt.Sprintf("%d h %d min", hours, minutes)
	case minutes > 0:
		return fmt.Sprintf("%d min %d s", minutes, seconds)
	default:
		return fmt.Sprintf("%d s", seconds)
	}
}

func incidentTitle(incident Incident, now time.Time) string {
	lasting := durationText(incident.durationAt(now))
	switch incident.Kind {
	case KindFreeze:
		return i18n.Translate("SYSTEM_MONITOR_INCIDENT_FREEZE", lasting)
	case KindLinkDown:
		return i18n.Translate("SYSTEM_MONITOR_INCIDENT_LINK_DOWN", incident.Component, lasting)
	case KindNetworkIsolated:
		return i18n.Translate("SYSTEM_MONITOR_INCIDENT_NETWORK_ISOLATED", incident.Component, lasting)
	case KindDiskError:
		return i18n.Translate("SYSTEM_MONITOR_INCIDENT_DISK_ERROR", incident.Component)
	case KindVolumeMissing:
		return i18n.Translate("SYSTEM_MONITOR_INCIDENT_VOLUME_MISSING", incident.Component, lasting)
	case KindSlowRequest:
		return i18n.Translate("SYSTEM_MONITOR_INCIDENT_SLOW_REQUEST", incident.Component, durationText(incident.PeakDuration))
	default:
		return i18n.Translate("SYSTEM_MONITOR_INCIDENT_UNEXPECTED_SHUTDOWN", incident.StartedAt.Local().Format(incidentInstantLayout))
	}
}
