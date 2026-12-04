package engine

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"

	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/internal/config"
	jobdomain "nas-go/api/internal/worker/job"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/utils"
)

func translatedMessageForTest(key string) string {
	return i18n.GetMessage(key)
}

const rawFailureText = "dial tcp 10.0.0.9: connection refused"

func requireCleanNotificationText(t *testing.T, label string, dto notifications.CreateNotificationDto, serverPath string) {
	t.Helper()
	text := dto.Title + " " + dto.Message
	if strings.TrimSpace(dto.Message) == "" {
		t.Fatalf("%s: message must not be empty", label)
	}
	if strings.Contains(text, rawFailureText) {
		t.Fatalf("%s: raw error leaked: %q", label, text)
	}
	if serverPath != "" && strings.Contains(text, serverPath) {
		t.Fatalf("%s: server path leaked: %q", label, text)
	}
	lowered := strings.ToLower(text)
	for _, forbidden := range []string{"log", "%!", "lista de trabalhos"} {
		if strings.Contains(lowered, forbidden) {
			t.Fatalf("%s: forbidden text %q in %q", label, forbidden, text)
		}
	}
	metadata, _ := dto.Metadata.(map[string]any)
	for key, value := range metadata {
		if asText, isText := value.(string); isText && strings.HasPrefix(asText, "/") {
			t.Fatalf("%s: metadata %s carries an absolute path: %q", label, key, asText)
		}
	}
}

func TestMain(m *testing.M) {
	_ = i18n.LoadTranslations()
	os.Exit(m.Run())
}

func TestStartupAndFileScanFailuresNotifyWithoutRawError(t *testing.T) {
	previousConfig := config.AppConfig
	t.Cleanup(func() { config.AppConfig = previousConfig })
	entryPoint := t.TempDir()
	config.AppConfig.EntryPoint = entryPoint

	notifier := &fakeWorkerNotifSvc{}
	failingOrchestrator := NewJobOrchestrator(&failingCreateJobsRepository{newFakeJobsRepository()}, nil)
	workerContext := &WorkerContext{NotificationService: notifier, JobOrchestrator: failingOrchestrator}

	startWorkersScheduler(workerContext)
	handleTask(1, workerContext, utils.Task{Type: utils.ScanFiles})
	handleTask(1, workerContext, utils.Task{Type: utils.ScanDir, Data: entryPoint})

	if len(notifier.dtos) < 3 {
		t.Fatalf("expected startup, file scan and directory scan failures, got %d", len(notifier.dtos))
	}
	for position, dto := range notifier.dtos {
		requireCleanNotificationText(t, fmt.Sprintf("scan failure %d", position), dto, entryPoint)
	}
}

func TestJobFailedNotificationNamesTranslatedTypeAndReason(t *testing.T) {
	for _, status := range []jobdomain.JobStatus{jobdomain.JobStatusFailed, jobdomain.JobStatusPartialFail} {
		notifier := &fakeWorkerNotifSvc{}
		scheduler := NewJobScheduler(newFakeJobsRepository(), map[jobdomain.StepType]StepExecutor{})
		wireSchedulerObservers(&WorkerContext{JobScheduler: scheduler, NotificationService: notifier})

		scheduler.onJobFinished(7, string(jobdomain.JobTypeBackupRun), status)

		requireCleanNotificationText(t, string(status), notifier.dtos[0], "")
		if strings.Contains(notifier.dtos[0].Message, string(jobdomain.JobTypeBackupRun)) {
			t.Fatalf("%s: raw job type leaked: %q", status, notifier.dtos[0].Message)
		}
	}
}

func TestSchedulerStallNotificationHasNoLogReference(t *testing.T) {
	notifier := &fakeWorkerNotifSvc{}
	scheduler := NewJobScheduler(newFakeJobsRepository(), map[jobdomain.StepType]StepExecutor{})
	wireSchedulerObservers(&WorkerContext{JobScheduler: scheduler, NotificationService: notifier})

	scheduler.onStall(4)

	requireCleanNotificationText(t, "stall", notifier.dtos[0], "")
}

func TestBackupFailureNotificationStatesATranslatedReason(t *testing.T) {
	reasonCases := map[string]error{
		"no space":     fmt.Errorf("copy: %w", syscall.ENOSPC),
		"not writable": fmt.Errorf("copy: %w", syscall.EACCES),
		"unknown":      errors.New(rawFailureText),
	}
	messages := map[string]bool{}
	for label, runErr := range reasonCases {
		notifier := &fakeWorkerNotifSvc{}

		emitBackupFailure(&WorkerContext{NotificationService: notifier}, backupRunFailureReasonKey(runErr))

		requireCleanNotificationText(t, label, notifier.dtos[0], "")
		messages[notifier.dtos[0].Message] = true
	}
	if len(messages) != len(reasonCases) {
		t.Fatalf("each failure category needs its own reason, got %v", messages)
	}
}

func TestTieringFailureNotificationStatesATranslatedReason(t *testing.T) {
	notifier := &fakeWorkerNotifSvc{}

	emitTieringFailure(&WorkerContext{NotificationService: notifier}, "NOTIFICATION_TIERING_FAILED_REASON_PLAN")

	requireCleanNotificationText(t, "tiering", notifier.dtos[0], "")
}

func TestTakeoutFailureMessagesHaveNoLogReference(t *testing.T) {
	for _, failure := range []error{errors.New(rawFailureText), syscall.ENOSPC, syscall.EACCES} {
		message := translatedMessageForTest(takeoutFailureMessageKey(failure))
		requireCleanNotificationText(t, failure.Error(), notifications.CreateNotificationDto{Message: message}, "")
	}
}

func TestRemoteFetchFailureNotificationStatesTheDownloadReason(t *testing.T) {
	fetchStep, notifier := remoteFetchStepRunning(t, "exit 0\n")

	notifyRemoteFetchOutcome(
		&WorkerContext{NotificationService: notifier},
		fetchStep,
		failedBecause("INGEST_DOWNLOAD_ERROR_TIMEOUT", errors.New(rawFailureText)),
	)

	requireCleanNotificationText(t, "remote fetch", notifier.raised[0], "")
	if !strings.Contains(notifier.raised[0].Message, translatedMessageForTest("INGEST_DOWNLOAD_ERROR_TIMEOUT")) {
		t.Fatalf("expected the translated reason in %q", notifier.raised[0].Message)
	}
}
