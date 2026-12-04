package engine

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	jobsapi "nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/storagevolume"
	jobdomain "nas-go/api/internal/worker/job"
	tieringengine "nas-go/api/internal/worker/tiering"
	"nas-go/api/pkg/i18n"
)

type fakeTieringService struct {
	enabled    bool
	coldDir    string
	promotions []tieringengine.Promotion
	demotions  []tieringengine.Demotion
	planErr    error
	due        bool
	dueErr     error
	setCalls   []int
}

func (f *fakeTieringService) MigrationPlan(now time.Time) (bool, string, []tieringengine.Promotion, []tieringengine.Demotion, error) {
	return f.enabled, f.coldDir, f.promotions, f.demotions, f.planErr
}

func (f *fakeTieringService) SetPhysicalPath(fileID int, physicalPath string) error {
	f.setCalls = append(f.setCalls, fileID)
	return nil
}

func (f *fakeTieringService) NextRunDue(now time.Time) (bool, error) {
	return f.due, f.dueErr
}

func TestExecuteTierMigrationStepRequiresService(t *testing.T) {
	err := executeTierMigrationStep(&WorkerContext{}, jobsapi.StepModel{})
	if err == nil {
		t.Fatalf("expected error without tiering service")
	}
}

func TestExecuteTierMigrationStepSkipsWhenDisabled(t *testing.T) {
	context := &WorkerContext{TieringService: &fakeTieringService{enabled: false}}

	err := executeTierMigrationStep(context, jobsapi.StepModel{})
	if !errors.Is(err, ErrStepSkipped) {
		t.Fatalf("expected ErrStepSkipped, got %v", err)
	}
}

func TestExecuteTierMigrationStepSkipsWhenNoWork(t *testing.T) {
	context := &WorkerContext{TieringService: &fakeTieringService{enabled: true, coldDir: "/mnt/cold"}}

	err := executeTierMigrationStep(context, jobsapi.StepModel{})
	if !errors.Is(err, ErrStepSkipped) {
		t.Fatalf("expected ErrStepSkipped, got %v", err)
	}
}

func TestExecuteTierMigrationStepDemotesFile(t *testing.T) {
	dir := t.TempDir()
	hot := filepath.Join(dir, "hot", "a.txt")
	cold := filepath.Join(dir, "cold", "a.txt")
	if err := os.MkdirAll(filepath.Dir(hot), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(hot, []byte("payload"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	service := &fakeTieringService{
		enabled:   true,
		coldDir:   markedColdDir(t, dir),
		demotions: []tieringengine.Demotion{{FileID: 1, HotPath: hot, ColdPath: cold}},
	}

	if err := executeTierMigrationStep(&WorkerContext{TieringService: service}, jobsapi.StepModel{}); err != nil {
		t.Fatalf("tier step error: %v", err)
	}
	if _, err := os.Stat(cold); err != nil {
		t.Fatalf("expected cold copy at %q: %v", cold, err)
	}
	if len(service.setCalls) != 1 || service.setCalls[0] != 1 {
		t.Fatalf("expected physical_path recorded for file 1, got %v", service.setCalls)
	}
}

func TestExecuteTierMigrationStepEmitsFailureOnPlanError(t *testing.T) {
	service := &fakeTieringService{planErr: errors.New("cold volume offline")}
	context := &WorkerContext{TieringService: service}

	err := executeTierMigrationStep(context, jobsapi.StepModel{})
	if err == nil {
		t.Fatalf("expected the plan error to propagate")
	}
}

func TestMaybeEnqueueTierMigrationSilentOnScheduleError(t *testing.T) {
	repo := newFakeJobsRepository()
	orchestrator := NewJobOrchestrator(repo, nil)
	context := &WorkerContext{
		TieringService:  &fakeTieringService{dueErr: errors.New("db down")},
		JobOrchestrator: orchestrator,
	}

	maybeEnqueueTierMigration(context, time.Now())

	if _, err := repo.GetJobByID(1); err == nil {
		t.Fatalf("a schedule error must not enqueue a job")
	}
}

func TestMaybeEnqueueTierMigrationCreatesJobWhenDue(t *testing.T) {
	repo := newFakeJobsRepository()
	orchestrator := NewJobOrchestrator(repo, nil)
	context := &WorkerContext{
		TieringService:  &fakeTieringService{due: true},
		JobOrchestrator: orchestrator,
	}

	maybeEnqueueTierMigration(context, time.Now())

	jobModel, err := repo.GetJobByID(1)
	if err != nil {
		t.Fatalf("expected tier_migration job to exist: %v", err)
	}
	if jobModel.Type != string(jobdomain.JobTypeTierMigration) {
		t.Fatalf("expected tier_migration job type, got %q", jobModel.Type)
	}
}

func TestMaybeEnqueueTierMigrationDoesNothingWhenNotDue(t *testing.T) {
	repo := newFakeJobsRepository()
	orchestrator := NewJobOrchestrator(repo, nil)
	context := &WorkerContext{
		TieringService:  &fakeTieringService{due: false},
		JobOrchestrator: orchestrator,
	}

	maybeEnqueueTierMigration(context, time.Now())

	if _, err := repo.GetJobByID(1); err == nil {
		t.Fatalf("expected no job to be created")
	}
}

func TestExecuteTierMigrationStepReportsUnavailableVolumeAsErrorNotification(t *testing.T) {
	dir := t.TempDir()
	hot := filepath.Join(dir, "hot.txt")
	if err := os.WriteFile(hot, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	unmountedColdDir := filepath.Join(dir, "cold")
	if err := os.Mkdir(unmountedColdDir, 0o755); err != nil {
		t.Fatal(err)
	}
	notifier := &fakeWorkerNotifSvc{}
	context := &WorkerContext{
		NotificationService: notifier,
		TieringService: &fakeTieringService{
			enabled:   true,
			coldDir:   unmountedColdDir,
			demotions: []tieringengine.Demotion{{FileID: 1, HotPath: hot, ColdPath: filepath.Join(unmountedColdDir, "hot.txt")}},
		},
	}

	err := executeTierMigrationStep(context, jobsapi.StepModel{})

	if !errors.Is(err, storagevolume.ErrVolumeUnavailable) {
		t.Fatalf("expected ErrVolumeUnavailable, got %v", err)
	}
	if len(notifier.dtos) != 1 || notifier.dtos[0].Type != "error" {
		t.Fatalf("expected one error notification, got %+v", notifier.dtos)
	}
	if !strings.Contains(notifier.dtos[0].Message, i18n.GetMessage("NOTIFICATION_TIERING_VOLUME_UNAVAILABLE")) {
		t.Fatalf("notification must state the volume reason, got %q", notifier.dtos[0].Message)
	}
	if _, statErr := os.Stat(hot); statErr != nil {
		t.Fatalf("hot file must stay intact: %v", statErr)
	}
}

func markedColdDir(t *testing.T, dir string) string {
	t.Helper()
	coldDir := filepath.Join(dir, "cold")
	if err := os.MkdirAll(coldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := storagevolume.Initialize(coldDir); err != nil {
		t.Fatalf("mark cold volume: %v", err)
	}
	return coldDir
}
