package autoshutdown

import "time"

// SettingsDto is both the response of GET /auto-shutdown/settings and the body
// of PUT /auto-shutdown/settings.
type SettingsDto struct {
	Enabled            bool   `json:"enabled"`
	Time               string `json:"time"`
	GracePeriodSeconds int    `json:"grace_period_seconds"`
	// NextRunAt is response-only: the next scheduled shutdown instant with the
	// server's UTC offset, null when the feature is disabled.
	NextRunAt *time.Time `json:"next_run_at"`
}

// SuggestedTimeDto reports a shutdown time derived from the median of recorded
// SHUTDOWN events. Available is false when there are too few samples to trust.
type SuggestedTimeDto struct {
	Available  bool   `json:"available"`
	Time       string `json:"time"`
	SampleSize int    `json:"sample_size"`
}

// StatusDto is the response of GET /auto-shutdown/status. ShutdownAt and
// SecondsRemaining are null unless State is "warning". PostponedReason is the
// translated explanation and is only filled when State is "postponed".
type StatusDto struct {
	State            string     `json:"state"`
	ShutdownAt       *time.Time `json:"shutdown_at"`
	SecondsRemaining *int       `json:"seconds_remaining"`
	PostponedReason  string     `json:"postponed_reason"`
}

func (s settingsState) toDto() SettingsDto {
	return SettingsDto{
		Enabled:            s.Enabled,
		Time:               s.Time,
		GracePeriodSeconds: s.GracePeriodSeconds,
	}
}

func (d SettingsDto) toState() settingsState {
	return settingsState{
		Enabled:            d.Enabled,
		Time:               d.Time,
		GracePeriodSeconds: d.GracePeriodSeconds,
	}
}

// LastRunDto is the response of GET /auto-shutdown/last-run. OccurrenceDay and
// ScheduledAt are null when Outcome is "none"; Message is already translated.
type LastRunDto struct {
	Outcome       string     `json:"outcome"`
	OccurrenceDay *string    `json:"occurrence_day"`
	ScheduledAt   *time.Time `json:"scheduled_at"`
	IsFailure     bool       `json:"is_failure"`
	Message       string     `json:"message"`
}

func (v RunVerdict) toDto(location *time.Location) LastRunDto {
	dto := LastRunDto{Outcome: v.Outcome, IsFailure: v.IsFailure(), Message: v.Message()}
	if v.Occurrence == nil {
		return dto
	}
	day := v.Occurrence.Day
	scheduledAt := v.Occurrence.ScheduledAt.In(location)
	dto.OccurrenceDay = &day
	dto.ScheduledAt = &scheduledAt
	return dto
}
