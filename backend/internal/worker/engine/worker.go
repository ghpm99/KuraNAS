package engine

import (
	"fmt"
	"nas-go/api/internal/api/v1/takeout"
	"nas-go/api/internal/worker/job"
	"time"

	backupapi "nas-go/api/internal/api/v1/backup"
	"nas-go/api/internal/api/v1/configuration"
	"nas-go/api/internal/api/v1/documenttext"
	emailapi "nas-go/api/internal/api/v1/email"
	"nas-go/api/internal/api/v1/files"
	imagedom "nas-go/api/internal/api/v1/image"
	ingestapi "nas-go/api/internal/api/v1/ingest"
	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/api/v1/libraries"
	"nas-go/api/internal/api/v1/music"
	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/internal/api/v1/storagerunreport"
	tieringapi "nas-go/api/internal/api/v1/tiering"
	"nas-go/api/internal/api/v1/video"
	"nas-go/api/internal/config"
	"nas-go/api/internal/roots"
	"nas-go/api/internal/worker/scan"
	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/logger"
	"nas-go/api/pkg/systemevent"
	"nas-go/api/pkg/utils"
)

// AISettingsReader exposes only the AI feature toggles the worker needs, so the
// worker depends on a tiny capability instead of the whole configuration service.
type AISettingsReader interface {
	IsAIImageClassificationEnabled() (bool, error)
}

// CapturePromoter is the slice of the captures domain the capture_promote step
// needs. Declared here (not imported from captures) so the engine does not take
// a dependency on the whole captures package just to run one step.
type CapturePromoter interface {
	PromoteCapture(captureID int) error
}

type WorkerContext struct {
	Tasks                   chan utils.Task
	FilesService            files.ServiceInterface
	LibrariesService        libraries.ServiceInterface
	VideoService            video.ServiceInterface
	MusicService            music.ServiceInterface
	JobsRepository          jobs.RepositoryInterface
	VideoMetadataRepository video.VideoMetadataRepositoryInterface
	ImageRepository         imagedom.RepositoryInterface
	DocumentTextRepository  documenttext.RepositoryInterface
	AudioMetadataRepository music.AudioMetadataRepositoryInterface
	Logger                  logger.LoggerServiceInterface
	NotificationService     notifications.ServiceInterface
	AIService               ai.ServiceInterface
	AISettings              AISettingsReader
	IndexingPreferences     configuration.IndexingPreferencesReader
	SystemEvents            systemevent.ServiceInterface
	BackupService           backupapi.WorkerInterface
	TieringService          tieringapi.WorkerInterface
	RunReportRecorder       storagerunreport.RecorderInterface
	EmailService            emailapi.WorkerInterface
	CapturesService         CapturePromoter
	DownloadRecorder        ingestapi.DownloadRecorderInterface
	TakeoutImports          takeout.ImportRecorderInterface
	TakeoutSidecarRecorder  takeout.SidecarRecorderInterface
	TakeoutSidecars         takeout.SidecarFinderInterface
	JobScheduler            *JobScheduler
	JobOrchestrator         *JobOrchestrator
	VideoPlaylistRebuild    *VideoPlaylistRebuildCoordinator
}

// aiServiceForImageClassification returns the AI service only when image
// classification is enabled in Settings; otherwise nil, which makes the
// classifier fall back to its heuristic. When the toggle cannot be read it fails
// open (keeps AI on) so a transient config read error never silently disables AI.
func aiServiceForImageClassification(context *WorkerContext) ai.ServiceInterface {
	if context == nil || context.AIService == nil || context.AISettings == nil {
		if context == nil {
			return nil
		}
		return context.AIService
	}

	enabled, err := context.AISettings.IsAIImageClassificationEnabled()
	if err != nil {
		applog.Warn("could not read AI image classification setting, keeping it enabled", "error", err.Error())
		return context.AIService
	}
	if !enabled {
		return nil
	}
	return context.AIService
}

func StartWorkers(context *WorkerContext, numWorkers int) {
	if !config.AppConfig.EnableWorkers {
		return
	}

	// The job orchestrator is the only indexing pipeline; without a jobs
	// repository there is nothing to degrade to, so refuse to start instead
	// of silently running a crippled worker subsystem.
	if context == nil || context.JobsRepository == nil {
		applog.Error("JobsRepository is required; worker subsystem not started")
		return
	}

	context.JobScheduler = NewJobScheduler(context.JobsRepository, buildStepExecutors(context))
	context.JobOrchestrator = NewJobOrchestrator(context.JobsRepository, context.JobScheduler)
	wireSchedulerObservers(context)
	recoverInterruptedWork(context)
	context.JobScheduler.Start()

	for i := range numWorkers {
		workerID := i
		applog.Go(fmt.Sprintf("worker-pool-%d", workerID), func() { worker(workerID, context) })
	}

	applog.Go("workers-scheduler", func() { startWorkersScheduler(context) })
	applog.Go("notification-cleanup", func() { startNotificationCleanup(context) })
	applog.Go("finished-jobs-cleanup", func() { startFinishedJobsCleanup(context) })
	applog.Go("backup-scheduler", func() { startBackupScheduler(context) })
	applog.Go("tiering-scheduler", func() { startTieringScheduler(context) })
	applog.Go("email-sync-scheduler", func() { startEmailSyncScheduler(context) })
	startRootWatchers(context)

	if context != nil && context.SystemEvents != nil {
		if err := context.SystemEvents.RecordEvent(
			systemevent.EventTypeWorkerPoolStarted,
			i18n.Translate("SYSTEM_EVENT_WORKER_POOL_STARTED", numWorkers),
		); err != nil {
			applog.Warn("failed to record worker pool started event", "error", err.Error())
		}
	}
}

// wireSchedulerObservers connects the scheduler's job-finished hook to the
// audit/health log so failed jobs and completed scans show up in
// system_event_log (the source the dashboard reads), without the scheduler
// depending on the systemevent package. Descriptions are localized labels, not
// error text — the forensic file log holds the details.
func wireSchedulerObservers(context *WorkerContext) {
	if context == nil || context.JobScheduler == nil {
		return
	}

	context.JobScheduler.SetOnJobFinished(func(jobID int, jobType string, status job.JobStatus) {
		switch status {
		case job.JobStatusFailed, job.JobStatusPartialFail:
			recordSystemEvent(context, systemevent.EventTypeJobFailed,
				i18n.Translate("SYSTEM_EVENT_JOB_FAILED", jobID, jobType, string(status)))
			// Notify the operator so a failed job is visible without reading the
			// dashboard; grouped so a burst of failures collapses into one badge.
			emitNotificationWithTarget(context, "error",
				i18n.GetMessage("NOTIFICATION_JOB_FAILED_TITLE"),
				i18n.Translate("NOTIFICATION_JOB_FAILED_MESSAGE", jobs.JobTypeLabel(jobType), jobFailureNotificationReason(status)),
				"job_failed",
				notifications.EntityTargetForID(notifications.NotificationTargetJob, jobID))
		case job.JobStatusCompleted:
			if jobType == string(job.JobTypeStartupScan) || jobType == string(job.JobTypeReindexFolder) {
				recordSystemEvent(context, systemevent.EventTypeScanCompleted,
					i18n.Translate("SYSTEM_EVENT_SCAN_COMPLETED", jobID))
			}
		}
	})

	context.JobScheduler.SetOnStall(func(runningJobs int) {
		// The scheduler already logged the stall forensically; surface it to the
		// operator too, since a frozen pipeline produces no other signal.
		emitNotification(context, "error",
			i18n.GetMessage("NOTIFICATION_SCHEDULER_STALL_TITLE"),
			i18n.Translate("NOTIFICATION_SCHEDULER_STALL_MESSAGE", runningJobs),
			"scheduler_stall")
	})
}

func jobFailureNotificationReason(status job.JobStatus) string {
	if status == job.JobStatusPartialFail {
		return i18n.GetMessage("NOTIFICATION_JOB_FAILED_REASON_PARTIAL")
	}
	return i18n.GetMessage("NOTIFICATION_JOB_FAILED_REASON_FAILED")
}

// recordSystemEvent writes an audit/health event when a recorder is wired,
// logging (not failing) on error — observability must never break the worker.
func recordSystemEvent(context *WorkerContext, eventType systemevent.EventType, description string) {
	if context == nil || context.SystemEvents == nil {
		return
	}
	if err := context.SystemEvents.RecordEvent(eventType, description); err != nil {
		applog.Warn("failed to record system event", "event", string(eventType), "error", err.Error())
	}
}

// recoverInterruptedWork revives jobs/steps left in 'running' by a previous
// process that stopped mid-execution. Without this they would stay orphaned
// forever, since the scheduler only picks up 'queued' work.
func recoverInterruptedWork(context *WorkerContext) {
	if context == nil || context.JobScheduler == nil {
		return
	}

	jobsReset, stepsReset, err := context.JobScheduler.RecoverInterruptedWork()
	if err != nil {
		applog.Error("failed to reset interrupted work", "error", err.Error())
		return
	}
	if jobsReset == 0 && stepsReset == 0 {
		return
	}

	applog.Info("reset interrupted work to queued", "jobs", jobsReset, "steps", stepsReset)
	emitNotification(
		context,
		"info",
		i18n.GetMessage("NOTIFICATION_WORKER_RECOVERY_TITLE"),
		i18n.Translate("NOTIFICATION_WORKER_RECOVERY_MESSAGE", jobsReset),
		"",
	)
}

func startNotificationCleanup(context *WorkerContext) {
	if context == nil || context.NotificationService == nil {
		return
	}
	for {
		time.Sleep(1 * time.Hour)
		if err := context.NotificationService.CleanupOldNotifications(); err != nil {
			applog.Error("notification cleanup failed", "error", err.Error())
		}
	}
}

const (
	finishedJobsCleanupStartupDelay = 1 * time.Minute
	finishedJobsCleanupInterval     = 6 * time.Hour
)

func startFinishedJobsCleanup(context *WorkerContext) {
	if context == nil || context.JobsRepository == nil {
		return
	}
	time.Sleep(finishedJobsCleanupStartupDelay)
	for {
		deleteExpiredFinishedJobs(context.JobsRepository)
		time.Sleep(finishedJobsCleanupInterval)
	}
}

func deleteExpiredFinishedJobs(repository jobs.RepositoryInterface) {
	deletedJobs, err := repository.DeleteExpiredFinishedJobs()
	if err != nil {
		applog.ErrorWithStack("finished jobs cleanup failed", err)
		return
	}
	if deletedJobs > 0 {
		applog.Info("finished jobs cleanup", "deleted_jobs", deletedJobs)
	}
}

func emitNotification(context *WorkerContext, notifType string, title string, message string, groupKey string) {
	emitNotificationWithTarget(context, notifType, title, message, groupKey, nil)
}

func emitScreenNotification(context *WorkerContext, screenID notifications.NotificationScreenID, notifType string, title string, message string, groupKey string) {
	emitNotificationWithTarget(context, notifType, title, message, groupKey, notifications.ScreenTargetOrNil(screenID))
}

func emitNotificationWithTarget(context *WorkerContext, notifType string, title string, message string, groupKey string, target *notifications.NotificationTarget) {
	if context == nil || context.NotificationService == nil {
		return
	}
	_, err := context.NotificationService.GroupOrCreate(notifications.CreateNotificationDto{
		Type:     notifType,
		Title:    title,
		Message:  message,
		GroupKey: groupKey,
		Target:   target,
	})
	if err != nil {
		applog.Error("failed to emit notification", "title", title, "error", err.Error())
	}
}

func startWorkersScheduler(context *WorkerContext) {
	if context == nil || context.JobOrchestrator == nil {
		applog.Error("job orchestrator unavailable; startup scan not enqueued")
		return
	}

	if err := enqueueStartupScanJob(context); err != nil {
		applog.Error("failed to enqueue startup_scan job", "error", err.Error())
		emitScreenNotification(
			context,
			notifications.NotificationScreenIndexing,
			"error",
			i18n.GetMessage("NOTIFICATION_STARTUP_SCAN_FAILED_TITLE"),
			i18n.GetMessage("NOTIFICATION_STARTUP_SCAN_FAILED_MESSAGE"),
			"",
		)
	} else {
		emitScreenNotification(
			context,
			notifications.NotificationScreenIndexing,
			"info",
			i18n.GetMessage("NOTIFICATION_FILE_SCAN_STARTED_TITLE"),
			i18n.GetMessage("NOTIFICATION_STARTUP_FILE_SCAN_ENQUEUED_MESSAGE"),
			"file_scan",
		)
	}

	if currentIndexingPreferences(context).ExtractMetadata {
		enqueueMetadataReconcileJobs(context)
	}

	if err := enqueueDocumentTextIndexJob(context); err != nil {
		applog.Error("failed to enqueue job", "job_type", "document_text_index", "error", err.Error())
	}

	if err := enqueueAIPlaylistClusterJob(context); err != nil {
		applog.Error("failed to enqueue job", "job_type", "ai_playlist_cluster", "error", err.Error())
	}
}

func enqueueMetadataReconcileJobs(context *WorkerContext) {
	if err := enqueueImageMetadataReconcileJob(context); err != nil {
		applog.Error("failed to enqueue job", "job_type", "image_metadata_reconcile", "error", err.Error())
	}

	if err := enqueueAudioMetadataReconcileJob(context); err != nil {
		applog.Error("failed to enqueue job", "job_type", "audio_metadata_reconcile", "error", err.Error())
	}

	if err := enqueueVideoMetadataReconcileJob(context); err != nil {
		applog.Error("failed to enqueue job", "job_type", "video_metadata_reconcile", "error", err.Error())
	}
}

// enqueueStartupScanJob enqueues one startup_scan job per enabled storage
// root (the registry falls back to ENTRY_POINT while nothing is registered).
func enqueueStartupScanJob(context *WorkerContext) error {
	for _, root := range roots.Enabled() {
		plan, planErr := buildScanPlan(root.Path, job.JobTypeStartupScan, job.JobPriorityLow)
		if planErr != nil {
			return planErr
		}

		jobID, err := context.JobOrchestrator.CreateJob(plan)
		if err != nil {
			return err
		}

		applog.Info("job enqueued", "job_type", "startup_scan", "job_id", jobID, "root", root.Path)
	}
	return nil
}

// enqueueAIPlaylistClusterJob schedules a low-priority background job that
// (re)builds the AI-curated music playlists. It is a no-op when the worker has
// no music service or job orchestrator wired in. RebuildAIClusters is itself
// idempotent, so an occasional duplicate enqueue (e.g. a fast restart) is safe.
func enqueueAIPlaylistClusterJob(context *WorkerContext) error {
	if context == nil || context.JobOrchestrator == nil || context.MusicService == nil {
		return nil
	}

	plan := PlannedJob{
		Type:     job.JobTypeAIPlaylistCluster,
		Priority: job.JobPriorityLow,
		Steps: []PlannedStep{
			{
				Key:         "ai_playlist_cluster",
				Type:        job.StepTypeAIPlaylistCluster,
				MaxAttempts: 1,
			},
		},
	}

	jobID, err := context.JobOrchestrator.CreateJob(plan)
	if err != nil {
		return err
	}

	applog.Info("job enqueued", "job_type", "ai_playlist_cluster", "job_id", jobID)
	return nil
}

func enqueueFilesystemEventJob(context *WorkerContext, rootPath string, priority job.JobPriority) error {
	if context == nil || context.JobOrchestrator == nil {
		return nil
	}
	if rootPath == "" {
		return nil
	}

	plan, planErr := buildScanPlan(rootPath, job.JobTypeFSEvent, priority)
	if planErr != nil {
		return planErr
	}

	_, err := context.JobOrchestrator.CreateJob(plan)
	return err
}

func buildScanPlan(rootPath string, jobType job.JobType, priority job.JobPriority) (PlannedJob, error) {
	payload, err := marshalPayload(StepFilePayload{Path: rootPath})
	if err != nil {
		return PlannedJob{}, fmt.Errorf("marshal scan payload: %w", err)
	}
	return PlannedJob{
		Type:     jobType,
		Priority: priority,
		Scope:    job.JobScope{Root: rootPath},
		Steps: []PlannedStep{
			{
				Key:         "scan_filesystem",
				Type:        job.StepTypeScanFilesystem,
				MaxAttempts: 1,
				Payload:     payload,
			},
			{
				Key:         "diff_against_db",
				Type:        job.StepTypeDiffAgainstDB,
				DependsOn:   []string{"scan_filesystem"},
				MaxAttempts: 1,
				Payload:     payload,
			},
			{
				Key:         "mark_deleted",
				Type:        job.StepTypeMarkDeleted,
				DependsOn:   []string{"diff_against_db"},
				MaxAttempts: 1,
				Payload:     payload,
			},
		},
	}, nil
}

func worker(id int, context *WorkerContext) {
	for task := range context.Tasks {
		currentTask := task
		// Recover per task so a panic in one task is logged with its stack and
		// the worker keeps draining the queue instead of taking the process down.
		applog.Recover(fmt.Sprintf("worker-%d", id), func() {
			handleTask(id, context, currentTask)
		})
	}
}

func handleTask(id int, context *WorkerContext, task utils.Task) {
	applog.Info("processing task", "worker", id, "task_data", task.Data)

	switch task.Type {
	case utils.ScanFiles:
		if context == nil || context.JobOrchestrator == nil {
			applog.Error("job orchestrator unavailable; task dropped", "worker", id, "task_type", "ScanFiles")
			return
		}
		for _, root := range roots.Enabled() {
			if err := enqueueFilesystemEventJob(context, root.Path, job.JobPriorityLow); err != nil {
				applog.Error("failed to enqueue fs_event job for root", "worker", id, "root", root.Path, "error", err.Error())
				emitScreenNotification(
					context,
					notifications.NotificationScreenIndexing,
					"error",
					i18n.GetMessage("NOTIFICATION_FILE_SCAN_FAILED_TITLE"),
					i18n.GetMessage("NOTIFICATION_FILE_SCAN_FAILED_MESSAGE"),
					"",
				)
			}
		}
	case utils.ScanDir:
		if context == nil || context.JobOrchestrator == nil {
			applog.Error("job orchestrator unavailable; task dropped", "worker", id, "task_type", "ScanDir")
			return
		}
		targetPath, ok := task.Data.(string)
		if ok {
			if err := enqueueFilesystemEventJob(context, targetPath, job.JobPriorityNormal); err != nil {
				applog.Error("failed to enqueue fs_event job", "worker", id, "path", targetPath, "error", err.Error())
				emitScreenNotification(
					context,
					notifications.NotificationScreenIndexing,
					"error",
					i18n.GetMessage("NOTIFICATION_DIRECTORY_SCAN_FAILED_TITLE"),
					i18n.Translate("NOTIFICATION_DIRECTORY_SCAN_FAILED_MESSAGE", roots.ToRelativePath(targetPath)),
					"",
				)
			}
		}
	case utils.UpdateCheckSum:
		UpdateCheckSumWorker(context, task.Data)
	case utils.CreateThumbnail:
		scan.CreateThumbnailWorker(context.FilesService, context.VideoService, task.Data, context.Logger)
	case utils.GenerateVideoPlaylists:
		scan.GenerateVideoPlaylistsWorker(context.VideoService, context.Logger)
	default:
		applog.Warn("unknown task type", "worker", id, "task_type", task.Type)
	}
}
