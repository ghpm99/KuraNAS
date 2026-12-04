package engine

import (
	"errors"
	"fmt"
	"log"
	"time"

	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/internal/api/v1/storagerunreport"
	"nas-go/api/internal/storagevolume"
	"nas-go/api/internal/worker/job"
	tieringengine "nas-go/api/internal/worker/tiering"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
)

// executeTierMigrationStep runs one hot↔cold migration pass with the plan
// resolved from the persisted settings. A disabled or unconfigured feature
// skips the step without a report; a pass that moves nothing also skips (so the
// nightly job does not pile "0 files migrated" notifications on the operator)
// but still records a completed report.
func executeTierMigrationStep(context *WorkerContext, step jobs.StepModel) error {
	if context == nil || context.TieringService == nil {
		return fmt.Errorf("tiering service is required for tier_migration step")
	}

	startedAt := time.Now()
	enabled, coldDir, promotions, demotions, err := context.TieringService.MigrationPlan(startedAt)
	if err != nil {
		applog.Error("tier migration plan failed", "error", err.Error())
		recordTieringReport(context, step, startedAt, tieringengine.Stats{}, err)
		emitTieringFailure(context, "NOTIFICATION_TIERING_FAILED_REASON_PLAN")
		return err
	}
	if !enabled {
		return ErrStepSkipped
	}
	if len(promotions) == 0 && len(demotions) == 0 {
		recordTieringReport(context, step, startedAt, tieringengine.Stats{}, nil)
		return ErrStepSkipped
	}

	stats, runErr := tieringengine.Run(coldDir, promotions, demotions, context.TieringService.SetPhysicalPath)
	recordTieringReport(context, step, startedAt, stats, runErr)
	if runErr != nil {
		applog.Error("tier migration run failed", "error", runErr.Error())
		emitTieringFailure(context, tieringRunFailureReasonKey(runErr))
		return runErr
	}

	emitTieringCompletion(context, stats)
	return nil
}

func emitTieringCompletion(context *WorkerContext, stats tieringengine.Stats) {
	notificationType, titleKey, messageKey := "info", "NOTIFICATION_TIERING_COMPLETED_TITLE", "NOTIFICATION_TIERING_COMPLETED_MESSAGE"
	if stats.Failures > 0 {
		notificationType = "warning"
		titleKey = "NOTIFICATION_TIERING_COMPLETED_WITH_FAILURES_TITLE"
		messageKey = "NOTIFICATION_TIERING_COMPLETED_WITH_FAILURES_MESSAGE"
	}
	emitScreenNotification(
		context,
		notifications.NotificationScreenTiering,
		notificationType,
		i18n.GetMessage(titleKey),
		i18n.Translate(messageKey, stats.Demoted, stats.Promoted, stats.Failures),
		"tier_migration",
	)
}

func recordTieringReport(context *WorkerContext, step jobs.StepModel, startedAt time.Time, stats tieringengine.Stats, runErr error) {
	failedItems := stats.FailedItems
	if runErr != nil {
		failedItems = abortedRunFailedItems(runErr)
	}
	recordRunReport(context, storagerunreport.ReportModel{
		JobID:       step.JobID,
		RunKind:     storagerunreport.RunKindTiering,
		Outcome:     storagerunreport.OutcomeFor(runErr != nil, stats.Failures),
		StartedAt:   startedAt,
		EndedAt:     time.Now(),
		Demoted:     stats.Demoted,
		Promoted:    stats.Promoted,
		Failures:    stats.Failures,
		FailedItems: failedItems,
	})
}

func tieringRunFailureReasonKey(runErr error) string {
	if errors.Is(runErr, storagevolume.ErrVolumeUnavailable) {
		return "NOTIFICATION_TIERING_VOLUME_UNAVAILABLE"
	}
	return "NOTIFICATION_TIERING_FAILED_REASON_PLAN"
}

func emitTieringFailure(context *WorkerContext, reasonKey string) {
	emitScreenNotification(
		context,
		notifications.NotificationScreenTiering,
		"error",
		i18n.GetMessage("NOTIFICATION_TIERING_FAILED_TITLE"),
		i18n.Translate("NOTIFICATION_TIERING_FAILED_MESSAGE", i18n.GetMessage(reasonKey)),
		"tier_migration",
	)
}

// startTieringScheduler polls the migration schedule once a minute and enqueues
// a tier_migration job when the configured interval has elapsed. The whole
// policy lives in NextRunDue, so the loop stays a dumb ticker.
func startTieringScheduler(context *WorkerContext) {
	if context == nil || context.TieringService == nil || context.JobOrchestrator == nil {
		return
	}
	for {
		time.Sleep(time.Minute)
		maybeEnqueueTierMigration(context, time.Now())
	}
}

func maybeEnqueueTierMigration(context *WorkerContext, now time.Time) {
	due, err := context.TieringService.NextRunDue(now)
	if err != nil {
		log.Printf("[tiering] could not evaluate schedule: %v\n", err)
		return
	}
	if !due {
		return
	}

	plan := PlannedJob{
		Type:     job.JobTypeTierMigration,
		Priority: job.JobPriorityLow,
		Steps: []PlannedStep{
			{
				Key:         "tier_migration",
				Type:        job.StepTypeTierMigration,
				MaxAttempts: 1,
			},
		},
	}

	jobID, createErr := context.JobOrchestrator.CreateJob(plan)
	if createErr != nil {
		log.Printf("[tiering] failed to enqueue tier_migration job: %v\n", createErr)
		return
	}
	if jobID > 0 {
		log.Printf("tier_migration job enqueued id=%d\n", jobID)
	}
}
