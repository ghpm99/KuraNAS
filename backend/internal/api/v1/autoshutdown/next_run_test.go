package autoshutdown

import (
	"errors"
	"net/http"
	"regexp"
	"testing"
	"time"
)

var brasiliaZone = time.FixedZone("BRT", -3*3600)

const enabledAtThreeDocument = `{"enabled":true,"time":"03:00","grace_period_seconds":60}`

func newServiceAt(repository *stubRepository, now time.Time) *Service {
	service := NewService(repository)
	service.nowFn = func() time.Time { return now }
	service.location = brasiliaZone
	return service
}

func nextRunOf(t *testing.T, repository *stubRepository, now time.Time) *time.Time {
	t.Helper()
	settings, err := newServiceAt(repository, now).GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	return settings.NextRunAt
}

func assertNextRun(t *testing.T, nextRunAt *time.Time, expected time.Time) {
	t.Helper()
	if nextRunAt == nil || !nextRunAt.Equal(expected) {
		t.Fatalf("next run = %v, want %v", nextRunAt, expected)
	}
}

func TestNextRunLaterToday(t *testing.T) {
	now := time.Date(2026, 12, 8, 1, 0, 0, 0, brasiliaZone)
	nextRunAt := nextRunOf(t, &stubRepository{found: true, document: enabledAtThreeDocument}, now)
	assertNextRun(t, nextRunAt, time.Date(2026, 12, 8, 3, 0, 0, 0, brasiliaZone))
}

func TestNextRunTomorrowWhenTimeAlreadyPassed(t *testing.T) {
	now := time.Date(2026, 12, 8, 4, 0, 0, 0, brasiliaZone)
	nextRunAt := nextRunOf(t, &stubRepository{found: true, document: enabledAtThreeDocument}, now)
	assertNextRun(t, nextRunAt, time.Date(2026, 12, 9, 3, 0, 0, 0, brasiliaZone))
}

func TestNextRunTomorrowWhenTodayAlreadyFired(t *testing.T) {
	now := time.Date(2026, 12, 8, 1, 0, 0, 0, brasiliaZone)
	repository := &stubRepository{found: true, document: enabledAtThreeDocument, hasLastFired: true, lastFiredDay: "2026-12-08"}
	assertNextRun(t, nextRunOf(t, repository, now), time.Date(2026, 12, 9, 3, 0, 0, 0, brasiliaZone))
}

func TestNextRunTodayInsideDueWindowWhenNotFired(t *testing.T) {
	now := time.Date(2026, 12, 8, 3, 5, 0, 0, brasiliaZone)
	nextRunAt := nextRunOf(t, &stubRepository{found: true, document: enabledAtThreeDocument}, now)
	assertNextRun(t, nextRunAt, time.Date(2026, 12, 8, 3, 0, 0, 0, brasiliaZone))
}

func TestNextRunTomorrowInsideDueWindowWhenFired(t *testing.T) {
	now := time.Date(2026, 12, 8, 3, 5, 0, 0, brasiliaZone)
	repository := &stubRepository{found: true, document: enabledAtThreeDocument, hasLastFired: true, lastFiredDay: "2026-12-08"}
	assertNextRun(t, nextRunOf(t, repository, now), time.Date(2026, 12, 9, 3, 0, 0, 0, brasiliaZone))
}

func TestNextRunNullWhenDisabled(t *testing.T) {
	now := time.Date(2026, 12, 8, 1, 0, 0, 0, brasiliaZone)
	if nextRunAt := nextRunOf(t, &stubRepository{found: false}, now); nextRunAt != nil {
		t.Fatalf("expected nil next run, got %v", nextRunAt)
	}
}

func TestNextRunComputedWhenLastFiredDayReadFails(t *testing.T) {
	now := time.Date(2026, 12, 8, 1, 0, 0, 0, brasiliaZone)
	repository := &stubRepository{found: true, document: enabledAtThreeDocument, lastFiredErr: errors.New("boom")}
	assertNextRun(t, nextRunOf(t, repository, now), time.Date(2026, 12, 8, 3, 0, 0, 0, brasiliaZone))
}

func TestUpdateSettingsReturnsNextRun(t *testing.T) {
	now := time.Date(2026, 12, 8, 1, 0, 0, 0, brasiliaZone)
	updated, err := newServiceAt(&stubRepository{}, now).UpdateSettings(SettingsDto{Enabled: true, Time: "03:00", GracePeriodSeconds: 60})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	assertNextRun(t, updated.NextRunAt, time.Date(2026, 12, 8, 3, 0, 0, 0, brasiliaZone))
}

func TestGetSettingsHandlerSerializesNextRunWithOffset(t *testing.T) {
	nextRunAt := time.Date(2026, 12, 9, 3, 0, 0, 0, brasiliaZone)
	router := newTestRouter(&mockService{
		getFn: func() (SettingsDto, error) {
			return SettingsDto{Enabled: true, Time: "03:00", GracePeriodSeconds: 60, NextRunAt: &nextRunAt}, nil
		},
	})

	response := performRequest(router, http.MethodGet, "/auto-shutdown/settings", "")
	pattern := regexp.MustCompile(`"next_run_at":"2026-12-09T03:00:00-03:00"`)
	if response.Code != http.StatusOK || !pattern.MatchString(response.Body.String()) {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
}
