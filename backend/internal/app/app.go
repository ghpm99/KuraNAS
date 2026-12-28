package app

import (
	"context"
	"fmt"
	"nas-go/api/internal/api/v1/autoshutdown"
	"nas-go/api/internal/api/v1/files"
	ingest "nas-go/api/internal/api/v1/ingest"
	"nas-go/api/internal/api/v1/notifications"
	ollamamgmt "nas-go/api/internal/api/v1/ollama"
	"nas-go/api/internal/api/v1/systemmonitor"
	"nas-go/api/internal/api/v1/trash"
	"nas-go/api/internal/api/v1/updater"
	"nas-go/api/internal/api/v1/vacuum"
	"nas-go/api/internal/config"
	"nas-go/api/internal/discovery"
	"nas-go/api/internal/watcher"
	"nas-go/api/internal/worker/engine"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/systemevent"

	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const multipartMemoryLimitBytes = 8 << 20

var (
	loadConfigFn       = config.LoadConfig
	initializeConfigFn = config.InitializeConfig
	loadTranslationsFn = i18n.LoadTranslations
	configDatabaseFn   = database.ConfigDatabase
	newContextFn       = NewContext
	newRouterFn        = newProductionRouter
	registerRoutesFn   = RegisterRoutes
	startWorkersFn     = engine.StartWorkers
	newFolderWatcherFn = func(context *AppContext) FolderWatcherInterface {
		if context == nil ||
			context.WatchFolders == nil || context.WatchFolders.Service == nil ||
			context.Libraries == nil || context.Libraries.Service == nil ||
			context.Files == nil || context.Files.Service == nil {
			return nil
		}

		var notificationService notifications.ServiceInterface
		if context.Notifications != nil {
			notificationService = context.Notifications.Service
		}
		return watcher.NewFolderWatcher(
			context.WatchFolders.Service,
			context.Libraries.Service,
			context.Files.Service,
			notificationService,
			60*time.Second,
		)
	}
	newSystemEventFn = func(dbContext *database.DbContext) systemevent.ServiceInterface {
		return systemevent.NewService(dbContext)
	}
)

type FolderWatcherInterface interface {
	Start()
	Stop()
}

type Application struct {
	Router                *gin.Engine
	Context               *AppContext
	Server                *http.Server
	UDPListener           *discovery.UDPListener
	MdnsRegistrar         *discovery.MdnsRegistrar
	FolderWatcher         FolderWatcherInterface
	TrashPurger           *trash.Purger
	UpdateChecker         *updater.UpdateChecker
	AutoShutdownSched     *autoshutdown.Scheduler
	AutoShutdownDiagnoser *autoshutdown.Diagnoser
	SystemMonitor         *systemmonitor.Monitor
	UploadReaper          *files.UploadSessionReaper
	VacuumPathListener    *vacuum.PathListener
	SystemEvents          systemevent.ServiceInterface
}

func InitializeApp() (*Application, error) {
	if err := loadConfigFn(); err != nil {
		return nil, err
	}
	initializeConfigFn()

	// Re-apply the log level now that the .env LOG_LEVEL is loaded (the early
	// file logger was installed before config, using only OS env vars).
	applog.SetLevel(applog.ParseLevel(config.AppConfig.LogLevel))

	if err := loadTranslationsFn(); err != nil {
		return nil, err
	}

	if config.AppConfig.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	database, err := configDatabaseFn()
	if err != nil {
		return nil, err
	}

	appContext := newContextFn(database)
	systemEvents := newSystemEventFn(appContext.DB)
	if appContext.Libraries != nil && appContext.Libraries.Service != nil {
		if err := appContext.Libraries.Service.ResolveLibraries(); err != nil {
			log.Printf("[APP] Failed to resolve libraries: %v", err)
		}
	}

	router := newRouterFn()
	router.MaxMultipartMemory = multipartMemoryLimitBytes

	if err := trustNoProxyHeaders(router); err != nil {
		return nil, err
	}

	registerRoutesFn(router, appContext)

	var librariesService = appContext.Libraries
	workerFileContext := &engine.WorkerContext{
		FilesService:         appContext.Files.Service,
		VideoService:         appContext.Video.Service,
		Tasks:                *appContext.Tasks,
		Logger:               appContext.Logger,
		NotificationService:  appContext.Notifications.Service,
		AIService:            appContext.AI,
		SystemEvents:         systemEvents,
		VideoPlaylistRebuild: engine.NewVideoPlaylistRebuildCoordinator(),
	}
	if appContext.Image != nil {
		workerFileContext.ImageRepository = appContext.Image.Repository
	}
	if appContext.DocumentText != nil {
		workerFileContext.DocumentTextRepository = appContext.DocumentText.Repository
	}
	if librariesService != nil {
		workerFileContext.LibrariesService = librariesService.Service
	}
	if appContext.Music != nil {
		workerFileContext.MusicService = appContext.Music.Service
		workerFileContext.AudioMetadataRepository = appContext.Music.AudioMetadataRepository
	}
	if appContext.Video != nil {
		workerFileContext.VideoMetadataRepository = appContext.Video.MetadataRepository
	}
	if appContext.Jobs != nil {
		workerFileContext.JobsRepository = appContext.Jobs.Repository
	}
	if appContext.Configuration != nil {
		workerFileContext.AISettings = appContext.Configuration.Service
		workerFileContext.IndexingPreferences = appContext.Configuration.Service
	}
	if appContext.Backup != nil {
		workerFileContext.BackupService = appContext.Backup.Service
	}
	if appContext.Tiering != nil {
		workerFileContext.TieringService = appContext.Tiering.Service
	}
	workerFileContext.RunReportRecorder = appContext.RunReports
	if appContext.Email != nil {
		workerFileContext.EmailService = appContext.Email.Service
	}
	if appContext.Takeout != nil && appContext.Takeout.ImportRepository != nil {
		workerFileContext.TakeoutImports = appContext.Takeout.ImportRepository
	}
	if appContext.Takeout != nil && appContext.Takeout.SidecarRepository != nil {
		workerFileContext.TakeoutSidecarRecorder = appContext.Takeout.SidecarRepository
		workerFileContext.TakeoutSidecars = appContext.Takeout.SidecarRepository
	}
	if appContext.Captures != nil {
		workerFileContext.CapturesService = appContext.Captures.Service
	}
	if appContext.Ingest != nil && appContext.Ingest.Downloads != nil {
		workerFileContext.DownloadRecorder = appContext.Ingest.Downloads
	}

	if appContext.SystemMonitor != nil {
		workerFileContext.RootAvailabilityObserver = appContext.SystemMonitor
		appContext.SystemMonitor.Start()
	}

	failInterruptedDownloads(appContext)
	startWorkersFn(workerFileContext, 200)

	folderWatcher := newFolderWatcherFn(appContext)
	if folderWatcher != nil {
		folderWatcher.Start()
	}

	var trashPurger *trash.Purger
	if appContext.Trash != nil && appContext.Trash.Service != nil {
		trashPurger = trash.NewPurger(appContext.Trash.Service, trash.DefaultPurgeInterval)
		if appContext.Notifications != nil && appContext.Notifications.Service != nil {
			trashPurger.SetNotifier(appContext.Notifications.Service)
		}
		trashPurger.Start()
	}

	uploadReaper := files.NewUploadSessionReaper(files.DefaultUploadReapInterval, nil)
	uploadReaper.Start()

	autoShutdownSched := startAutoShutdownScheduler(appContext)
	autoShutdownDiagnoser := startAutoShutdownDiagnoser(appContext)
	vacuumPathListener := startVacuumPathListener(appContext)

	udpListener := discovery.NewUDPListener(discovery.DefaultUDPPort, 8000)
	if err := udpListener.Start(); err != nil {
		log.Printf("[APP] Failed to start UDP discovery listener: %v", err)
	}

	mdnsRegistrar := discovery.NewMdnsRegistrar(discovery.DefaultServiceName, 8000)
	if err := mdnsRegistrar.Start(); err != nil {
		log.Printf("[APP] Failed to start mDNS registrar: %v", err)
	}

	if err := systemEvents.RecordStartup(); err != nil {
		log.Printf("[APP] Failed to record startup system event: %v", err)
	}

	startOllamaDaemon(appContext, systemEvents)
	startYtDlpUpdateChecker(appContext)
	updateChecker := startUpdateChecker(appContext)

	return &Application{
		Router:                router,
		Context:               appContext,
		UDPListener:           udpListener,
		MdnsRegistrar:         mdnsRegistrar,
		FolderWatcher:         folderWatcher,
		TrashPurger:           trashPurger,
		UpdateChecker:         updateChecker,
		AutoShutdownSched:     autoShutdownSched,
		AutoShutdownDiagnoser: autoShutdownDiagnoser,
		SystemMonitor:         appContext.SystemMonitor,
		UploadReaper:          uploadReaper,
		VacuumPathListener:    vacuumPathListener,
		SystemEvents:          systemEvents,
	}, nil
}

func startVacuumPathListener(appContext *AppContext) *vacuum.PathListener {
	if appContext == nil || appContext.Vacuum == nil || appContext.Vacuum.PathListener == nil {
		return nil
	}
	appContext.Vacuum.PathListener.Start()
	return appContext.Vacuum.PathListener
}

// startAutoShutdownScheduler launches the background scheduler that powers the
// machine off at the configured local time. It degrades gracefully like the
// other boot helpers: a missing auto-shutdown context is a no-op. The pre-shutdown
// warning is emitted as a notification (best-effort).
func startAutoShutdownScheduler(appContext *AppContext) *autoshutdown.Scheduler {
	if appContext == nil || appContext.AutoShutdown == nil || appContext.AutoShutdown.Service == nil || appContext.AutoShutdown.Countdown == nil {
		return nil
	}

	notifyFn := func(graceSeconds int) {
		if appContext.Notifications == nil || appContext.Notifications.Service == nil {
			return
		}
		_, err := appContext.Notifications.Service.GroupOrCreate(autoShutdownWarningNotification(graceSeconds))
		if err != nil {
			applog.Warn("auto-shutdown warning notification failed", "error", err.Error())
		}
	}

	notifyPostponedFn := func(reasonText string) {
		if appContext.Notifications == nil || appContext.Notifications.Service == nil {
			return
		}
		_, err := appContext.Notifications.Service.GroupOrCreate(autoShutdownPostponedNotification(reasonText))
		if err != nil {
			applog.Warn("auto-shutdown postponed notification failed", "error", err.Error())
		}
	}

	scheduler := autoshutdown.NewScheduler(appContext.AutoShutdown.Service, appContext.AutoShutdown.Countdown, nil, notifyFn, autoshutdown.DefaultCheckInterval).
		WithPostponedNotifier(notifyPostponedFn).
		WithRunRecorder(appContext.AutoShutdown.Service)
	scheduler.WithActivitySources(autoShutdownActivitySources(appContext)...)
	scheduler.Start()
	return scheduler
}

func startAutoShutdownDiagnoser(appContext *AppContext) *autoshutdown.Diagnoser {
	if appContext == nil || appContext.AutoShutdown == nil || appContext.AutoShutdown.Service == nil {
		return nil
	}

	notifyRunFailureFn := func(message string) {
		if appContext.Notifications == nil || appContext.Notifications.Service == nil {
			return
		}
		_, err := appContext.Notifications.Service.GroupOrCreate(autoShutdownRunFailureNotification(message))
		if err != nil {
			applog.Warn("auto-shutdown run failure notification failed", "error", err.Error())
		}
	}

	diagnoser := autoshutdown.NewDiagnoser(appContext.AutoShutdown.Service, notifyRunFailureFn, autoshutdown.DefaultDiagnoseInterval)
	diagnoser.Start()
	return diagnoser
}

func autoShutdownRunFailureNotification(message string) notifications.CreateNotificationDto {
	return notifications.CreateNotificationDto{
		Type:     string(notifications.NotificationTypeError),
		Title:    i18n.GetMessage("NOTIFICATION_AUTO_SHUTDOWN_RUN_FAILED_TITLE"),
		Message:  message,
		GroupKey: "auto_shutdown_run_failure",
		Target:   notifications.ScreenTargetOrNil(notifications.NotificationScreenAutoShutdown),
	}
}

func autoShutdownWarningNotification(graceSeconds int) notifications.CreateNotificationDto {
	return notifications.CreateNotificationDto{
		Type:     string(notifications.NotificationTypeWarning),
		Title:    i18n.GetMessage("NOTIFICATION_AUTO_SHUTDOWN_TITLE"),
		Message:  i18n.Translate("NOTIFICATION_AUTO_SHUTDOWN_BODY", graceSeconds),
		GroupKey: "auto_shutdown",
		Target:   notifications.ScreenTargetOrNil(notifications.NotificationScreenAutoShutdown),
	}
}

func autoShutdownPostponedNotification(reasonText string) notifications.CreateNotificationDto {
	return notifications.CreateNotificationDto{
		Type:     string(notifications.NotificationTypeWarning),
		Title:    i18n.GetMessage("NOTIFICATION_AUTO_SHUTDOWN_TITLE"),
		Message:  i18n.Translate("NOTIFICATION_AUTO_SHUTDOWN_POSTPONED_BODY", reasonText),
		GroupKey: "auto_shutdown",
		Target:   notifications.ScreenTargetOrNil(notifications.NotificationScreenAutoShutdown),
	}
}

// startOllamaDaemon verifies (and, when needed and possible, spawns) the local
// Ollama daemon at boot. It runs in a background goroutine so it never delays
// ListenAndServe, and degrades gracefully — exactly like the UDP/mDNS startup:
// any failure is logged/recorded and the server keeps booting.
func startOllamaDaemon(appContext *AppContext, systemEvents systemevent.ServiceInterface) {
	if appContext == nil || appContext.Ollama == nil || appContext.Ollama.Daemon == nil {
		return
	}
	daemon := appContext.Ollama.Daemon

	applog.Go("ollama-autostart", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()

		outcome, err := daemon.EnsureRunning(ctx)
		if err != nil {
			applog.Warn("ollama autostart failed", "outcome", string(outcome), "error", err.Error())
		}
		applyOllamaOutcome(systemEvents, outcome)
	})
}

// startYtDlpUpdateChecker launches a low-frequency background loop that only
// *checks* for a newer yt-dlp and raises a grouped notification — it never
// downloads or applies anything (applying is a human action in Settings). It
// degrades gracefully like the other boot goroutines: any failure is logged and
// the server keeps running. A missing notifier or non-positive interval is a
// no-op.
func startYtDlpUpdateChecker(appContext *AppContext) {
	if appContext == nil || appContext.Ingest == nil || appContext.Ingest.YtDlp == nil || appContext.Ingest.Notifier == nil {
		return
	}
	hours := config.AppConfig.YtDlpCheckHours
	if hours <= 0 {
		return
	}
	service := appContext.Ingest.YtDlp
	notifier := appContext.Ingest.Notifier

	applog.Go("ytdlp-update-checker", func() {
		// Small initial delay so boot is never slowed by a network call.
		time.Sleep(1 * time.Minute)
		runYtDlpCheck(service, notifier)

		ticker := time.NewTicker(time.Duration(hours) * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			runYtDlpCheck(service, notifier)
		}
	})
}

func startUpdateChecker(appContext *AppContext) *updater.UpdateChecker {
	if appContext == nil || appContext.UpdateService == nil {
		return nil
	}
	updateChecker := updater.NewUpdateChecker(appContext.UpdateService, updater.DefaultCheckInterval, updater.DefaultCheckInitialDelay)
	updateChecker.Start()
	return updateChecker
}

func runYtDlpCheck(service *ingest.YtDlpService, notifier ingest.Notifier) {
	if _, err := service.CheckAndNotify(notifier); err != nil {
		applog.Warn("ytdlp update check failed", "error", err.Error())
	}
}

// applyOllamaOutcome maps a daemon lifecycle outcome to logs and observability
// events. Split out from the goroutine so the mapping is deterministically
// testable without spawning processes.
func applyOllamaOutcome(systemEvents systemevent.ServiceInterface, outcome ollamamgmt.EnsureOutcome) {
	switch outcome {
	case ollamamgmt.OutcomeStarted:
		applog.Info("ollama daemon started automatically")
		recordEvent(systemEvents, systemevent.EventTypeOllamaDaemonStarted,
			i18n.GetMessage("SYSTEM_EVENT_OLLAMA_DAEMON_STARTED"))
	case ollamamgmt.OutcomeAlreadyRunning:
		applog.Info("ollama daemon already running")
	case ollamamgmt.OutcomeBinaryMissing:
		applog.Info("ollama autostart skipped: binary not found (assuming remote daemon)")
	case ollamamgmt.OutcomeUnreachable:
		applog.Warn("ollama daemon unreachable and could not be started")
		recordEvent(systemEvents, systemevent.EventTypeOllamaDaemonDown,
			i18n.GetMessage("SYSTEM_EVENT_OLLAMA_DAEMON_UNREACHABLE"))
	case ollamamgmt.OutcomeDisabled:
		// Provider off — nothing to do.
	}
}

func recordEvent(systemEvents systemevent.ServiceInterface, eventType systemevent.EventType, description string) {
	if systemEvents == nil {
		return
	}
	if err := systemEvents.RecordEvent(eventType, description); err != nil {
		applog.Warn("failed to record system event", "event", string(eventType), "error", err.Error())
	}
}

func (app *Application) Run(addr string, enableGraceFul bool) error {
	if app.Router == nil {
		return fmt.Errorf("router is nil")
	}

	server := &http.Server{
		Addr:    addr,
		Handler: app.Router.Handler(),
	}

	app.Server = server

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}

	return nil
}

// StopForMachineShutdown records that the host machine is powering off, then
// stops the application like Stop.
func (app *Application) StopForMachineShutdown() error {
	if app == nil {
		return nil
	}

	if app.SystemEvents != nil {
		if err := app.SystemEvents.RecordMachineShutdown(); err != nil {
			log.Printf("[APP] Failed to record machine shutdown system event: %v", err)
			applog.Warn("failed to record machine shutdown system event", "error", err.Error())
		}
	}

	return app.Stop()
}

func (app *Application) Stop() error {
	if app == nil {
		return nil
	}

	if app.UDPListener != nil {
		app.UDPListener.Stop()
	}

	if app.MdnsRegistrar != nil {
		app.MdnsRegistrar.Stop()
	}

	if app.SystemEvents != nil {
		if err := app.SystemEvents.RecordShutdown(); err != nil {
			log.Printf("[APP] Failed to record shutdown system event: %v", err)
		}
	}

	if app.SystemMonitor != nil {
		app.SystemMonitor.Stop()
	}

	if app.FolderWatcher != nil {
		app.FolderWatcher.Stop()
	}

	if app.TrashPurger != nil {
		app.TrashPurger.Stop()
	}

	if app.UpdateChecker != nil {
		app.UpdateChecker.Stop()
	}

	if app.UploadReaper != nil {
		app.UploadReaper.Stop()
	}

	if app.AutoShutdownSched != nil {
		app.AutoShutdownSched.Stop()
	}

	if app.AutoShutdownDiagnoser != nil {
		app.AutoShutdownDiagnoser.Stop()
	}

	if app.VacuumPathListener != nil {
		app.VacuumPathListener.Stop()
	}

	if app.Server == nil {
		return nil
	}

	log.Println("Parando servidor...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := app.Server.Shutdown(ctx); err != nil {
		log.Printf("Erro ao desligar servidor: %v\n", err)
		if closeErr := app.Server.Close(); closeErr != nil {
			log.Printf("Erro ao forcar fechamento do servidor: %v\n", closeErr)
			return closeErr
		}
		return err
	}

	log.Println("Servidor encerrado com sucesso.")
	return nil
}

func failInterruptedDownloads(appContext *AppContext) {
	if appContext == nil || appContext.Ingest == nil || appContext.Ingest.Downloads == nil {
		return
	}
	interruptedCount, err := appContext.Ingest.Downloads.FailInterruptedDownloads(i18n.GetMessage("INGEST_DOWNLOAD_ERROR_SERVER_RESTARTED"))
	if err != nil {
		log.Printf("[APP] Failed to fail interrupted downloads: %v", err)
		return
	}
	if interruptedCount > 0 {
		log.Printf("[APP] Marked %d interrupted download(s) as failed", interruptedCount)
	}
}

// trustNoProxyHeaders makes ClientIP() come from the connection's RemoteAddr,
// so a forged X-Forwarded-For can never bypass the IP whitelist.
func trustNoProxyHeaders(router *gin.Engine) error {
	return router.SetTrustedProxies(nil)
}
