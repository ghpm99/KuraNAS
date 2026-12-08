package autoshutdown

import (
	"errors"
	"fmt"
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
		{"not due before the time", enabledDoc, "2026-06-15 02:59", false, ""},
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
