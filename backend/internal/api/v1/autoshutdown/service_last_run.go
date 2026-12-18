package autoshutdown

import (
	"fmt"
	"time"
)

// RunDiagnosis is the verdict of the latest concluded occurrence plus what the
// diagnoser needs to notify it once: whether a row backs it and whether its
// failure was already notified.
type RunDiagnosis struct {
	Verdict           RunVerdict
	HasRecord         bool
	IsFailureNotified bool
}

func (s *Service) LastRun() (LastRunDto, error) {
	diagnosis, err := s.DiagnoseLastRun()
	if err != nil {
		return LastRunDto{}, err
	}
	return diagnosis.Verdict.toDto(s.location), nil
}

func (s *Service) DiagnoseLastRun() (RunDiagnosis, error) {
	settings, err := s.loadSettings()
	if err != nil {
		return RunDiagnosis{}, err
	}
	scheduledClock, err := time.Parse(timeOfDayLayout, settings.Time)
	if err != nil {
		return RunDiagnosis{}, err
	}
	now := s.nowFn().In(s.location)

	lastRun, err := s.lastConcludedRun(now)
	if err != nil {
		return RunDiagnosis{}, err
	}
	occurrenceRun, err := s.runOfConcludedOccurrence(scheduledClock, now)
	if err != nil {
		return RunDiagnosis{}, err
	}

	verdict := computeVerdict(verdictInput{
		IsEnabled:         settings.Enabled,
		ScheduledClock:    scheduledClock,
		ScheduleChangedAt: settings.ScheduleChangedAt,
		Now:               now,
		ProcessStartedAt:  s.processStartedAt,
		OccurrenceRun:     occurrenceRun,
		LastRun:           lastRun,
	})
	return diagnosisOf(verdict, occurrenceRun, lastRun), nil
}

func diagnosisOf(verdict RunVerdict, occurrenceRun *RunRecord, lastRun *RunRecord) RunDiagnosis {
	backingRecord := backingRecordOf(verdict, occurrenceRun, lastRun)
	return RunDiagnosis{
		Verdict:           verdict,
		HasRecord:         backingRecord != nil,
		IsFailureNotified: backingRecord != nil && backingRecord.FailureNotifiedAt != nil,
	}
}

func backingRecordOf(verdict RunVerdict, occurrenceRun *RunRecord, lastRun *RunRecord) *RunRecord {
	if verdict.Occurrence == nil {
		return nil
	}
	for _, candidate := range []*RunRecord{occurrenceRun, lastRun} {
		if candidate != nil && candidate.Occurrence.Day == verdict.Occurrence.Day {
			return candidate
		}
	}
	return nil
}

func (s *Service) lastConcludedRun(now time.Time) (*RunRecord, error) {
	record, isFound, err := s.repository.GetLastConcludedRun(now.Add(-concludedAfter))
	if err != nil || !isFound {
		return nil, err
	}
	return &record, nil
}

func (s *Service) runOfConcludedOccurrence(scheduledClock time.Time, now time.Time) (*RunRecord, error) {
	occurrence := mostRecentConcludedOccurrence(scheduledClock, now)
	record, isFound, err := s.repository.GetRun(occurrence.Day)
	if err != nil || !isFound {
		return nil, err
	}
	return &record, nil
}

func (s *Service) RecordRun(record RunRecord) error {
	return s.repository.UpsertRun(record)
}

func (s *Service) RecordNotEvaluatedRun(occurrence Occurrence) error {
	return s.repository.InsertRunIfAbsent(RunRecord{Occurrence: occurrence, Outcome: recordedNotEvaluated})
}

func (s *Service) MarkFailureNotified(occurrenceDay string) error {
	if err := s.repository.MarkRunFailureNotified(occurrenceDay, s.nowFn()); err != nil {
		return fmt.Errorf("MarkFailureNotified: %w", err)
	}
	return nil
}
