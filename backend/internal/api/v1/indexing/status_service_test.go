package indexing

import (
	"errors"
	"testing"
	"time"

	"nas-go/api/internal/api/v1/configuration"
)

type repositoryFake struct {
	state         FullScanState
	pendingStages PendingStagesDto
	err           error
}

func (fake *repositoryFake) GetFullScanState() (FullScanState, error) {
	return fake.state, fake.err
}

func (fake *repositoryFake) CountPendingStages() (PendingStagesDto, error) {
	return fake.pendingStages, fake.err
}

type scanIntervalFake struct{ hours int }

func (fake scanIntervalFake) IndexingPreferences() configuration.IndexingPreferences {
	return configuration.IndexingPreferences{ScanInterval: time.Duration(fake.hours) * time.Hour}
}

func newStatusService(repository *repositoryFake, intervalHours int) *Service {
	return NewService(nil, nil, nil, repository, scanIntervalFake{hours: intervalHours})
}

func TestScanStatusIsUpToDateWithNullsWhenNoScanEverRan(t *testing.T) {
	status, err := newStatusService(&repositoryFake{}, 12).GetScanStatus()

	if err != nil {
		t.Fatal(err)
	}
	if status.State != ScanStateUpToDate || status.NextScanAt != nil || status.LastFullScanAt != nil || status.ScanIntervalHours != 12 {
		t.Errorf("unexpected status: %+v", status)
	}
}

func TestScanStatusIsIndexingWhenAJobIsActive(t *testing.T) {
	jobID := 3
	failed := "failed"
	status, _ := newStatusService(&repositoryFake{state: FullScanState{ActiveJobID: &jobID, LastFinishedStatus: &failed}}, 24).GetScanStatus()

	if status.State != ScanStateIndexing || *status.ActiveJobID != 3 {
		t.Errorf("unexpected status: %+v", status)
	}
}

func TestScanStatusIsErrorWhenLastScanFailedOrPartiallyFailed(t *testing.T) {
	for _, lastStatus := range []string{"failed", "partial_fail"} {
		finishedAt := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
		lastStatus := lastStatus
		status, _ := newStatusService(&repositoryFake{state: FullScanState{LastFinishedAt: &finishedAt, LastFinishedStatus: &lastStatus}}, 24).GetScanStatus()

		if status.State != ScanStateError {
			t.Errorf("%s: state = %s, want error", lastStatus, status.State)
		}
	}
}

func TestScanStatusComputesNextScanFromLastFinishedAndInterval(t *testing.T) {
	finishedAt := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	completed := "completed"
	status, _ := newStatusService(&repositoryFake{state: FullScanState{LastFinishedAt: &finishedAt, LastFinishedStatus: &completed}}, 6).GetScanStatus()

	expectedNextScan := time.Date(2026, 12, 4, 16, 0, 0, 0, time.UTC)
	if status.State != ScanStateUpToDate || !status.NextScanAt.Equal(expectedNextScan) {
		t.Errorf("unexpected status: %+v", status)
	}
}

func TestScanStatusPropagatesRepositoryError(t *testing.T) {
	if _, err := newStatusService(&repositoryFake{err: errors.New("boom")}, 24).GetScanStatus(); err == nil {
		t.Error("expected error")
	}
}

func TestPendingStagesDelegatesToRepository(t *testing.T) {
	service := newStatusService(&repositoryFake{pendingStages: PendingStagesDto{Checksum: 5}}, 24)

	pendingStages, err := service.GetPendingStages()

	if err != nil || pendingStages.Checksum != 5 {
		t.Errorf("pendingStages = %+v, err = %v", pendingStages, err)
	}
}
