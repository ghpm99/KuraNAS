package systemmonitor

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
)

func newPostgresRepository(t *testing.T) *Repository {
	t.Helper()
	dbContext := testutil.NewPostgresDB(t, "kuranas_test_systemmonitor")
	err := dbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec("TRUNCATE system_monitor_incident, system_monitor_state CASCADE")
		return execErr
	})
	if err != nil {
		t.Fatal(err)
	}
	return NewRepository(dbContext)
}

func mustSucceed(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestRepositoryStoresIncidentsAndEvidence_Postgres(t *testing.T) {
	repository := newPostgresRepository(t)
	ongoing := Incident{Kind: KindLinkDown, Component: "eth0", StartedAt: testEpoch, OccurrenceCount: 1}
	evidence := Evidence{ObservedAt: testEpoch, Source: "kuranas", Description: "link lost"}
	mustSucceed(t, repository.SaveIncident(ongoing, []Evidence{evidence}))
	endedAt := testEpoch.Add(15 * time.Second)
	ongoing.EndedAt = &endedAt
	mustSucceed(t, repository.SaveIncident(ongoing, []Evidence{evidence}))
	newer := Incident{Kind: KindSlowRequest, Component: "GET /files", StartedAt: testEpoch.Add(time.Hour), EndedAt: &endedAt, OccurrenceCount: 3, PeakDuration: 3 * time.Second}
	newerEnd := testEpoch.Add(time.Hour + 3*time.Second)
	newer.EndedAt = &newerEnd
	mustSucceed(t, repository.SaveIncident(newer, nil))
	stillMissing := Incident{Kind: KindVolumeMissing, Component: "Fotos", StartedAt: testEpoch.Add(-time.Hour), OccurrenceCount: 1}
	mustSucceed(t, repository.SaveIncident(stillMissing, nil))

	firstPage, err := repository.ListIncidents(IncidentFilter{}, 1, 2)
	mustSucceed(t, err)
	if len(firstPage.Items) != 2 || !firstPage.Pagination.HasNext || firstPage.Items[0].Kind != KindVolumeMissing || firstPage.Items[1].Kind != KindSlowRequest {
		t.Fatalf("ongoing incidents come first, then the newest: %+v", firstPage)
	}
	if firstPage.Items[1].PeakDuration != 3*time.Second || firstPage.Items[1].OccurrenceCount != 3 {
		t.Fatalf("unexpected counters %+v", firstPage.Items[1])
	}
	startedFrom, startedBefore := testEpoch.Add(-time.Second), testEpoch.Add(time.Second)
	filtered, err := repository.ListIncidents(IncidentFilter{Kind: KindLinkDown, Severity: SeverityWarning, StartedFrom: &startedFrom, StartedBefore: &startedBefore}, 1, 10)
	mustSucceed(t, err)
	if len(filtered.Items) != 1 || !filtered.Items[0].EndedAt.Equal(endedAt) {
		t.Fatalf("unexpected filtered incidents %+v", filtered.Items)
	}

	linkIncidentID := filtered.Items[0].ID
	event := Evidence{ObservedAt: endedAt.Add(20 * time.Second), Source: "e1dexpress 27", Description: "link is disconnected"}
	mustSucceed(t, repository.AttachEvidenceNearby(event, 30*time.Second))
	mustSucceed(t, repository.AttachEvidenceNearby(event, 30*time.Second))
	stored, err := repository.ListEvidence(linkIncidentID)
	mustSucceed(t, err)
	if len(stored) != 2 || stored[1].Source != event.Source {
		t.Fatalf("evidence must be unique and ordered, got %+v", stored)
	}

	found, err := repository.GetIncident(linkIncidentID)
	mustSucceed(t, err)
	if found.Component != "eth0" {
		t.Fatalf("unexpected incident %+v", found)
	}
	if _, err := repository.GetIncident(1 << 30); !errors.Is(err, ErrIncidentNotFound) {
		t.Fatalf("unexpected error %v", err)
	}
	isNear, err := repository.HasIncidentNear(KindLinkDown, endedAt.Add(20*time.Second), 30*time.Second)
	mustSucceed(t, err)
	isFar, err := repository.HasIncidentNear(KindLinkDown, endedAt.Add(time.Minute), 30*time.Second)
	mustSucceed(t, err)
	if !isNear || isFar {
		t.Fatalf("got near %t far %t", isNear, isFar)
	}

	summaries, err := repository.SummarizeIncidents(&startedFrom, &startedBefore)
	mustSucceed(t, err)
	if len(summaries) != 1 || summaries[0].TotalDuration != 15*time.Second {
		t.Fatalf("unexpected summary %+v", summaries)
	}

	mustSucceed(t, repository.CloseOpenIncidents(testEpoch))
	activities, err := repository.ListKindActivity()
	mustSucceed(t, err)
	for _, activity := range activities {
		if activity.IsOngoing {
			t.Fatalf("%s should be closed", activity.Kind)
		}
	}
	if len(activities) != 3 {
		t.Fatalf("unexpected activities %+v", activities)
	}
}

func TestRepositoryRemembersHowTheRunEnded_Postgres(t *testing.T) {
	repository := newPostgresRepository(t)
	if _, hasState, err := repository.GetState(); err != nil || hasState {
		t.Fatalf("got %t %v", hasState, err)
	}
	mustSucceed(t, repository.MarkRunning(testEpoch))
	mustSucceed(t, repository.MarkRunning(testEpoch.Add(time.Minute)))
	mustSucceed(t, repository.UpdateLastEventRecordID(42))
	state, hasState, err := repository.GetState()
	mustSucceed(t, err)
	if !hasState || state.IsStoppedCleanly || state.LastEventRecordID != 42 || !state.MonitoringSince.Equal(testEpoch) || !state.LastAliveAt.Equal(testEpoch.Add(time.Minute)) {
		t.Fatalf("unexpected state %+v", state)
	}
	mustSucceed(t, repository.MarkStopped(testEpoch.Add(2*time.Minute)))
	state, _, err = repository.GetState()
	mustSucceed(t, err)
	if !state.IsStoppedCleanly {
		t.Fatal("the clean stop was not recorded")
	}
}
