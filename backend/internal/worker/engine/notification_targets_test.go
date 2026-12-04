package engine

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	jobsapi "nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/internal/config"
	backupengine "nas-go/api/internal/worker/backup"
	jobdomain "nas-go/api/internal/worker/job"
	tieringengine "nas-go/api/internal/worker/tiering"
	"nas-go/api/pkg/utils"
)

type failingCreateJobsRepository struct {
	*fakeJobsRepository
}

func (repository *failingCreateJobsRepository) CreateJob(tx *sql.Tx, job jobsapi.JobModel) (jobsapi.JobModel, error) {
	return jobsapi.JobModel{}, errors.New("create job failed")
}

func requireScreenTarget(t *testing.T, dto notifications.CreateNotificationDto, screenID notifications.NotificationScreenID) {
	t.Helper()
	expected, err := notifications.NewScreenTarget(screenID)
	if err != nil {
		t.Fatalf("build expected target: %v", err)
	}
	if dto.Target == nil || *dto.Target != expected {
		t.Fatalf("expected screen target %q, got %v", screenID, dto.Target)
	}
}

func TestBackupNotificationsCarryBackupScreenTarget(t *testing.T) {
	failingNotifier := &fakeWorkerNotifSvc{}
	failingContext := &WorkerContext{
		NotificationService: failingNotifier,
		BackupService:       &fakeBackupService{optsErr: errors.New("options failed")},
	}
	if err := executeBackupRunStep(failingContext, jobsapi.StepModel{}); err == nil {
		t.Fatalf("expected backup failure")
	}
	if len(failingNotifier.dtos) != 1 {
		t.Fatalf("expected one failure notification, got %d", len(failingNotifier.dtos))
	}
	requireScreenTarget(t, failingNotifier.dtos[0], notifications.NotificationScreenBackup)

	sourceDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(sourceDir, "doc.txt"), []byte("payload"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	completedNotifier := &fakeWorkerNotifSvc{}
	completedContext := &WorkerContext{
		NotificationService: completedNotifier,
		BackupService: &fakeBackupService{enabled: true, opts: backupengine.Options{
			Roots:         []backupengine.Root{{Label: "main", Path: sourceDir}},
			Destination:   markedVolumeDir(t),
			RetentionDays: 30,
		}},
	}
	if err := executeBackupRunStep(completedContext, jobsapi.StepModel{}); err != nil {
		t.Fatalf("backup step error: %v", err)
	}
	if len(completedNotifier.dtos) != 1 {
		t.Fatalf("expected one completion notification, got %d", len(completedNotifier.dtos))
	}
	requireScreenTarget(t, completedNotifier.dtos[0], notifications.NotificationScreenBackup)
}

func TestTieringNotificationsCarryTieringScreenTarget(t *testing.T) {
	failingNotifier := &fakeWorkerNotifSvc{}
	failingContext := &WorkerContext{
		NotificationService: failingNotifier,
		TieringService:      &fakeTieringService{planErr: errors.New("plan failed")},
	}
	if err := executeTierMigrationStep(failingContext, jobsapi.StepModel{}); err == nil {
		t.Fatalf("expected tiering failure")
	}
	if len(failingNotifier.dtos) != 1 {
		t.Fatalf("expected one failure notification, got %d", len(failingNotifier.dtos))
	}
	requireScreenTarget(t, failingNotifier.dtos[0], notifications.NotificationScreenTiering)

	hotFile := filepath.Join(t.TempDir(), "movie.bin")
	if err := os.WriteFile(hotFile, []byte("payload"), 0o644); err != nil {
		t.Fatalf("write hot file: %v", err)
	}
	completedNotifier := &fakeWorkerNotifSvc{}
	completedContext := &WorkerContext{
		NotificationService: completedNotifier,
		TieringService: &fakeTieringService{
			enabled:   true,
			coldDir:   markedVolumeDir(t),
			demotions: []tieringengine.Demotion{{FileID: 1, HotPath: hotFile}},
		},
	}
	if err := executeTierMigrationStep(completedContext, jobsapi.StepModel{}); err != nil {
		t.Fatalf("tiering step error: %v", err)
	}
	if len(completedNotifier.dtos) != 1 {
		t.Fatalf("expected one completion notification, got %d", len(completedNotifier.dtos))
	}
	requireScreenTarget(t, completedNotifier.dtos[0], notifications.NotificationScreenTiering)
}

func TestIndexingNotificationsCarryIndexingScreenTarget(t *testing.T) {
	previousConfig := config.AppConfig
	t.Cleanup(func() { config.AppConfig = previousConfig })
	config.AppConfig.EntryPoint = t.TempDir()

	enqueuedNotifier := &fakeWorkerNotifSvc{}
	enqueuedContext := &WorkerContext{
		NotificationService: enqueuedNotifier,
		JobOrchestrator:     NewJobOrchestrator(newFakeJobsRepository(), nil),
	}
	startWorkersScheduler(enqueuedContext)
	if len(enqueuedNotifier.dtos) == 0 {
		t.Fatalf("expected startup scan notification")
	}
	requireScreenTarget(t, enqueuedNotifier.dtos[0], notifications.NotificationScreenIndexing)

	failingNotifier := &fakeWorkerNotifSvc{}
	failingContext := &WorkerContext{
		NotificationService: failingNotifier,
		JobOrchestrator:     NewJobOrchestrator(&failingCreateJobsRepository{newFakeJobsRepository()}, nil),
	}
	startWorkersScheduler(failingContext)
	if len(failingNotifier.dtos) == 0 {
		t.Fatalf("expected startup scan failure notification")
	}
	requireScreenTarget(t, failingNotifier.dtos[0], notifications.NotificationScreenIndexing)

	scanDirNotifier := &fakeWorkerNotifSvc{}
	scanDirContext := &WorkerContext{
		NotificationService: scanDirNotifier,
		JobOrchestrator:     failingContext.JobOrchestrator,
	}
	handleTask(1, scanDirContext, utils.Task{Type: utils.ScanDir, Data: config.AppConfig.EntryPoint})
	if len(scanDirNotifier.dtos) != 1 {
		t.Fatalf("expected one directory scan failure notification, got %d", len(scanDirNotifier.dtos))
	}
	requireScreenTarget(t, scanDirNotifier.dtos[0], notifications.NotificationScreenIndexing)

	scanFilesNotifier := &fakeWorkerNotifSvc{}
	scanFilesContext := &WorkerContext{
		NotificationService: scanFilesNotifier,
		JobOrchestrator:     failingContext.JobOrchestrator,
	}
	handleTask(1, scanFilesContext, utils.Task{Type: utils.ScanFiles})
	for _, dto := range scanFilesNotifier.dtos {
		requireScreenTarget(t, dto, notifications.NotificationScreenIndexing)
	}
}

func TestJobFailedNotificationCarriesJobTargetForEveryJobType(t *testing.T) {
	jobTypes := []jobdomain.JobType{jobdomain.JobTypeStartupScan, jobdomain.JobTypeUploadProcess, jobdomain.JobTypeBackupRun}
	for _, jobType := range jobTypes {
		notifier := &fakeWorkerNotifSvc{}
		scheduler := NewJobScheduler(newFakeJobsRepository(), map[jobdomain.StepType]StepExecutor{})
		wireSchedulerObservers(&WorkerContext{JobScheduler: scheduler, NotificationService: notifier})

		scheduler.onJobFinished(42, string(jobType), jobdomain.JobStatusFailed)

		if len(notifier.dtos) != 1 {
			t.Fatalf("%s: expected one notification, got %d", jobType, len(notifier.dtos))
		}
		expected := notifications.EntityTargetForID(notifications.NotificationTargetJob, 42)
		if notifier.dtos[0].Target == nil || *notifier.dtos[0].Target != *expected {
			t.Fatalf("%s: expected job target, got %v", jobType, notifier.dtos[0].Target)
		}
	}
}

func TestScreenTargetOrNilReturnsNilForUnknownScreen(t *testing.T) {
	if target := notifications.ScreenTargetOrNil(notifications.NotificationScreenID("unknown")); target != nil {
		t.Fatalf("expected nil target, got %v", target)
	}
	notifier := &fakeWorkerNotifSvc{}
	emitScreenNotification(&WorkerContext{NotificationService: notifier}, notifications.NotificationScreenID("unknown"), "info", "t", "m", "")
	if len(notifier.dtos) != 1 || notifier.dtos[0].Target != nil {
		t.Fatalf("expected notification emitted without target")
	}
}
