package autoshutdown

import (
	"errors"
	"fmt"
	"time"
)

// ErrInvalidSettingsRequest flags a request with a malformed time or an
// out-of-range grace period.
var ErrInvalidSettingsRequest = errors.New("autoshutdown: invalid settings request")

var ErrGracePeriodOutOfRange = errors.New("autoshutdown: grace period out of range")

type Service struct {
	repository RepositoryInterface
}

func NewService(repository RepositoryInterface) *Service {
	return &Service{repository: repository}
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
	return settings.toDto(), nil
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

	document, err := encodeSettings(settings)
	if err != nil {
		return SettingsDto{}, err
	}
	if err := s.repository.UpsertSettingsDocument(document); err != nil {
		return SettingsDto{}, err
	}
	return settings.toDto(), nil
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
type DueShutdown struct {
	IsDue        bool
	Day          string
	GraceSeconds int
}

const (
	dueWindow       = 10 * time.Minute
	dayLayout       = "2006-01-02"
	timeOfDayLayout = "15:04"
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

	for _, daysAgo := range []int{0, 1} {
		occurrenceDate := now.AddDate(0, 0, -daysAgo)
		scheduledAt := time.Date(occurrenceDate.Year(), occurrenceDate.Month(), occurrenceDate.Day(),
			scheduledClock.Hour(), scheduledClock.Minute(), 0, 0, now.Location())
		if !now.Before(scheduledAt) && now.Before(scheduledAt.Add(dueWindow)) {
			return DueShutdown{IsDue: true, Day: scheduledAt.Format(dayLayout), GraceSeconds: settings.GracePeriodSeconds}, nil
		}
	}
	return DueShutdown{}, nil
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
