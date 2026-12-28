package systemmonitor

import (
	"time"

	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/pkg/i18n"
)

const (
	repeatedIncidentWindow    = time.Hour
	repeatedIncidentThreshold = 3
	repeatedAlertInterval     = 6 * time.Hour
	alertableIncidentAge      = time.Hour
	alertGroupKeyPrefix       = "system_monitor_"
)

var alwaysAlertedKinds = map[IncidentKind]bool{
	KindDiskError:          true,
	KindVolumeMissing:      true,
	KindUnexpectedShutdown: true,
}

var alertedWhenRepeatedKinds = map[IncidentKind]bool{
	KindFreeze:          true,
	KindLinkDown:        true,
	KindNetworkIsolated: true,
}

// alertPolicy decides which incidents become notifications. It is used by a
// single goroutine, the recorder's writer.
type alertPolicy struct {
	notifier          NotifierInterface
	now               func() time.Time
	startsByKind      map[IncidentKind][]time.Time
	lastAlertAtByKind map[IncidentKind]time.Time
}

func newAlertPolicy(notifier NotifierInterface, now func() time.Time) *alertPolicy {
	return &alertPolicy{
		notifier:          notifier,
		now:               now,
		startsByKind:      make(map[IncidentKind][]time.Time),
		lastAlertAtByKind: make(map[IncidentKind]time.Time),
	}
}

func (policy *alertPolicy) alert(incident Incident) error {
	if policy.notifier == nil || !policy.shouldAlert(incident) {
		return nil
	}
	screenTarget, err := notifications.NewScreenTarget(notifications.NotificationScreenSystemMonitor)
	if err != nil {
		return err
	}
	notificationType := notifications.NotificationTypeWarning
	if incident.Severity() == SeverityCritical {
		notificationType = notifications.NotificationTypeError
	}
	_, err = policy.notifier.GroupOrCreate(notifications.CreateNotificationDto{
		Type:     string(notificationType),
		Title:    i18n.GetMessage("SYSTEM_MONITOR_NOTIFICATION_TITLE"),
		Message:  policy.alertMessage(incident),
		GroupKey: alertGroupKeyPrefix + string(incident.Kind),
		Target:   &screenTarget,
	})
	if err != nil {
		return err
	}
	policy.lastAlertAtByKind[incident.Kind] = policy.now()
	return nil
}

func (policy *alertPolicy) alertMessage(incident Incident) string {
	if alwaysAlertedKinds[incident.Kind] {
		return incidentTitle(incident, policy.now())
	}
	return i18n.Translate("SYSTEM_MONITOR_NOTIFICATION_REPEATED",
		len(policy.startsByKind[incident.Kind]), incidentTitle(incident, policy.now()))
}

func (policy *alertPolicy) shouldAlert(incident Incident) bool {
	if incident.Kind == KindUnexpectedShutdown {
		return true
	}
	if policy.now().Sub(incident.StartedAt) > alertableIncidentAge {
		return false
	}
	if alwaysAlertedKinds[incident.Kind] {
		return true
	}
	if !alertedWhenRepeatedKinds[incident.Kind] {
		return false
	}
	return policy.countRecentStarts(incident) >= repeatedIncidentThreshold &&
		policy.now().Sub(policy.lastAlertAtByKind[incident.Kind]) >= repeatedAlertInterval
}

func (policy *alertPolicy) countRecentStarts(incident Incident) int {
	recentStarts := []time.Time{incident.StartedAt}
	for _, startedAt := range policy.startsByKind[incident.Kind] {
		isRecent := policy.now().Sub(startedAt) <= repeatedIncidentWindow
		if isRecent && !startedAt.Equal(incident.StartedAt) {
			recentStarts = append(recentStarts, startedAt)
		}
	}
	policy.startsByKind[incident.Kind] = recentStarts
	return len(recentStarts)
}
