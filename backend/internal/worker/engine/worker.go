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
	Tasks                    chan utils.Task
	FilesService             files.ServiceInterface
	LibrariesService         libraries.ServiceInterface
	VideoService             video.ServiceInterface
	MusicService             music.ServiceInterface
	JobsRepository           jobs.RepositoryInterface
	VideoMetadataRepository  video.VideoMetadataRepositoryInterface
	ImageRepository          imagedom.RepositoryInterface
	DocumentTextRepository   documenttext.RepositoryInterface
	AudioMetadataRepository  music.AudioMetadataRepositoryInterface
	Logger                   logger.LoggerServiceInterface
	NotificationService      notifications.ServiceInterface
	AIService                ai.ServiceInterface
	AISettings               AISettingsReader
	IndexingPreferences      configuration.IndexingPreferencesReader
	SystemEvents             systemevent.ServiceInterface
	BackupService            backupapi.WorkerInterface
	TieringService           tieringapi.WorkerInterface
	RunReportRecorder        storagerunreport.RecorderInterface
	EmailService             emailapi.WorkerInterface
	CapturesService          CapturePromoter
	DownloadRecorder         ingestapi.DownloadRecorderInterface
	TakeoutImports           takeout.ImportRecorderInterface
	TakeoutSidecarRecorder   takeout.SidecarRecorderInterface
	TakeoutSidecars          takeout.SidecarFinderInterface
	JobScheduler             *JobScheduler
	JobOrchestrator          *JobOrchestrator
	VideoPlaylistRebuild     *VideoPlaylistRebuildCoordinator
	RootAvailabilityObserver RootAvailabilityObserver
}

// RootAvailabilityObserver is told, on every check, which enabled storage roots
// are available and which are missing.
type RootAvailabilityObserver interface {
	ObserveRoots(available []roots.Root, missing []roots.Root)
}

func aiServiceWhenImageClassificationEnabled(context *WorkerContext) ai.ServiceInterface {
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

func wireSchedulerObservers(context *WorkerContext) {
	if context == nil || context.JobScheduler == nil {
		return
	}

	context.JobScheduler.SetOnJobFinished(func(jobID int, jobType string, status job.JobStatus) {
		switch status {
		case job.JobStatusFailed, job.JobStatusPartialFail:
			recordSystemEvent(context, systemevent.EventTypeJobFailed,
				i18n.Translate("SYSTEM_EVENT_JOB_FAILED", jobID, jobType, string(status)))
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

func recordSystemEvent(context *WorkerContext, eventType systemevent.EventType, description string) {
	if context == nil || context.SystemEvents == nil {
		return
	}
	if err := context.SystemEvents.RecordEvent(eventType, description); err != nil {
		applog.Warn("failed to record system event", "event", string(eventType), "error", err.Error())
	}
}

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
