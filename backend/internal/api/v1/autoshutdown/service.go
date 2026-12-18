package autoshutdown

import (
	"errors"
	"fmt"
	"time"

	"nas-go/api/pkg/applog"
)

// ErrInvalidSettingsRequest flags a request with a malformed time or an
// out-of-range grace period.
var ErrInvalidSettingsRequest = errors.New("autoshutdown: invalid settings request")

var ErrGracePeriodOutOfRange = errors.New("autoshutdown: grace period out of range")

type Service struct {
	repository       RepositoryInterface
	nowFn            func() time.Time
	location         *time.Location
	processStartedAt time.Time
}

func NewService(repository RepositoryInterface) *Service {
	return &Service{repository: repository, nowFn: time.Now, location: time.Local, processStartedAt: time.Now()}
}

// WithProcessStartedAt sets the instant the server process started, which the
// run diagnosis compares against the instant the shutdown command was issued.
func (s *Service) WithProcessStartedAt(processStartedAt time.Time) *Service {
	s.processStartedAt = processStartedAt
	return s
}

func (s *Service) loadSettings() (settingsState, error) {
	document, found, err := s.repository.GetSettingsDocument()
	if err != nil {
		return settingsState{}, err
	}
	if !found {
		return defaultSettings(), nil
	}
	return decodeSettings(document)
}

func (s *Service) GetSettings() (SettingsDto, error) {
	settings, err := s.loadSettings()
	if err != nil {
		return SettingsDto{}, err
	}
	return s.dtoWithNextRun(settings), nil
}

func (s *Service) UpdateSettings(dto SettingsDto) (SettingsDto, error) {
	normalizedTime, err := normalizeTime(dto.Time)
	if err != nil {
		return SettingsDto{}, fmt.Errorf("%w: time", ErrInvalidSettingsRequest)
	}
	if !isGracePeriodInRange(dto.GracePeriodSeconds) {
		return SettingsDto{}, ErrGracePeriodOutOfRange
	}

	settings := dto.toState()
	settings.Time = normalizedTime
	settings = settings.withDefaults()
	settings.ScheduleChangedAt = scheduleChangedAtAfterUpdate(s.previousSettingsOrDefault(), settings, s.nowFn())

	document, err := encodeSettings(settings)
	if err != nil {
		return SettingsDto{}, err
	}
	if err := s.repository.UpsertSettingsDocument(document); err != nil {
		return SettingsDto{}, err
	}
	return s.dtoWithNextRun(settings), nil
}

func (s *Service) previousSettingsOrDefault() settingsState {
	previous, err := s.loadSettings()
	if err != nil {
		applog.ErrorWithStack("autoshutdown: failed to read previous settings", err)
		return defaultSettings()
	}
	return previous
}

func (s *Service) SuggestedTime() (SuggestedTimeDto, error) {
	medianSeconds, sampleSize, err := s.repository.GetShutdownTimeMedian()
	if err != nil {
		return SuggestedTimeDto{}, err
	}
	if sampleSize < minSampleSize {
		return SuggestedTimeDto{Available: false, SampleSize: sampleSize}, nil
	}
	return SuggestedTimeDto{
		Available:  true,
		Time:       secondsToTime(medianSeconds),
		SampleSize: sampleSize,
	}, nil
}

// DueShutdown describes one evaluation of the schedule. Day is the date
// ("2006-01-02") of the scheduled occurrence that is due, which can be the
// previous calendar day when the due window crosses midnight.
//
// IsInEvaluationWindow is true from evaluationLeadTime before the scheduled
// time until dueWindow after it, even while IsDue is still false; Day and
// ScheduledAt identify the occurrence in that window.
type DueShutdown struct {
	IsDue                bool
	IsInEvaluationWindow bool
	Day                  string
	ScheduledAt          time.Time
	GraceSeconds         int
}

const (
	dueWindow          = 10 * time.Minute
	evaluationLeadTime = 2 * time.Minute
	dayLayout          = "2006-01-02"
	timeOfDayLayout    = "15:04"
)

// DueNow reports whether now lies within dueWindow after the scheduled time of
// today's or yesterday's occurrence, so a missed tick or a window crossing
// midnight still fires.
func (s *Service) DueNow(now time.Time) (DueShutdown, error) {
	settings, err := s.loadSettings()
	if err != nil {
		return DueShutdown{}, err
	}
	if !settings.Enabled {
		return DueShutdown{}, nil
	}
	scheduledClock, err := time.Parse(timeOfDayLayout, settings.Time)
	if err != nil {
		return DueShutdown{}, err
	}

	scheduledAt, isInEvaluationWindow := evaluationWindowOccurrenceAt(scheduledClock, now)
	if !isInEvaluationWindow {
		return DueShutdown{}, nil
	}
	return DueShutdown{
		IsDue:                !now.Before(scheduledAt),
		IsInEvaluationWindow: true,
		Day:                  scheduledAt.Format(dayLayout),
		ScheduledAt:          scheduledAt,
		GraceSeconds:         settings.GracePeriodSeconds,
	}, nil
}

func evaluationWindowOccurrenceAt(scheduledClock time.Time, now time.Time) (time.Time, bool) {
	for _, daysAgo := range []int{0, 1, -1} {
		scheduledAt := scheduledAtOn(scheduledClock, now.AddDate(0, 0, -daysAgo))
		if !now.Before(scheduledAt.Add(-evaluationLeadTime)) && now.Before(scheduledAt.Add(dueWindow)) {
			return scheduledAt, true
		}
	}
	return time.Time{}, false
}

func scheduledAtOn(scheduledClock time.Time, day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(),
		scheduledClock.Hour(), scheduledClock.Minute(), 0, 0, day.Location())
}

func dueOccurrenceAt(scheduledClock time.Time, now time.Time) (time.Time, bool) {
	for _, daysAgo := range []int{0, 1} {
		scheduledAt := scheduledAtOn(scheduledClock, now.AddDate(0, 0, -daysAgo))
		if !now.Before(scheduledAt) && now.Before(scheduledAt.Add(dueWindow)) {
			return scheduledAt, true
		}
	}
	return time.Time{}, false
}

func (s *Service) dtoWithNextRun(settings settingsState) SettingsDto {
	dto := settings.toDto()
	dto.NextRunAt = s.nextRunAt(settings)
	return dto
}

func (s *Service) lastFiredDayOrEmpty() string {
	day, err := s.LastFiredDay()
	if err != nil {
		applog.ErrorWithStack("autoshutdown: failed to read last fired day", err)
		return ""
	}
	return day
}

func (s *Service) nextRunAt(settings settingsState) *time.Time {
	if !settings.Enabled {
		return nil
	}
	scheduledClock, err := time.Parse(timeOfDayLayout, settings.Time)
	if err != nil {
		return nil
	}
	now := s.nowFn().In(s.location)
	lastFiredDay := s.lastFiredDayOrEmpty()

	nextRunAt := nextScheduledInstant(scheduledClock, now, lastFiredDay)
	return &nextRunAt
}

func nextScheduledInstant(scheduledClock time.Time, now time.Time, lastFiredDay string) time.Time {
	if dueAt, isDue := dueOccurrenceAt(scheduledClock, now); isDue && dueAt.Format(dayLayout) != lastFiredDay {
		return dueAt
	}
	todayAt := scheduledAtOn(scheduledClock, now)
	isTodayPending := !todayAt.Before(now) && todayAt.Format(dayLayout) != lastFiredDay
	if isTodayPending {
		return todayAt
	}
	return scheduledAtOn(scheduledClock, now.AddDate(0, 0, 1))
}

func (s *Service) LastFiredDay() (string, error) {
	day, _, err := s.repository.GetLastFiredDay()
	return day, err
}

func (s *Service) RecordFiredDay(day string) error {
	return s.repository.UpsertLastFiredDay(day)
}

func (s *Service) IsEnabled() (bool, error) {
	settings, err := s.loadSettings()
	if err != nil {
		return false, err
	}
	return settings.Enabled, nil
}
