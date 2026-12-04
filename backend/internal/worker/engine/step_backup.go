package engine

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"syscall"
	"time"

	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/internal/api/v1/storagerunreport"
	"nas-go/api/internal/storagevolume"
	backupengine "nas-go/api/internal/worker/backup"
	"nas-go/api/internal/worker/job"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
)

// executeBackupRunStep runs one incremental backup pass with the options
// resolved from the persisted settings. A disabled or unconfigured backup
// skips the step without a report; a pass that finds nothing to do also skips
// (so the daily job does not pile "0 files copied" notifications on the
// operator) but still records a completed report.
func executeBackupRunStep(context *WorkerContext, step jobs.StepModel) error {
	if context == nil || context.BackupService == nil {
		return fmt.Errorf("backup service is required for backup_run step")
	}

	startedAt := time.Now()
	enabled, opts, err := context.BackupService.RunOptions()
	if err != nil {
		applog.Error("backup run options failed", "error", err.Error())
		recordBackupReport(context, step, startedAt, backupengine.Stats{}, err)
		emitBackupFailure(context, "NOTIFICATION_BACKUP_FAILED_REASON_SETTINGS")
		return err
	}
	if !enabled {
		return ErrStepSkipped
	}

	stats, runErr := backupengine.Run(opts)
	recordBackupReport(context, step, startedAt, stats, runErr)
	if runErr != nil {
		applog.Error("backup run failed", "error", runErr.Error())
		emitBackupFailure(context, backupRunFailureReasonKey(runErr))
		return runErr
	}

	if stats.Copied == 0 && stats.Versioned == 0 && stats.Purged == 0 && stats.Failures == 0 {
		return ErrStepSkipped
	}

	emitBackupCompletion(context, stats)
	return nil
}

func emitBackupCompletion(context *WorkerContext, stats backupengine.Stats) {
	notificationType, titleKey, messageKey := "info", "NOTIFICATION_BACKUP_COMPLETED_TITLE", "NOTIFICATION_BACKUP_COMPLETED_MESSAGE"
	if stats.Failures > 0 {
		notificationType = "warning"
		titleKey = "NOTIFICATION_BACKUP_COMPLETED_WITH_FAILURES_TITLE"
		messageKey = "NOTIFICATION_BACKUP_COMPLETED_WITH_FAILURES_MESSAGE"
	}
	emitScreenNotification(
		context,
		notifications.NotificationScreenBackup,
		notificationType,
		i18n.GetMessage(titleKey),
		i18n.Translate(messageKey, stats.Copied, stats.Versioned, stats.Failures),
		"backup_run",
	)
}

func recordBackupReport(context *WorkerContext, step jobs.StepModel, startedAt time.Time, stats backupengine.Stats, runErr error) {
	failedItems := stats.FailedItems
	if runErr != nil {
		failedItems = abortedRunFailedItems(runErr)
	}
	recordRunReport(context, storagerunreport.ReportModel{
		JobID:       step.JobID,
		RunKind:     storagerunreport.RunKindBackup,
		Outcome:     storagerunreport.OutcomeFor(runErr != nil, stats.Failures),
		StartedAt:   startedAt,
		EndedAt:     time.Now(),
		Copied:      stats.Copied,
		Versioned:   stats.Versioned,
		Purged:      stats.Purged,
		Failures:    stats.Failures,
		FailedItems: failedItems,
	})
}

func backupRunFailureReasonKey(runErr error) string {
	if errors.Is(runErr, storagevolume.ErrVolumeUnavailable) {
		return "NOTIFICATION_BACKUP_VOLUME_UNAVAILABLE"
	}
	if errors.Is(runErr, syscall.ENOSPC) {
		return "NOTIFICATION_BACKUP_FAILED_REASON_NO_SPACE"
	}
	if errors.Is(runErr, fs.ErrPermission) {
		return "NOTIFICATION_BACKUP_FAILED_REASON_NOT_WRITABLE"
	}
	return "NOTIFICATION_BACKUP_FAILED_REASON_UNKNOWN"
}

func emitBackupFailure(context *WorkerContext, reasonKey string) {
	emitScreenNotification(
		context,
		notifications.NotificationScreenBackup,
		"error",
		i18n.GetMessage("NOTIFICATION_BACKUP_FAILED_TITLE"),
		i18n.Translate("NOTIFICATION_BACKUP_FAILED_MESSAGE", i18n.GetMessage(reasonKey)),
		"backup_run",
	)
}

// startBackupScheduler polls the backup schedule once a minute and enqueues a
// backup_run job when the configured interval has elapsed. The whole policy
// (feature on, destination set, no run in flight, interval) lives in
// NextRunDue, so the loop stays a dumb ticker.
func startBackupScheduler(context *WorkerContext) {
	if context == nil || context.BackupService == nil || context.JobOrchestrator == nil {
		return
	}
	for {
		time.Sleep(time.Minute)
		maybeEnqueueBackupRun(context, time.Now())
	}
}

func maybeEnqueueBackupRun(context *WorkerContext, now time.Time) {
	due, err := context.BackupService.NextRunDue(now)
	if err != nil {
		log.Printf("[backup] could not evaluate schedule: %v\n", err)
		return
	}
	if !due {
		return
	}

	plan := PlannedJob{
		Type:     job.JobTypeBackupRun,
		Priority: job.JobPriorityLow,
		Steps: []PlannedStep{
			{
				Key:         "backup_run",
				Type:        job.StepTypeBackupRun,
				MaxAttempts: 1,
			},
		},
	}

	jobID, createErr := context.JobOrchestrator.CreateJob(plan)
	if createErr != nil {
		log.Printf("[backup] failed to enqueue backup_run job: %v\n", createErr)
		return
	}
	if jobID > 0 {
		log.Printf("backup_run job enqueued id=%d\n", jobID)
	}
}
