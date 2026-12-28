package systemmonitor

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func newHandlerFixture(t *testing.T) (*gin.Engine, *memoryRepository, *sourceRegistry) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	repository, sources := newMemoryRepository(), newSourceRegistry()
	handler := NewHandler(newService(repository, sources, func() time.Time { return testEpoch }))
	router := gin.New()
	router.GET("/status", handler.GetStatusHandler)
	router.GET("/summary", handler.GetSummaryHandler)
	router.GET("/incidents", handler.ListIncidentsHandler)
	router.GET("/incidents/:id", handler.GetIncidentHandler)
	router.GET("/incidents/:id/evidence", handler.ListEvidenceHandler)
	return router, repository, sources
}

func get(t *testing.T, router *gin.Engine, path string, answer any) int {
	t.Helper()
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	if answer != nil {
		if err := json.Unmarshal(response.Body.Bytes(), answer); err != nil {
			t.Fatalf("%s: %v in %s", path, err, response.Body.String())
		}
	}
	return response.Code
}

func TestStatusNeverShowsABlindSourceAsHealthy(t *testing.T) {
	router, repository, sources := newHandlerFixture(t)
	sources.markAvailable(sourceHeartbeat)
	sources.markAvailable(sourceDiskErrors)
	sources.markAvailable(sourceNetworkLink)
	sources.markUnavailable(sourceGateway, "SYSTEM_MONITOR_SOURCE_NO_GATEWAY")
	repository.hasState = true
	repository.state.MonitoringSince = testEpoch.Add(-time.Hour)
	repository.activities = []KindActivity{
		{Kind: KindFreeze, LastStartedAt: testEpoch.Add(-2 * time.Hour)},
		{Kind: KindVolumeMissing, IsOngoing: true, LastStartedAt: testEpoch.Add(-48 * time.Hour)},
	}

	var status StatusDto
	if code := get(t, router, "/status", &status); code != http.StatusOK {
		t.Fatalf("got %d", code)
	}
	expectedStates := map[string]ComponentState{"network": StateUnavailable, "disks": StateOngoingProblem, "server": StateRecentProblem}
	for _, component := range status.Components {
		if component.State != expectedStates[component.ID] {
			t.Fatalf("%s: got %s", component.ID, component.State)
		}
	}
	if status.MonitoringSince == nil || len(status.Sources) != len(allSources) || status.Sources[2].Reason == "" {
		t.Fatalf("unexpected status %+v", status)
	}
}

func TestStatusIsHealthyWhenEverySourceWorks(t *testing.T) {
	router, _, sources := newHandlerFixture(t)
	for _, id := range allSources {
		sources.markAvailable(id)
	}
	var status StatusDto
	get(t, router, "/status", &status)
	for _, component := range status.Components {
		if component.State != StateHealthy {
			t.Fatalf("%s: got %s", component.ID, component.State)
		}
	}
}

func TestIncidentRoutesAnswerTheContract(t *testing.T) {
	router, repository, _ := newHandlerFixture(t)
	endedAt := testEpoch.Add(-time.Minute)
	incident := Incident{ID: 7, Kind: KindFreeze, StartedAt: endedAt.Add(-10 * time.Second), EndedAt: &endedAt, OccurrenceCount: 1}
	if err := repository.SaveIncident(incident, nil); err != nil {
		t.Fatal(err)
	}
	repository.summaries = []KindSummary{
		{Kind: KindFreeze, IncidentCount: 2, TotalDuration: 20 * time.Second},
		{Kind: KindSlowRequest, IncidentCount: 9, TotalDuration: time.Hour},
	}

	var incidents IncidentListDto
	if code := get(t, router, "/incidents?kind=freeze&severity=warning&from=2026-12-01T00:00:00Z&to=2026-12-31T00:00:00Z", &incidents); code != http.StatusOK {
		t.Fatalf("got %d", code)
	}
	if len(incidents.Items) != 1 || incidents.Items[0].DurationMs != 10000 || incidents.Items[0].DurationLabel != "10 s" {
		t.Fatalf("unexpected incidents %+v", incidents.Items)
	}
	var single IncidentDto
	if code := get(t, router, "/incidents/7", &single); code != http.StatusOK || single.ID != 7 {
		t.Fatalf("got %d %+v", code, single)
	}
	var evidence []EvidenceDto
	if code := get(t, router, "/incidents/7/evidence", &evidence); code != http.StatusOK || len(evidence) != 1 {
		t.Fatalf("got %d %+v", code, evidence)
	}
	var summary SummaryDto
	if code := get(t, router, "/summary", &summary); code != http.StatusOK || summary.DowntimeMs != 20000 || len(summary.Kinds) != 2 {
		t.Fatalf("got %d %+v", code, summary)
	}
}

func TestIncidentRoutesRejectInvalidRequests(t *testing.T) {
	router, repository, _ := newHandlerFixture(t)
	for path, expectedCode := range map[string]int{
		"/incidents?kind=other":     http.StatusBadRequest,
		"/incidents?severity=other": http.StatusBadRequest,
		"/incidents?from=yesterday": http.StatusBadRequest,
		"/incidents?page=abc":       http.StatusBadRequest,
		"/summary?to=tomorrow":      http.StatusBadRequest,
		"/incidents/abc":            http.StatusBadRequest,
		"/incidents/0/evidence":     http.StatusBadRequest,
		"/incidents/99":             http.StatusNotFound,
	} {
		if code := get(t, router, path, nil); code != expectedCode {
			t.Errorf("%s: got %d, want %d", path, code, expectedCode)
		}
	}
	repository.setDown(true)
	for _, path := range []string{"/status", "/summary", "/incidents", "/incidents/1", "/incidents/1/evidence"} {
		if code := get(t, router, path, nil); code != http.StatusInternalServerError {
			t.Errorf("%s: got %d", path, code)
		}
	}
}

func TestDurationText(t *testing.T) {
	for duration, expected := range map[time.Duration]string{
		10 * time.Second:            "10 s",
		95 * time.Second:            "1 min 35 s",
		2*time.Hour + 5*time.Minute: "2 h 5 min",
	} {
		if text := durationText(duration); text != expected {
			t.Errorf("got %q, want %q", text, expected)
		}
	}
}

func TestOngoingIncidentTitleDoesNotClaimADuration(t *testing.T) {
	ongoing := Incident{Kind: KindVolumeMissing, Component: "Fotos", StartedAt: testEpoch}
	if title := incidentTitle(ongoing, testEpoch); title != "SYSTEM_MONITOR_ONGOING_VOLUME_MISSING" {
		t.Fatalf("got %q", title)
	}
	endedAt := testEpoch.Add(time.Minute)
	ongoing.EndedAt = &endedAt
	if title := incidentTitle(ongoing, testEpoch); title != "SYSTEM_MONITOR_INCIDENT_VOLUME_MISSING" {
		t.Fatalf("got %q", title)
	}
}

func TestEveryKindHasTitleLabelAndSeverity(t *testing.T) {
	for kind := range severityByKind {
		incident := toIncidentDto(Incident{Kind: kind, Component: "eth0", StartedAt: testEpoch}, testEpoch)
		if incident.Title == "" || incident.KindLabel == "" || incident.SeverityLabel == "" {
			t.Errorf("%s: incomplete texts %+v", kind, incident)
		}
	}
}
