package autoshutdown

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"nas-go/api/pkg/database"
)

type stubRepository struct {
	document       string
	found          bool
	getErr         error
	upsertErr      error
	upserted       string
	median         float64
	sampleSize     int
	medianErr      error
	runningJobType string
	isJobRunning   bool
	runningJobErr  error
	isPlaying      bool
	playbackErr    error
	isMusicPlaying bool
	musicErr       error
	lastFiredDay   string
	hasLastFired   bool
	lastFiredErr   error
	recordedDay    string

	upsertedRuns       []RunRecord
	insertedRuns       []RunRecord
	runsByDay          map[string]RunRecord
	lastRun            RunRecord
	hasLastRun         bool
	runErr             error
	lastConcludedBound time.Time
	notifiedDays       []string
}

func (s *stubRepository) GetLastFiredDay() (string, bool, error) {
	return s.lastFiredDay, s.hasLastFired, s.lastFiredErr
}

func (s *stubRepository) UpsertLastFiredDay(day string) error {
	s.recordedDay = day
	return s.lastFiredErr
}

func (s *stubRepository) GetRunningJobType() (string, bool, error) {
	return s.runningJobType, s.isJobRunning, s.runningJobErr
}

func (s *stubRepository) HasActiveVideoPlayback() (bool, error) {
	return s.isPlaying, s.playbackErr
}

func (s *stubRepository) HasActiveMusicPlayback() (bool, error) {
	return s.isMusicPlaying, s.musicErr
}

func (s *stubRepository) UpsertRun(record RunRecord) error {
	s.upsertedRuns = append(s.upsertedRuns, record)
	return s.runErr
}

func (s *stubRepository) InsertRunIfAbsent(record RunRecord) error {
	s.insertedRuns = append(s.insertedRuns, record)
	return s.runErr
}

func (s *stubRepository) GetRun(day string) (RunRecord, bool, error) {
	record, isFound := s.runsByDay[day]
	return record, isFound, s.runErr
}

func (s *stubRepository) GetLastConcludedRun(scheduledNotAfter time.Time) (RunRecord, bool, error) {
	s.lastConcludedBound = scheduledNotAfter
	return s.lastRun, s.hasLastRun, s.runErr
}

func (s *stubRepository) MarkRunFailureNotified(day string, notifiedAt time.Time) error {
	s.notifiedDays = append(s.notifiedDays, day)
	return s.runErr
}

func (s *stubRepository) GetDbContext() *database.DbContext { return nil }

func (s *stubRepository) GetSettingsDocument() (string, bool, error) {
	return s.document, s.found, s.getErr
}

func (s *stubRepository) UpsertSettingsDocument(document string) error {
	s.upserted = document
	return s.upsertErr
}

func (s *stubRepository) GetShutdownTimeMedian() (float64, int, error) {
	return s.median, s.sampleSize, s.medianErr
}

func TestGetSettingsDefaultsWhenMissing(t *testing.T) {
	svc := NewService(&stubRepository{found: false})
	settings, err := svc.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if settings.Enabled || settings.Time != defaultTime || settings.GracePeriodSeconds != defaultGracePeriodSeconds {
		t.Fatalf("unexpected defaults: %+v", settings)
	}
}

func TestUpdateSettingsValidNormalizes(t *testing.T) {
	stub := &stubRepository{}
	svc := NewService(stub)

	out, err := svc.UpdateSettings(SettingsDto{Enabled: true, Time: "7:5", GracePeriodSeconds: 30})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if out.Time != "07:05" {
		t.Fatalf("expected normalized time 07:05, got %q", out.Time)
	}
	if stub.upserted == "" {
		t.Fatal("expected document to be persisted")
	}
}

func TestUpdateSettingsInvalid(t *testing.T) {
	svc := NewService(&stubRepository{})

	cases := []SettingsDto{
		{Time: "25:00", GracePeriodSeconds: 10},
		{Time: "12:60", GracePeriodSeconds: 10},
		{Time: "noon", GracePeriodSeconds: 10},
	}
	for _, dto := range cases {
		if _, err := svc.UpdateSettings(dto); !errors.Is(err, ErrInvalidSettingsRequest) {
			t.Fatalf("dto %+v: expected ErrInvalidSettingsRequest, got %v", dto, err)
		}
	}
}

func TestUpdateSettingsRejectsGracePeriodOutsideRange(t *testing.T) {
	svc := NewService(&stubRepository{})

	for _, seconds := range []int{-1, 0, 29, 601, 86400} {
		_, err := svc.UpdateSettings(SettingsDto{Time: "12:00", GracePeriodSeconds: seconds})
		if !errors.Is(err, ErrGracePeriodOutOfRange) {
			t.Fatalf("grace %d: expected ErrGracePeriodOutOfRange, got %v", seconds, err)
		}
	}
}

func TestUpdateSettingsAcceptsGracePeriodBoundaries(t *testing.T) {
	for _, seconds := range []int{30, 600} {
		svc := NewService(&stubRepository{})
		out, err := svc.UpdateSettings(SettingsDto{Time: "12:00", GracePeriodSeconds: seconds})
		if err != nil || out.GracePeriodSeconds != seconds {
			t.Fatalf("grace %d: got %+v err=%v", seconds, out, err)
		}
	}
}

func TestStoredGracePeriodOutsideRangeIsClampedOnRead(t *testing.T) {
	cases := map[int]int{0: 30, 5: 30, 86400: 600, 601: 600}
	for stored, expected := range cases {
		document := fmt.Sprintf(`{"enabled":true,"time":"03:00","grace_period_seconds":%d}`, stored)
		svc := NewService(&stubRepository{document: document, found: true})

		settings, err := svc.GetSettings()
		if err != nil || settings.GracePeriodSeconds != expected {
			t.Fatalf("stored %d: expected %d, got %+v err=%v", stored, expected, settings, err)
		}

		due, err := svc.DueNow(time.Date(2026, 6, 15, 3, 0, 0, 0, time.UTC))
		if err != nil || !due.IsDue || due.GraceSeconds != expected {
			t.Fatalf("stored %d: scheduler expected grace %d, got %+v err=%v", stored, expected, due, err)
		}
	}
}

func TestSuggestedTimeAvailable(t *testing.T) {
	svc := NewService(&stubRepository{median: 10800, sampleSize: 4})
	out, err := svc.SuggestedTime()
	if err != nil {
		t.Fatalf("SuggestedTime: %v", err)
	}
	if !out.Available || out.Time != "03:00" || out.SampleSize != 4 {
		t.Fatalf("unexpected suggestion: %+v", out)
	}
}

func TestSuggestedTimeTooFewSamples(t *testing.T) {
	svc := NewService(&stubRepository{median: 10800, sampleSize: 2})
	out, err := svc.SuggestedTime()
	if err != nil {
		t.Fatalf("SuggestedTime: %v", err)
	}
	if out.Available {
		t.Fatalf("expected unavailable suggestion, got %+v", out)
	}
}

func TestDueNow(t *testing.T) {
	at := func(dateTime string) time.Time {
		parsed, err := time.Parse("2006-01-02 15:04", dateTime)
		if err != nil {
			t.Fatalf("parse time: %v", err)
		}
		return parsed
	}

	enabledDoc := `{"enabled":true,"time":"03:00","grace_period_seconds":45}`
	disabledDoc := `{"enabled":false,"time":"03:00","grace_period_seconds":45}`
	lateNightDoc := `{"enabled":true,"time":"23:55","grace_period_seconds":45}`

	cases := []struct {
		name        string
		document    string
		now         string
		expectedDue bool
		expectedDay string
	}{
		{"due at the exact minute", enabledDoc, "2026-06-15 03:00", true, "2026-06-15"},
		{"due 3 minutes late", enabledDoc, "2026-06-15 03:03", true, "2026-06-15"},
		{"due just inside the window", enabledDoc, "2026-06-15 03:09", true, "2026-06-15"},
		{"not due 10 minutes late", enabledDoc, "2026-06-15 03:10", false, ""},
		{"not due long after", enabledDoc, "2026-06-15 12:00", false, ""},
		{"not due before the time but inside the evaluation window", enabledDoc, "2026-06-15 02:59", false, "2026-06-15"},
		{"not due and outside the evaluation window", enabledDoc, "2026-06-15 02:57", false, ""},
		{"not due when disabled", disabledDoc, "2026-06-15 03:00", false, ""},
		{"due across midnight reports the previous day", lateNightDoc, "2026-06-16 00:02", true, "2026-06-15"},
		{"due before midnight reports the same day", lateNightDoc, "2026-06-15 23:57", true, "2026-06-15"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			svc := NewService(&stubRepository{document: testCase.document, found: true})
			due, err := svc.DueNow(at(testCase.now))
			if err != nil || due.IsDue != testCase.expectedDue || due.Day != testCase.expectedDay {
				t.Fatalf("expected due=%v day=%q, got %+v err=%v", testCase.expectedDue, testCase.expectedDay, due, err)
			}
			if testCase.expectedDue && due.GraceSeconds != 45 {
				t.Fatalf("expected grace 45, got %d", due.GraceSeconds)
			}
		})
	}
}

func TestServiceLastFiredDayDelegatesToRepository(t *testing.T) {
	repository := &stubRepository{lastFiredDay: "2026-06-15", hasLastFired: true}
	svc := NewService(repository)

	day, err := svc.LastFiredDay()
	if err != nil || day != "2026-06-15" {
		t.Fatalf("unexpected last fired day %q err=%v", day, err)
	}
	if err := svc.RecordFiredDay("2026-06-16"); err != nil || repository.recordedDay != "2026-06-16" {
		t.Fatalf("unexpected recorded day %q err=%v", repository.recordedDay, err)
	}
}

func TestServiceDueNowFailsOnCorruptStoredTime(t *testing.T) {
	svc := NewService(&stubRepository{document: `{"enabled":true,"time":"zz","grace_period_seconds":45}`, found: true})
	if _, err := svc.DueNow(time.Now()); err == nil {
		t.Fatal("expected error for unparsable stored time")
	}
}

func fixedClockService(repository RepositoryInterface, now time.Time) *Service {
	service := NewService(repository)
	service.nowFn = func() time.Time { return now }
	service.location = time.UTC
	return service
}

func decodeUpsertedSettings(t *testing.T, repository *stubRepository) settingsState {
	t.Helper()
	settings, err := decodeSettings(repository.upserted)
	if err != nil {
		t.Fatalf("decode upserted settings: %v", err)
	}
	return settings
}

func TestUpdateSettingsStampsScheduleChangedAtWhenEnabling(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	repository := &stubRepository{document: `{"enabled":false,"time":"03:00","grace_period_seconds":60}`, found: true}

	if _, err := fixedClockService(repository, now).UpdateSettings(SettingsDto{Enabled: true, Time: "03:00", GracePeriodSeconds: 60}); err != nil {
		t.Fatal(err)
	}

	stamped := decodeUpsertedSettings(t, repository).ScheduleChangedAt
	if stamped == nil || !stamped.Equal(now) {
		t.Fatalf("expected %v, got %v", now, stamped)
	}
}

func TestUpdateSettingsStampsScheduleChangedAtWhenTimeChangesWhileEnabled(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	repository := &stubRepository{document: `{"enabled":true,"time":"03:00","grace_period_seconds":60,"schedule_changed_at":"2026-12-01T00:00:00Z"}`, found: true}

	if _, err := fixedClockService(repository, now).UpdateSettings(SettingsDto{Enabled: true, Time: "04:30", GracePeriodSeconds: 60}); err != nil {
		t.Fatal(err)
	}

	stamped := decodeUpsertedSettings(t, repository).ScheduleChangedAt
	if stamped == nil || !stamped.Equal(now) {
		t.Fatalf("expected %v, got %v", now, stamped)
	}
}

func TestUpdateSettingsStampsScheduleChangedAtWhenEnabledAndFieldIsEmpty(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	repository := &stubRepository{document: `{"enabled":true,"time":"03:00","grace_period_seconds":60}`, found: true}

	if _, err := fixedClockService(repository, now).UpdateSettings(SettingsDto{Enabled: true, Time: "03:00", GracePeriodSeconds: 90}); err != nil {
		t.Fatal(err)
	}

	stamped := decodeUpsertedSettings(t, repository).ScheduleChangedAt
	if stamped == nil || !stamped.Equal(now) {
		t.Fatalf("expected %v, got %v", now, stamped)
	}
}

func TestUpdateSettingsKeepsScheduleChangedAtWhenScheduleIsUntouched(t *testing.T) {
	previous := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		dto  SettingsDto
	}{
		{"only grace period changes", SettingsDto{Enabled: true, Time: "03:00", GracePeriodSeconds: 120}},
		{"disabling keeps the previous instant", SettingsDto{Enabled: false, Time: "03:00", GracePeriodSeconds: 60}},
		{"time change while disabled keeps the previous instant", SettingsDto{Enabled: false, Time: "05:00", GracePeriodSeconds: 60}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			repository := &stubRepository{document: `{"enabled":true,"time":"03:00","grace_period_seconds":60,"schedule_changed_at":"2026-12-01T00:00:00Z"}`, found: true}

			if _, err := fixedClockService(repository, now).UpdateSettings(testCase.dto); err != nil {
				t.Fatal(err)
			}

			kept := decodeUpsertedSettings(t, repository).ScheduleChangedAt
			if kept == nil || !kept.Equal(previous) {
				t.Fatalf("expected %v kept, got %v", previous, kept)
			}
		})
	}
}

func TestUpdateSettingsDoesNotExposeScheduleChangedAtInDto(t *testing.T) {
	repository := &stubRepository{}

	dto, err := fixedClockService(repository, time.Now()).UpdateSettings(SettingsDto{Enabled: true, Time: "03:00", GracePeriodSeconds: 60})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(dto)
	if strings.Contains(string(encoded), "schedule_changed_at") {
		t.Fatalf("schedule_changed_at leaked: %s", encoded)
	}
}

func TestUpdateSettingsFallsBackToDefaultsWhenPreviousDocumentIsCorrupt(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	repository := &stubRepository{document: `{not json`, found: true}

	if _, err := fixedClockService(repository, now).UpdateSettings(SettingsDto{Enabled: true, Time: "03:00", GracePeriodSeconds: 60}); err != nil {
		t.Fatal(err)
	}
	if stamped := decodeUpsertedSettings(t, repository).ScheduleChangedAt; stamped == nil || !stamped.Equal(now) {
		t.Fatalf("expected %v, got %v", now, stamped)
	}
}

func TestLastRunReportsRecordedOutcomeOfConcludedOccurrence(t *testing.T) {
	now := time.Date(2026, 12, 18, 3, 40, 0, 0, time.UTC)
	scheduledAt := time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	repository := &stubRepository{
		document: `{"enabled":true,"time":"03:00","grace_period_seconds":60,"schedule_changed_at":"2026-12-01T00:00:00Z"}`,
		found:    true,
		runsByDay: map[string]RunRecord{
			"2026-12-18": {Occurrence: Occurrence{Day: "2026-12-18", ScheduledAt: scheduledAt}, Outcome: recordedCommandFailed},
		},
	}

	lastRun, err := fixedClockService(repository, now).LastRun()

	if err != nil || lastRun.Outcome != outcomeCommandFailed || !lastRun.IsFailure {
		t.Fatalf("unexpected last run %+v err=%v", lastRun, err)
	}
	if lastRun.OccurrenceDay == nil || *lastRun.OccurrenceDay != "2026-12-18" || lastRun.ScheduledAt == nil || !lastRun.ScheduledAt.Equal(scheduledAt) {
		t.Fatalf("unexpected occurrence in %+v", lastRun)
	}
	if !repository.lastConcludedBound.Equal(now.Add(-concludedAfter)) {
		t.Fatalf("expected concluded bound %v, got %v", now.Add(-concludedAfter), repository.lastConcludedBound)
	}
}

func TestLastRunWhenDisabledReturnsLastRecordedRowWithoutInference(t *testing.T) {
	scheduledAt := time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC)
	repository := &stubRepository{
		document:   `{"enabled":false,"time":"03:00","grace_period_seconds":60}`,
		found:      true,
		hasLastRun: true,
		lastRun:    RunRecord{Occurrence: Occurrence{Day: "2026-12-10", ScheduledAt: scheduledAt}, Outcome: recordedCancelled},
	}

	lastRun, err := fixedClockService(repository, time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)).LastRun()

	if err != nil || lastRun.Outcome != outcomeCancelled || *lastRun.OccurrenceDay != "2026-12-10" {
		t.Fatalf("unexpected last run %+v err=%v", lastRun, err)
	}
}

func TestLastRunWithoutAnyRecordIsNone(t *testing.T) {
	repository := &stubRepository{document: `{"enabled":false,"time":"03:00","grace_period_seconds":60}`, found: true}

	lastRun, err := fixedClockService(repository, time.Now()).LastRun()

	if err != nil || lastRun.Outcome != outcomeNone || lastRun.OccurrenceDay != nil || lastRun.ScheduledAt != nil || lastRun.IsFailure {
		t.Fatalf("unexpected last run %+v err=%v", lastRun, err)
	}
}

func TestLastRunPropagatesRepositoryError(t *testing.T) {
	repository := &stubRepository{document: `{"enabled":true,"time":"03:00","grace_period_seconds":60}`, found: true, runErr: errors.New("db down")}

	if _, err := fixedClockService(repository, time.Now()).LastRun(); err == nil {
		t.Fatal("expected the repository error")
	}
}

func TestLastRunFailsOnCorruptStoredTime(t *testing.T) {
	repository := &stubRepository{document: `{"enabled":true,"time":"zz","grace_period_seconds":60}`, found: true}

	if _, err := fixedClockService(repository, time.Now()).LastRun(); err == nil {
		t.Fatal("expected a parse error")
	}
}

func TestDiagnoseLastRunWithoutRecordHasNoBackingRecord(t *testing.T) {
	now := time.Date(2026, 12, 18, 3, 40, 0, 0, time.UTC)
	repository := &stubRepository{document: `{"enabled":true,"time":"03:00","grace_period_seconds":60,"schedule_changed_at":"2026-12-01T00:00:00Z"}`, found: true}
	service := fixedClockService(repository, now).WithProcessStartedAt(time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC))

	diagnosis, err := service.DiagnoseLastRun()

	if err != nil || diagnosis.Verdict.Outcome != outcomeNotEvaluated || diagnosis.HasRecord || diagnosis.IsFailureNotified {
		t.Fatalf("unexpected diagnosis %+v err=%v", diagnosis, err)
	}
}

func TestDiagnoseLastRunReportsFailureAlreadyNotified(t *testing.T) {
	now := time.Date(2026, 12, 18, 3, 40, 0, 0, time.UTC)
	scheduledAt := time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	notifiedAt := now
	repository := &stubRepository{
		document: `{"enabled":true,"time":"03:00","grace_period_seconds":60}`,
		found:    true,
		runsByDay: map[string]RunRecord{
			"2026-12-18": {Occurrence: Occurrence{Day: "2026-12-18", ScheduledAt: scheduledAt}, Outcome: recordedNotEvaluated, FailureNotifiedAt: &notifiedAt},
		},
	}

	diagnosis, err := fixedClockService(repository, now).DiagnoseLastRun()

	if err != nil || !diagnosis.HasRecord || !diagnosis.IsFailureNotified {
		t.Fatalf("unexpected diagnosis %+v err=%v", diagnosis, err)
	}
}

func TestServiceRecordsRunAndFailureMarks(t *testing.T) {
	repository := &stubRepository{}
	service := fixedClockService(repository, time.Now())
	occurrence := Occurrence{Day: "2026-12-18", ScheduledAt: time.Now()}

	if err := service.RecordRun(RunRecord{Occurrence: occurrence, Outcome: recordedCancelled}); err != nil || len(repository.upsertedRuns) != 1 {
		t.Fatalf("RecordRun: %v %+v", err, repository.upsertedRuns)
	}
	if err := service.RecordNotEvaluatedRun(occurrence); err != nil || len(repository.insertedRuns) != 1 || repository.insertedRuns[0].Outcome != recordedNotEvaluated {
		t.Fatalf("RecordNotEvaluatedRun: %v %+v", err, repository.insertedRuns)
	}
	if err := service.MarkFailureNotified("2026-12-18"); err != nil || len(repository.notifiedDays) != 1 {
		t.Fatalf("MarkFailureNotified: %v %+v", err, repository.notifiedDays)
	}

	repository.runErr = errors.New("db down")
	if err := service.MarkFailureNotified("2026-12-18"); err == nil {
		t.Fatal("expected MarkFailureNotified to propagate the error")
	}
}
