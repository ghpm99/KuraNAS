package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	jobsapi "nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/api/v1/storagerunreport"
	"nas-go/api/internal/storagevolume"
	backupengine "nas-go/api/internal/worker/backup"
	"nas-go/api/internal/worker/runfailure"
	tieringengine "nas-go/api/internal/worker/tiering"
)

type fakeRunReportRecorder struct {
	reports []storagerunreport.ReportModel
	err     error
}

func (f *fakeRunReportRecorder) Insert(report storagerunreport.ReportModel) error {
	f.reports = append(f.reports, report)
	return f.err
}

const reportedJobID = 77

func markedRootDir(t *testing.T) string {
	t.Helper()
	rootDir := t.TempDir()
	if err := storagevolume.InitializeRoot(rootDir); err != nil {
		t.Fatalf("mark root: %v", err)
	}
	return rootDir
}

func backupContextWith(t *testing.T, recorder *fakeRunReportRecorder, notifier *fakeWorkerNotifSvc, service *fakeBackupService) *WorkerContext {
	t.Helper()
	return &WorkerContext{BackupService: service, RunReportRecorder: recorder, NotificationService: notifier}
}

func tieringContextWith(recorder *fakeRunReportRecorder, notifier *fakeWorkerNotifSvc, service *fakeTieringService) *WorkerContext {
	return &WorkerContext{TieringService: service, RunReportRecorder: recorder, NotificationService: notifier}
}

func requireSingleReport(t *testing.T, recorder *fakeRunReportRecorder) storagerunreport.ReportModel {
	t.Helper()
	if len(recorder.reports) != 1 {
		t.Fatalf("expected one report, got %+v", recorder.reports)
	}
	return recorder.reports[0]
}

func TestBackupStepRecordsCompletedReport(t *testing.T) {
	sourceDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(sourceDir, "doc.txt"), []byte("payload"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	recorder := &fakeRunReportRecorder{}
	notifier := &fakeWorkerNotifSvc{}
	service := &fakeBackupService{enabled: true, opts: backupengine.Options{
		Roots:         []backupengine.Root{{Label: "main", Path: sourceDir}},
		Destination:   markedVolumeDir(t),
		RetentionDays: 30,
	}}

	if err := executeBackupRunStep(backupContextWith(t, recorder, notifier, service), jobsapi.StepModel{JobID: reportedJobID}); err != nil {
		t.Fatalf("backup step: %v", err)
	}

	report := requireSingleReport(t, recorder)
	if report.JobID != reportedJobID || report.RunKind != storagerunreport.RunKindBackup || report.Outcome != storagerunreport.OutcomeCompleted {
		t.Fatalf("unexpected report: %+v", report)
	}
	if report.Copied != 1 || report.Failures != 0 || report.EndedAt.Before(report.StartedAt) {
		t.Fatalf("unexpected counters: %+v", report)
	}
	if len(notifier.dtos) != 1 || notifier.dtos[0].Type != "info" {
		t.Fatalf("expected one info notification, got %+v", notifier.dtos)
	}
}

func TestBackupStepWithFailuresRecordsPartialReportAndWarns(t *testing.T) {
	sourceDir := t.TempDir()
	if err := os.Symlink(filepath.Join(sourceDir, "inexistente"), filepath.Join(sourceDir, "quebrado.txt")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	recorder := &fakeRunReportRecorder{}
	notifier := &fakeWorkerNotifSvc{}
	service := &fakeBackupService{enabled: true, opts: backupengine.Options{
		Roots:         []backupengine.Root{{Label: "main", Path: sourceDir}},
		Destination:   markedVolumeDir(t),
		RetentionDays: 30,
	}}

	if err := executeBackupRunStep(backupContextWith(t, recorder, notifier, service), jobsapi.StepModel{JobID: reportedJobID}); err != nil {
		t.Fatalf("backup step: %v", err)
	}

	report := requireSingleReport(t, recorder)
	if report.Outcome != storagerunreport.OutcomeCompletedWithFailures || report.Failures != 1 || len(report.FailedItems) != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
	if report.FailedItems[0].ReasonKey != runfailure.ReasonMissing {
		t.Fatalf("reason key = %q", report.FailedItems[0].ReasonKey)
	}
	if len(notifier.dtos) != 1 || notifier.dtos[0].Type != "warning" {
		t.Fatalf("expected one warning notification, got %+v", notifier.dtos)
	}
}

func TestBackupStepThatAbortsRecordsFailedReportWithEmptyPathItem(t *testing.T) {
	recorder := &fakeRunReportRecorder{}
	notifier := &fakeWorkerNotifSvc{}
	service := &fakeBackupService{enabled: true, opts: backupengine.Options{
		Roots:       []backupengine.Root{{Label: "Casa", Path: t.TempDir()}},
		Destination: t.TempDir(),
	}}

	err := executeBackupRunStep(backupContextWith(t, recorder, notifier, service), jobsapi.StepModel{JobID: reportedJobID})

	if err == nil {
		t.Fatalf("expected the run error")
	}
	report := requireSingleReport(t, recorder)
	if report.Outcome != storagerunreport.OutcomeFailed || len(report.FailedItems) != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
	if report.FailedItems[0].Path != "" || report.FailedItems[0].ReasonKey != runfailure.ReasonUnavailable {
		t.Fatalf("unexpected failed item: %+v", report.FailedItems[0])
	}
	if len(notifier.dtos) != 1 || notifier.dtos[0].Type != "error" {
		t.Fatalf("expected one error notification, got %+v", notifier.dtos)
	}
}

func TestBackupStepRecordsNothingWhenDisabled(t *testing.T) {
	recorder := &fakeRunReportRecorder{}

	err := executeBackupRunStep(backupContextWith(t, recorder, &fakeWorkerNotifSvc{}, &fakeBackupService{}), jobsapi.StepModel{JobID: reportedJobID})

	if !errors.Is(err, ErrStepSkipped) || len(recorder.reports) != 0 {
		t.Fatalf("err=%v reports=%+v", err, recorder.reports)
	}
}

func TestBackupStepWithNothingToDoStaysSilentButRecordsCompletedReport(t *testing.T) {
	recorder := &fakeRunReportRecorder{}
	notifier := &fakeWorkerNotifSvc{}
	service := &fakeBackupService{enabled: true, opts: backupengine.Options{
		Roots:         []backupengine.Root{{Label: "main", Path: markedRootDir(t)}},
		Destination:   markedVolumeDir(t),
		RetentionDays: 30,
	}}

	err := executeBackupRunStep(backupContextWith(t, recorder, notifier, service), jobsapi.StepModel{JobID: reportedJobID})

	if !errors.Is(err, ErrStepSkipped) || len(notifier.dtos) != 0 {
		t.Fatalf("err=%v notifications=%+v", err, notifier.dtos)
	}
	if report := requireSingleReport(t, recorder); report.Outcome != storagerunreport.OutcomeCompleted {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestBackupStepSurvivesRecorderFailure(t *testing.T) {
	recorder := &fakeRunReportRecorder{err: errors.New("db down")}
	service := &fakeBackupService{enabled: true, opts: backupengine.Options{
		Roots:         []backupengine.Root{{Label: "main", Path: markedRootDir(t)}},
		Destination:   markedVolumeDir(t),
		RetentionDays: 30,
	}}

	err := executeBackupRunStep(backupContextWith(t, recorder, &fakeWorkerNotifSvc{}, service), jobsapi.StepModel{JobID: reportedJobID})

	if !errors.Is(err, ErrStepSkipped) {
		t.Fatalf("a failure to persist must not change the run result, got %v", err)
	}
}

func demotionFixture(t *testing.T, isHotFilePresent bool) (string, tieringengine.Demotion) {
	t.Helper()
	dir := t.TempDir()
	hotPath := filepath.Join(dir, "hot", "a.txt")
	if isHotFilePresent {
		if err := os.MkdirAll(filepath.Dir(hotPath), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(hotPath, []byte("payload"), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	coldDir := markedColdDir(t, dir)
	return coldDir, tieringengine.Demotion{FileID: 1, HotPath: hotPath, ColdPath: filepath.Join(coldDir, "a.txt")}
}

func TestTieringStepRecordsCompletedReport(t *testing.T) {
	coldDir, demotion := demotionFixture(t, true)
	recorder := &fakeRunReportRecorder{}
	notifier := &fakeWorkerNotifSvc{}
	service := &fakeTieringService{enabled: true, coldDir: coldDir, demotions: []tieringengine.Demotion{demotion}}

	if err := executeTierMigrationStep(tieringContextWith(recorder, notifier, service), jobsapi.StepModel{JobID: reportedJobID}); err != nil {
		t.Fatalf("tier step: %v", err)
	}

	report := requireSingleReport(t, recorder)
	if report.JobID != reportedJobID || report.RunKind != storagerunreport.RunKindTiering || report.Outcome != storagerunreport.OutcomeCompleted || report.Demoted != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
	if len(notifier.dtos) != 1 || notifier.dtos[0].Type != "info" {
		t.Fatalf("expected one info notification, got %+v", notifier.dtos)
	}
}

func TestTieringStepWithFailedDemotionRecordsPartialReportAndWarns(t *testing.T) {
	coldDir, demotion := demotionFixture(t, false)
	recorder := &fakeRunReportRecorder{}
	notifier := &fakeWorkerNotifSvc{}
	service := &fakeTieringService{enabled: true, coldDir: coldDir, demotions: []tieringengine.Demotion{demotion}}

	if err := executeTierMigrationStep(tieringContextWith(recorder, notifier, service), jobsapi.StepModel{JobID: reportedJobID}); err != nil {
		t.Fatalf("tier step: %v", err)
	}

	report := requireSingleReport(t, recorder)
	if report.Outcome != storagerunreport.OutcomeCompletedWithFailures || report.Failures != 1 || len(report.FailedItems) != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
	if report.FailedItems[0].ReasonKey != runfailure.ReasonMissing {
		t.Fatalf("reason key = %q", report.FailedItems[0].ReasonKey)
	}
	if len(notifier.dtos) != 1 || notifier.dtos[0].Type != "warning" {
		t.Fatalf("expected one warning notification, got %+v", notifier.dtos)
	}
}

func TestTieringStepThatFailsRecordsFailedReport(t *testing.T) {
	recorder := &fakeRunReportRecorder{}
	service := &fakeTieringService{planErr: errors.New("plan offline")}

	err := executeTierMigrationStep(tieringContextWith(recorder, &fakeWorkerNotifSvc{}, service), jobsapi.StepModel{JobID: reportedJobID})

	if err == nil {
		t.Fatalf("expected the plan error")
	}
	report := requireSingleReport(t, recorder)
	if report.Outcome != storagerunreport.OutcomeFailed || len(report.FailedItems) != 1 || report.FailedItems[0].Path != "" || report.FailedItems[0].ReasonKey != runfailure.ReasonUnknown {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestTieringStepRecordsNothingWhenDisabledAndCompletedWhenNoWork(t *testing.T) {
	disabledRecorder := &fakeRunReportRecorder{}
	if err := executeTierMigrationStep(tieringContextWith(disabledRecorder, &fakeWorkerNotifSvc{}, &fakeTieringService{}), jobsapi.StepModel{}); !errors.Is(err, ErrStepSkipped) || len(disabledRecorder.reports) != 0 {
		t.Fatalf("disabled: err=%v reports=%+v", err, disabledRecorder.reports)
	}

	idleRecorder := &fakeRunReportRecorder{}
	notifier := &fakeWorkerNotifSvc{}
	idleService := &fakeTieringService{enabled: true, coldDir: "/mnt/cold"}
	if err := executeTierMigrationStep(tieringContextWith(idleRecorder, notifier, idleService), jobsapi.StepModel{JobID: reportedJobID}); !errors.Is(err, ErrStepSkipped) || len(notifier.dtos) != 0 {
		t.Fatalf("idle: err=%v notifications=%+v", err, notifier.dtos)
	}
	if report := requireSingleReport(t, idleRecorder); report.Outcome != storagerunreport.OutcomeCompleted {
		t.Fatalf("unexpected idle report: %+v", report)
	}
}
