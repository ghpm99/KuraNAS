package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"nas-go/api/internal/api/v1/systemmonitor"
	"net/http"
	"strings"
	"time"

	"nas-go/api/internal/api/v1/accesscontrol"
	"nas-go/api/internal/api/v1/aiproviders"
	"nas-go/api/internal/api/v1/aiusage"
	"nas-go/api/internal/api/v1/analytics"
	"nas-go/api/internal/api/v1/assistant"
	"nas-go/api/internal/api/v1/autoshutdown"
	"nas-go/api/internal/api/v1/backup"
	"nas-go/api/internal/api/v1/captures"
	"nas-go/api/internal/api/v1/configuration"
	"nas-go/api/internal/api/v1/diary"
	"nas-go/api/internal/api/v1/distribution"
	"nas-go/api/internal/api/v1/documenttext"
	"nas-go/api/internal/api/v1/email"
	"nas-go/api/internal/api/v1/files"
	imagedom "nas-go/api/internal/api/v1/image"
	"nas-go/api/internal/api/v1/indexing"
	"nas-go/api/internal/api/v1/ingest"
	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/api/v1/libraries"
	"nas-go/api/internal/api/v1/music"
	"nas-go/api/internal/api/v1/notifications"
	ollamamgmt "nas-go/api/internal/api/v1/ollama"
	"nas-go/api/internal/api/v1/search"
	"nas-go/api/internal/api/v1/storagepaths"
	"nas-go/api/internal/api/v1/storageroots"
	"nas-go/api/internal/api/v1/storagerunreport"
	"nas-go/api/internal/api/v1/takeout"
	"nas-go/api/internal/api/v1/tiering"
	"nas-go/api/internal/api/v1/trash"
	"nas-go/api/internal/api/v1/updater"
	"nas-go/api/internal/api/v1/vacuum"
	"nas-go/api/internal/api/v1/vault"
	"nas-go/api/internal/api/v1/video"
	"nas-go/api/internal/api/v1/watchfolders"
	"nas-go/api/internal/config"
	"nas-go/api/internal/mcpserver"
	"nas-go/api/internal/storagepath"
	"nas-go/api/internal/worker/engine"
	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/ai/agent"
	"nas-go/api/pkg/ai/providers/anthropic"
	"nas-go/api/pkg/ai/providers/claudecli"
	"nas-go/api/pkg/ai/providers/ollama"
	"nas-go/api/pkg/ai/providers/openai"
	"nas-go/api/pkg/crypto"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/logger"
	"nas-go/api/pkg/tuya"
	"nas-go/api/pkg/tuyacloud"
	"nas-go/api/pkg/utils"
)

const (
	vacuumDeviceTimeout = 3 * time.Second
	vacuumCloudTimeout  = 15 * time.Second
)

var tasks = make(chan utils.Task, 100)

type AppContext struct {
	MCPRuns       *mcpserver.Registry
	DB            *database.DbContext
	Logger        logger.LoggerServiceInterface
	AccessControl *AccessControlContext
	AI            ai.ServiceInterface
	Assistant     *AssistantContext
	AIProviders   *AIProvidersContext
	Ollama        *OllamaContext
	Tasks         *chan utils.Task
	Files         *FileContext
	Image         *ImageContext
	Jobs          *JobsContext
	Diary         *DiaryContext
	Music         *MusicContext
	Video         *VideoContext
	Analytics     *AnalyticsContext
	Configuration *ConfigurationContext
	Search        *SearchContext
	DocumentText  *DocumentTextContext
	Notifications *NotificationContext
	Captures      *CapturesContext
	Libraries     *LibrariesContext
	WatchFolders  *WatchFoldersContext
	StorageRoots  *StorageRootsContext
	StoragePaths  *StoragePathsContext
	Indexing      *IndexingContext
	Email         *EmailContext
	Vault         *VaultContext
	Takeout       *TakeoutContext
	Trash         *TrashContext
	Backup        *BackupContext
	Tiering       *TieringContext
	RunReports    storagerunreport.RepositoryInterface
	AutoShutdown  *AutoShutdownContext
	SystemMonitor *systemmonitor.Monitor
	Vacuum        *VacuumContext
	Distribution  *DistributionContext
	Ingest        *IngestContext
	Dependencies  *DependenciesContext
	UpdateHandler *updater.Handler
	UpdateService *updater.Service
}

type AccessControlContext struct {
	Handler    *accesscontrol.Handler
	Service    accesscontrol.ServiceInterface
	Repository accesscontrol.RepositoryInterface
}

type TrashContext struct {
	Handler    *trash.Handler
	Service    trash.ServiceInterface
	Repository trash.RepositoryInterface
}

type BackupContext struct {
	Handler    *backup.Handler
	Service    backup.ServiceInterface
	Repository backup.RepositoryInterface
}

type TieringContext struct {
	Handler    *tiering.Handler
	Service    tiering.ServiceInterface
	Repository tiering.RepositoryInterface
}

type AutoShutdownContext struct {
	Handler    *autoshutdown.Handler
	Service    autoshutdown.ServiceInterface
	Repository autoshutdown.RepositoryInterface
	Countdown  *autoshutdown.Countdown
}

type VacuumContext struct {
	Handler      *vacuum.Handler
	PathListener *vacuum.PathListener
	Service      vacuum.ServiceInterface
	Repository   vacuum.RepositoryInterface
}

type IndexingContext struct {
	Handler *indexing.Handler
	Service indexing.ServiceInterface
}

type StoragePathsContext struct {
	Handler *storagepaths.Handler
	Service storagepaths.ServiceInterface
}

type StorageRootsContext struct {
	Handler    *storageroots.Handler
	Service    storageroots.ServiceInterface
	Repository storageroots.RepositoryInterface
}

type EmailContext struct {
	Handler    *email.Handler
	Service    email.ServiceInterface
	Repository email.RepositoryInterface
}

type VaultContext struct {
	Handler    *vault.Handler
	Service    vault.ServiceInterface
	Repository vault.RepositoryInterface
}

type DistributionContext struct {
	Handler    *distribution.Handler
	Service    distribution.ServiceInterface
	Repository distribution.RepositoryInterface
}

type CapturesContext struct {
	Handler    *captures.Handler
	Service    captures.ServiceInterface
	Repository captures.RepositoryInterface
}

type FileContext struct {
	Handler              *files.Handler
	Service              files.ServiceInterface
	RecentFileService    files.RecentFileServiceInterface
	Repository           files.RepositoryInterface
	RecentFileRepository files.RecentFileRepositoryInterface
}

type ImageContext struct {
	Handler        *imagedom.Handler
	SummaryHandler *imagedom.ImageSummaryHandler
	LibraryHandler *imagedom.LibraryHandler
	AlbumHandler   *imagedom.AlbumHandler
	Service        imagedom.ServiceInterface
	Repository     imagedom.RepositoryInterface
}

type JobsContext struct {
	Handler    *jobs.Handler
	Service    jobs.ServiceInterface
	Repository jobs.RepositoryInterface
}

type DiaryContext struct {
	Handler    *diary.Handler
	Service    diary.ServiceInterface
	Repository diary.RepositoryInterface
}

type MusicContext struct {
	Handler                 *music.Handler
	SummaryHandler          *music.AudioSummaryHandler
	CoverHandler            *music.CoverHandler
	TranscodeHandler        *music.TranscodeHandler
	Service                 music.ServiceInterface
	Repository              music.RepositoryInterface
	AudioMetadataRepository music.AudioMetadataRepositoryInterface
}

type VideoContext struct {
	Handler            *video.Handler
	SummaryHandler     *video.VideoSummaryHandler
	AudioTrackHandler  *video.AudioTrackHandler
	RemuxStartHandler  *video.RemuxStartHandler
	RemuxHandler       *video.RemuxHandler
	TranscodeHandler   *video.TranscodeHandler
	SubtitleHandler    *video.SubtitleHandler
	Service            video.ServiceInterface
	Repository         video.RepositoryInterface
	MetadataRepository video.VideoMetadataRepositoryInterface
}

type AnalyticsContext struct {
	Handler    *analytics.Handler
	Service    analytics.ServiceInterface
	Repository analytics.RepositoryInterface
}

type ConfigurationContext struct {
	Handler    *configuration.Handler
	Service    configuration.ServiceInterface
	Repository configuration.RepositoryInterface
}

type DocumentTextContext struct {
	Handler    *documenttext.Handler
	Service    documenttext.ServiceInterface
	Repository documenttext.RepositoryInterface
}

type SearchContext struct {
	Handler    *search.Handler
	Service    search.ServiceInterface
	Repository search.RepositoryInterface
}

type NotificationContext struct {
	Handler    *notifications.Handler
	Service    notifications.ServiceInterface
	Repository notifications.RepositoryInterface
}

type LibrariesContext struct {
	Handler    *libraries.Handler
	Service    libraries.ServiceInterface
	Repository libraries.RepositoryInterface
}

type WatchFoldersContext struct {
	Handler    *watchfolders.Handler
	Service    *watchfolders.Service
	Repository watchfolders.RepositoryInterface
}

type TakeoutContext struct {
	Handler           *takeout.Handler
	Service           takeout.ServiceInterface
	ImportRepository  *takeout.ImportRepository
	SidecarRepository *takeout.SidecarRepository
}

type AIProvidersContext struct {
	Handler    *aiproviders.Handler
	Service    aiproviders.ServiceInterface
	Repository aiproviders.RepositoryInterface
	ClaudeCLI  *claudeCLIQuotaHolder
}

type OllamaContext struct {
	Handler *ollamamgmt.Handler
	Service ollamamgmt.ServiceInterface
	Daemon  *ollamamgmt.DaemonManager
}

type AssistantContext struct {
	Handler    *assistant.Handler
	Service    assistant.ServiceInterface
	Repository assistant.RepositoryInterface
}

type IngestContext struct {
	Handler          *ingest.Handler
	Service          ingest.ServiceInterface
	YtDlp            *ingest.YtDlpService
	YtDlpHandler     *ingest.YtDlpHandler
	Notifier         ingest.Notifier
	Downloads        *ingest.DownloadRepository
	DownloadsHandler *ingest.DownloadsHandler
}

// newIngestContext builds the server-side media-fetch module: the URL fetch
// (enqueued as a background yt-dlp job) plus the yt-dlp binary lifecycle
// (version status, verified manual update, and the update-available checker
// that raises a notification).
func newIngestContext(jobsRepository jobs.RepositoryInterface, downloadRepository *ingest.DownloadRepository, notifier ingest.Notifier) *IngestContext {
	ytdlp := ingest.NewYtDlpService()
	service := ingest.NewService(jobsRepository, downloadRepository, ytdlp)
	return &IngestContext{
		Handler:          ingest.NewHandler(service),
		Service:          service,
		YtDlp:            ytdlp,
		YtDlpHandler:     ingest.NewYtDlpHandler(ytdlp),
		Notifier:         notifier,
		Downloads:        downloadRepository,
		DownloadsHandler: ingest.NewDownloadsHandler(ingest.NewDownloadsService(downloadRepository, service)),
	}
}

func NewContext(db *sql.DB) *AppContext {

	dbContext := database.NewDbContext(db)

	loggerService := logger.NewLoggerService(logger.NewLoggerRepository(dbContext))
	mcpRuns := mcpserver.NewRegistry(time.Now)
	aiService, aiProvidersContext := newAIStack(dbContext, mcpserver.NewTaskRunStarter(mcpRuns, mcpserver.DefaultBaseURL))
	jobsContext := newJobsContext(dbContext)
	ollamaContext := newOllamaContext(aiProvidersContext.Service, jobsContext.Repository)
	fileContext := newFileContext(dbContext, loggerService, jobsContext.Repository)
	imageContext := newImageContext(dbContext, loggerService, jobsContext.Repository)
	diaryContext := newDiaryContext(dbContext, loggerService)
	musicContext := newMusicContext(dbContext, loggerService, aiService, fileContext.Service, fileContext.RecentFileService)
	videoContext := newVideoContext(dbContext, loggerService, fileContext.Service, fileContext.RecentFileService)
	configurationContext := newConfigurationContext(dbContext, loggerService)
	documentTextContext := newDocumentTextContext(dbContext, jobsContext.Repository, configurationContext.Service)
	searchContext := newSearchContext(dbContext, aiService, documentTextContext.Service)
	notificationContext := newNotificationContext(dbContext)
	librariesContext := newLibrariesContext(dbContext, loggerService)
	capturesContext := newCapturesContext(dbContext, loggerService, fileContext.Service, notificationContext.Service, librariesContext.Service, fileContext.Service)
	watchFoldersContext := newWatchFoldersContext(dbContext, loggerService)
	accessControlContext := newAccessControlContext(dbContext, loggerService)
	trashContext := newTrashContext(dbContext, loggerService, fileContext.Service)
	analyticsContext := newAnalyticsContext(dbContext, aiService, trashContext.Service, jobsContext.Repository)
	// Delete-to-trash: files cannot import trash (trash already leans on
	// files), so the bin arrives by interface after both contexts exist.
	fileContext.Service.SetTrashBin(trashContext.Service)
	fileContext.Service.SetProcessingStagesReader(newConfigurationProcessingStages(configurationContext.Service))
	var storageAreasProvider storagepath.AreasProvider
	deferredStorageAreas := func() ([]storagepath.Area, error) { return storageAreasProvider() }
	reindexLauncher := engine.NewReindexLauncher(jobsContext.Repository)
	storageRootsContext := newStorageRootsContext(dbContext, loggerService, fileContext.Service, deferredStorageAreas, reindexLauncher)
	// Load the registered roots (seeding ENTRY_POINT on first boot) before
	// workers and watchers start consuming the registry.
	if err := storageRootsContext.Service.ReloadRegistry(); err != nil {
		log.Printf("storageroots: registry load failed (falling back to ENTRY_POINT): %v", err)
	}
	indexingContext := newIndexingContext(dbContext, loggerService, reindexLauncher, storageRootsContext.Service, fileContext.Service, configurationContext.Service)
	runReportsRepository := storagerunreport.NewRepository(dbContext)
	backupContext := newBackupContext(dbContext, deferredStorageAreas, runReportsRepository, jobsContext.Repository)
	tieringContext := newTieringContext(dbContext, deferredStorageAreas, runReportsRepository)
	storageAreasProvider = newStorageAreasProvider(storageRootsContext.Repository, tieringContext.Service, backupContext.Service, watchFoldersContext.Repository)
	watchFoldersContext.Service.SetAreasProvider(deferredStorageAreas)
	autoShutdownContext := newAutoShutdownContext(dbContext)
	vacuumContext := newVacuumContext(dbContext)
	emailContext := newEmailContext(dbContext, jobsContext.Repository, aiService)
	vaultContext := newVaultContext(dbContext, notificationContext.Service)
	takeoutContext := newTakeoutContext(dbContext, loggerService, librariesContext.Service, jobsContext.Repository, notificationContext.Service)
	distributionContext := newDistributionContext()
	ingestContext := newIngestContext(jobsContext.Repository, ingest.NewDownloadRepository(dbContext), notificationContext.Service)
	updateService := updater.NewService()
	updateService.SetNotifier(notificationContext.Service)
	updateHandler := updater.NewHandler(updateService, loggerService)
	dependenciesContext := newDependenciesContext(ingestContext, ollamaContext, aiProvidersContext)
	assistantAgent := buildAssistantAgent(aiService, searchContext.Service)
	assistantContext := newAssistantContext(dbContext, aiService, assistantAgent)

	context := &AppContext{
		MCPRuns:       mcpRuns,
		DB:            dbContext,
		Logger:        loggerService,
		AccessControl: accessControlContext,
		AI:            aiService,
		Assistant:     assistantContext,
		AIProviders:   aiProvidersContext,
		Ollama:        ollamaContext,
		Tasks:         &tasks,
		Files:         fileContext,
		Image:         imageContext,
		Jobs:          jobsContext,
		Diary:         diaryContext,
		Music:         musicContext,
		Video:         videoContext,
		Analytics:     analyticsContext,
		Configuration: configurationContext,
		Search:        searchContext,
		DocumentText:  documentTextContext,
		Notifications: notificationContext,
		Captures:      capturesContext,
		Libraries:     librariesContext,
		WatchFolders:  watchFoldersContext,
		StorageRoots:  storageRootsContext,
		StoragePaths:  newStoragePathsContext(deferredStorageAreas),
		Indexing:      indexingContext,
		Email:         emailContext,
		Vault:         vaultContext,
		Takeout:       takeoutContext,
		Trash:         trashContext,
		Backup:        backupContext,
		Tiering:       tieringContext,
		RunReports:    runReportsRepository,
		AutoShutdown:  autoShutdownContext,
		SystemMonitor: systemmonitor.NewMonitor(systemmonitor.NewRepository(dbContext), notificationContext.Service),
		Vacuum:        vacuumContext,
		Distribution:  distributionContext,
		Ingest:        ingestContext,
		Dependencies:  dependenciesContext,
		UpdateHandler: updateHandler,
		UpdateService: updateService,
	}
	return context
}

// newAssistantContext builds the conversational chat module: the hot-swappable
// AI service, a repository persisting conversations/history, and the tool-calling
// agent.
func newAssistantContext(dbContext *database.DbContext, aiService ai.ServiceInterface, assistantAgent assistant.AgentInterface) *AssistantContext {
	repository := assistant.NewRepository(dbContext)
	service := assistant.NewService(aiService, repository, assistantAgent)
	handler := assistant.NewHandler(service)
	return &AssistantContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

// buildAssistantAgent wires the tool registry. Tool handlers are constructed here
// (the composition root) so the generic agent package stays free of feature
// dependencies. Today it exposes one read-only tool: file search.
const assistantSearchLimit = 5

var errSearchUnavailable = errors.New("search service unavailable")

func buildAssistantAgent(aiService ai.ServiceInterface, searchService search.ServiceInterface) assistant.AgentInterface {
	registry := agent.NewRegistry()
	registry.Register(buildSearchTool(searchService))
	return agent.NewAgent(aiService, registry)
}

func buildSearchTool(searchService search.ServiceInterface) agent.Tool {
	return agent.Tool{
		Name:        "buscar_arquivos",
		Description: "Busca arquivos, pastas, músicas, vídeos e imagens no NAS a partir de um termo de busca.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"query":{"type":"string","description":"Termo de busca, ex.: nome do arquivo ou assunto"}},"required":["query"]}`),
		Keywords: []string{
			"arquivo", "arquivos", "busca", "buscar", "procur", "acha", "achar", "encontr",
			"pasta", "foto", "fotos", "imagem", "imagens", "pdf", "documento", "documentos",
			"música", "musica", "músicas", "musicas", "vídeo", "video", "vídeos", "videos",
		},
		Handler: func(ctx context.Context, args json.RawMessage) (string, error) {
			var parsed struct {
				Query string `json:"query"`
			}
			if err := json.Unmarshal(args, &parsed); err != nil {
				return "", fmt.Errorf("argumentos inválidos: %w", err)
			}
			query := strings.TrimSpace(parsed.Query)
			if query == "" {
				return "Nenhum termo de busca informado.", nil
			}
			return searchFilesAsText(searchService)(ctx, query)
		},
	}
}

func searchFilesOf(appContext *AppContext) mcpserver.FileSearchFunc {
	if appContext.Search == nil {
		return func(context.Context, string) (string, error) { return "", errSearchUnavailable }
	}
	return searchFilesAsText(appContext.Search.Service)
}

func searchFilesAsText(searchService search.ServiceInterface) mcpserver.FileSearchFunc {
	return func(_ context.Context, query string) (string, error) {
		result, err := searchService.SearchGlobal(query, assistantSearchLimit)
		if err != nil {
			return "", err
		}
		return formatSearchResults(query, result), nil
	}
}

func formatSearchResults(query string, result search.GlobalSearchResponseDto) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Resultados para %q:\n", query)
	total := 0
	for _, f := range result.Files {
		fmt.Fprintf(&b, "- Arquivo: %s (%s)\n", f.Name, f.Path)
		total++
	}
	for _, f := range result.Folders {
		fmt.Fprintf(&b, "- Pasta: %s (%s)\n", f.Name, f.Path)
		total++
	}
	for _, v := range result.Videos {
		fmt.Fprintf(&b, "- Vídeo: %s (%s)\n", v.Name, v.Path)
		total++
	}
	for _, img := range result.Images {
		fmt.Fprintf(&b, "- Imagem: %s (%s)\n", img.Name, img.Path)
		total++
	}
	for _, track := range result.Tracks {
		fmt.Fprintf(&b, "- Música: %s (%s)\n", track.Title, track.Path)
		total++
	}
	for _, a := range result.Artists {
		fmt.Fprintf(&b, "- Artista: %s (%d faixas)\n", a.Artist, a.TrackCount)
		total++
	}
	if total == 0 {
		return fmt.Sprintf("Nenhum resultado encontrado para %q.", query)
	}
	return b.String()
}

func newJobsContext(dbContext *database.DbContext) *JobsContext {
	repository := jobs.NewRepository(dbContext)
	service := jobs.NewServiceWithRetryLauncher(repository, files.NewRepository(dbContext), repository, engine.NewJobRetryLauncher(repository))
	handler := jobs.NewHandler(service)
	return &JobsContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newFileContext(dbContext *database.DbContext, logger logger.LoggerServiceInterface, jobsRepository jobs.RepositoryInterface) *FileContext {
	repository := files.NewRepository(dbContext)
	recentFileRepository := files.NewRecentFileRepository(dbContext)

	service := files.NewService(repository, jobsRepository, tasks)
	recentFileService := files.NewRecentFileService(recentFileRepository)

	handler := files.NewHandler(service, recentFileService, logger)
	return &FileContext{
		Handler:              handler,
		Service:              service,
		RecentFileService:    recentFileService,
		Repository:           repository,
		RecentFileRepository: recentFileRepository,
	}
}

func newImageContext(dbContext *database.DbContext, logger logger.LoggerServiceInterface, jobsRepository imagedom.JobEnqueuer) *ImageContext {
	repository := imagedom.NewRepository(dbContext)
	service := imagedom.NewService(repository, jobsRepository)
	handler := imagedom.NewHandler(service, logger)
	summaryHandler := imagedom.NewImageSummaryHandler(imagedom.NewImageSummaryService(imagedom.NewImageSummaryRepository(dbContext)), logger)
	libraryService := imagedom.NewLibraryService(imagedom.NewLibraryRepository(dbContext))
	libraryHandler := imagedom.NewLibraryHandler(libraryService, logger)
	albumHandler := imagedom.NewAlbumHandler(imagedom.NewAlbumService(imagedom.NewAlbumRepository(dbContext), libraryService), logger)
	return &ImageContext{
		Handler:        handler,
		SummaryHandler: summaryHandler,
		LibraryHandler: libraryHandler,
		AlbumHandler:   albumHandler,
		Service:        service,
		Repository:     repository,
	}
}

func newMusicContext(dbContext *database.DbContext, loggerSvc logger.LoggerServiceInterface, aiService ai.ServiceInterface, filesService files.ServiceInterface, recentFileService files.RecentFileServiceInterface) *MusicContext {
	repository := music.NewRepository(dbContext)
	audioMetadataRepository := music.NewAudioMetadataRepository(dbContext)
	service := music.NewService(repository, audioMetadataRepository, aiService)
	handler := music.NewHandler(service, filesService, recentFileService, loggerSvc)
	summaryHandler := music.NewAudioSummaryHandler(music.NewAudioSummaryService(music.NewAudioSummaryRepository(dbContext)), loggerSvc)
	coverHandler := music.NewCoverHandler(music.NewCoverService(filesService, repository, config.GetBuildConfig("ThumbnailPath")), loggerSvc)
	return &MusicContext{
		Handler:                 handler,
		SummaryHandler:          summaryHandler,
		CoverHandler:            coverHandler,
		TranscodeHandler:        music.NewFFmpegTranscodeHandler(filesService, loggerSvc),
		Service:                 service,
		Repository:              repository,
		AudioMetadataRepository: audioMetadataRepository,
	}
}

func newVideoContext(dbContext *database.DbContext, logger logger.LoggerServiceInterface, filesService files.ServiceInterface, recentFileService files.RecentFileServiceInterface) *VideoContext {
	repository := video.NewRepository(dbContext)
	metadataRepository := video.NewVideoMetadataRepository(dbContext)
	service := video.NewService(repository)
	handler := video.NewHandler(service, filesService, recentFileService, logger)
	summaryService := video.NewVideoSummaryService(video.NewVideoSummaryRepository(dbContext))
	summaryHandler := video.NewVideoSummaryHandler(summaryService, logger)
	remuxHandler := video.NewFFmpegRemuxHandler(filesService, summaryService, logger)
	transcodeHandler := video.NewFFmpegTranscodeHandler(filesService, summaryService, logger)
	subtitleHandler := video.NewSubtitleHandler(filesService, video.NewSubtitleService(video.NewSubtitleRepository(dbContext)))
	subtitleHandler.UseEmbeddedSubtitles(video.NewEmbeddedSubtitleService())
	audioTrackService := video.NewAudioTrackService()
	remuxHandler.UseAudioTracks(audioTrackService)
	transcodeHandler.UseAudioTracks(audioTrackService)
	sharedPlaybackAccess := video.NewSharedPlaybackAccess()
	handler.UseSharedPlaybackAccess(sharedPlaybackAccess)
	remuxHandler.UseSharedPlaybackAccess(sharedPlaybackAccess)
	transcodeHandler.UseSharedPlaybackAccess(sharedPlaybackAccess)
	return &VideoContext{
		AudioTrackHandler:  video.NewAudioTrackHandler(filesService, audioTrackService),
		RemuxStartHandler:  video.NewFFprobeRemuxStartHandler(filesService),
		RemuxHandler:       remuxHandler,
		TranscodeHandler:   transcodeHandler,
		SubtitleHandler:    subtitleHandler,
		Handler:            handler,
		SummaryHandler:     summaryHandler,
		Service:            service,
		Repository:         repository,
		MetadataRepository: metadataRepository,
	}
}

func newDiaryContext(dbContext *database.DbContext, logger logger.LoggerServiceInterface) *DiaryContext {
	repository := diary.NewRepository(dbContext)
	service := diary.NewService(repository, tasks)
	handler := diary.NewHandler(service, logger)
	return &DiaryContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newAnalyticsContext(dbContext *database.DbContext, aiService ai.ServiceInterface, trashService analytics.TrashSummaryReader, jobsRepository jobs.RepositoryInterface) *AnalyticsContext {
	repository := analytics.NewRepository(dbContext)
	service := analytics.NewServiceWithProcessingRetry(repository, aiService, trashService, engine.NewProcessingRetryLauncher(jobsRepository))
	handler := analytics.NewHandler(service)
	return &AnalyticsContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newConfigurationContext(dbContext *database.DbContext, loggerService logger.LoggerServiceInterface) *ConfigurationContext {
	repository := configuration.NewRepository(dbContext)
	service := configuration.NewService(repository)
	handler := configuration.NewHandler(service, loggerService)
	if dbContext != nil && dbContext.GetDatabase() != nil {
		_ = service.ApplyRuntimeSettings()
	}

	return &ConfigurationContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newNotificationContext(dbContext *database.DbContext) *NotificationContext {
	repository := notifications.NewRepository(dbContext)
	service := notifications.NewService(repository)
	handler := notifications.NewHandler(service)

	return &NotificationContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newDocumentTextContext(dbContext *database.DbContext, jobsRepository jobs.RepositoryInterface, indexingPreferences indexingPreferencesReader) *DocumentTextContext {
	repository := documenttext.NewRepository(dbContext)
	service := documenttext.NewServiceWithIndexingSwitch(repository, engine.NewDocumentReindexLauncher(jobsRepository), newConfigurationDocumentTextIndexingSwitch(indexingPreferences))
	handler := documenttext.NewHandler(service)

	return &DocumentTextContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newSearchContext(dbContext *database.DbContext, aiService ai.ServiceInterface, documentSearcher search.DocumentSearcher) *SearchContext {
	repository := search.NewRepository(dbContext)
	service := search.NewServiceWithDocuments(repository, aiService, documentSearcher)
	handler := search.NewHandler(service)

	return &SearchContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newLibrariesContext(
	dbContext *database.DbContext,
	loggerService logger.LoggerServiceInterface,
) *LibrariesContext {
	repository := libraries.NewRepository(dbContext)
	service := libraries.NewService(repository)
	handler := libraries.NewHandler(service, loggerService)

	return &LibrariesContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newIndexingContext(
	dbContext *database.DbContext,
	loggerService logger.LoggerServiceInterface,
	reindexLauncher *engine.ReindexLauncher,
	rootsService storageroots.ServiceInterface,
	filesService files.ServiceInterface,
	scanIntervalReader indexing.ScanIntervalReader,
) *IndexingContext {
	service := indexing.NewService(reindexLauncher, rootsService, filesService, indexing.NewRepository(dbContext), scanIntervalReader)
	handler := indexing.NewHandler(service, loggerService)

	return &IndexingContext{
		Handler: handler,
		Service: service,
	}
}

func newStoragePathsContext(areasProvider storagepath.AreasProvider) *StoragePathsContext {
	service := storagepaths.NewService(areasProvider)
	return &StoragePathsContext{
		Handler: storagepaths.NewHandler(service),
		Service: service,
	}
}

func newStorageRootsContext(
	dbContext *database.DbContext,
	loggerService logger.LoggerServiceInterface,
	filesService files.ServiceInterface,
	areasProvider storagepath.AreasProvider,
	indexLauncher storageroots.IndexLauncher,
) *StorageRootsContext {
	repository := storageroots.NewRepository(dbContext)
	service := storageroots.NewService(repository, filesService, filesService)
	service.SetAreasProvider(areasProvider)
	service.SetIndexLauncher(indexLauncher)
	handler := storageroots.NewHandler(service, loggerService)

	return &StorageRootsContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newTrashContext(
	dbContext *database.DbContext,
	loggerService logger.LoggerServiceInterface,
	filesService files.ServiceInterface,
) *TrashContext {
	repository := trash.NewRepository(dbContext)
	service := trash.NewService(repository, filesService)
	handler := trash.NewHandler(service, loggerService)

	return &TrashContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newBackupContext(dbContext *database.DbContext, areasProvider storagepath.AreasProvider, runReports storagerunreport.ReaderInterface, jobEnqueuer backup.JobEnqueuer) *BackupContext {
	repository := backup.NewRepository(dbContext)
	service := backup.NewService(repository)
	service.SetJobEnqueuer(jobEnqueuer)
	service.SetAreasProvider(areasProvider)
	service.SetRunReportReader(runReports)
	handler := backup.NewHandler(service)

	return &BackupContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newTieringContext(dbContext *database.DbContext, areasProvider storagepath.AreasProvider, runReports storagerunreport.ReaderInterface) *TieringContext {
	repository := tiering.NewRepository(dbContext)
	service := tiering.NewService(repository)
	service.SetAreasProvider(areasProvider)
	service.SetRunReportReader(runReports)
	handler := tiering.NewHandler(service)

	return &TieringContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newAutoShutdownContext(dbContext *database.DbContext) *AutoShutdownContext {
	repository := autoshutdown.NewRepository(dbContext)
	service := autoshutdown.NewService(repository).WithProcessStartedAt(config.AppConfig.StartupTime)
	countdown := autoshutdown.NewCountdown()
	handler := autoshutdown.NewHandler(service, countdown)

	return &AutoShutdownContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
		Countdown:  countdown,
	}
}

func newVacuumContext(dbContext *database.DbContext) *VacuumContext {
	repository := vacuum.NewRepository(dbContext)
	deviceClient := tuya.NewClient(vacuumDeviceTimeout)
	cloudClient := tuyacloud.NewClient(&http.Client{Timeout: vacuumCloudTimeout})
	service := vacuum.NewService(repository, deviceClient, tuya.LocalNetworkCandidates, cloudClient)
	handler := vacuum.NewHandler(service)
	pathListener := vacuum.NewPathListener(service, deviceClient)
	service.SetRobotChangedHandler(pathListener.Restart)

	return &VacuumContext{
		Handler:      handler,
		PathListener: pathListener,
		Service:      service,
		Repository:   repository,
	}
}

// newEmailContext wires the e-mail accounts module. Without a valid
// EMAIL_TOKEN_KEY the whole feature refuses to turn on (returns nil; the
// routes then answer EMAIL_FEATURE_DISABLED_NO_KEY) — tokens are never stored
// unencrypted.
func newEmailContext(dbContext *database.DbContext, jobsRepository jobs.RepositoryInterface, aiService ai.ServiceInterface) *EmailContext {
	key := config.AppConfig.EmailTokenKey
	if key == "" {
		log.Println("email: EMAIL_TOKEN_KEY not configured; e-mail integration is off")
		return nil
	}

	cipher, err := crypto.NewAESGCM(key)
	if err != nil {
		log.Printf("email: invalid EMAIL_TOKEN_KEY (%v); e-mail integration is off", err)
		return nil
	}

	repository := email.NewRepository(dbContext)
	service := email.NewService(repository, cipher, email.Config{
		GoogleClientID:        config.AppConfig.EmailGoogleClientID,
		GoogleClientSecret:    config.AppConfig.EmailGoogleClientSecret,
		MicrosoftClientID:     config.AppConfig.EmailMSClientID,
		RetentionDays:         config.AppConfig.EmailRetentionDays,
		MaxMessagesPerAccount: config.AppConfig.EmailMaxMessagesPerAccount,
	})
	// The jobs repository lets the manual-sync endpoint enqueue an email_sync job.
	service.SetJobsDispatcher(jobsRepository)
	// The AI seam powers the analysis step. aiService is the hot-swappable
	// *ai.Manager, which satisfies email.AIRouter (Execute + Named + Enabled), so
	// a provider toggle reflects in the next analysis with no restart. When the
	// concrete is something else (e.g. a test double) the analysis stays off.
	if router, ok := aiService.(email.AIRouter); ok {
		service.SetAIRouter(router)
	}
	handler := email.NewHandler(service)

	return &EmailContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newVaultContext(dbContext *database.DbContext, notifier vault.Notifier) *VaultContext {
	key := config.AppConfig.VaultKey
	if key == "" {
		log.Println("vault: VAULT_KEY not configured; password vault is off")
		return nil
	}

	cipher, err := crypto.NewAESGCM(key)
	if err != nil {
		log.Println("vault: invalid VAULT_KEY (must be 32 bytes base64); password vault is off")
		return nil
	}

	repository := vault.NewRepository(dbContext)
	service := vault.NewService(repository, cipher)
	service.SetNotifier(notifier)

	return &VaultContext{
		Handler:    vault.NewHandler(service),
		Service:    service,
		Repository: repository,
	}
}

func newAccessControlContext(
	dbContext *database.DbContext,
	loggerService logger.LoggerServiceInterface,
) *AccessControlContext {
	repository := accesscontrol.NewRepository(dbContext)
	service := accesscontrol.NewService(repository)
	handler := accesscontrol.NewHandler(service, loggerService)

	return &AccessControlContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newWatchFoldersContext(
	dbContext *database.DbContext,
	loggerService logger.LoggerServiceInterface,
) *WatchFoldersContext {
	repository := watchfolders.NewRepository(dbContext)
	service := watchfolders.NewService(repository)
	handler := watchfolders.NewHandler(service, loggerService)

	return &WatchFoldersContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

func newCapturesContext(
	dbContext *database.DbContext,
	loggerService logger.LoggerServiceInterface,
	uploadJobDispatcher captures.UploadJobDispatcherInterface,
	notificationService notifications.ServiceInterface,
	librariesProvider captures.LibrariesProviderInterface,
	filesProvider captures.FilesProviderInterface,
) *CapturesContext {
	repository := captures.NewRepository(dbContext)
	service := captures.NewService(repository, uploadJobDispatcher, notificationService, librariesProvider, filesProvider)
	handler := captures.NewHandler(service, loggerService)
	return &CapturesContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}

// newAIStack wires the persisted provider configuration to a hot-swappable
// AI service. The returned ai.ServiceInterface is an *ai.Manager: editing a
// provider through the API rebuilds the underlying router without a restart.
func newAIStack(dbContext *database.DbContext, taskRuns claudecli.TaskRunStarter) (ai.ServiceInterface, *AIProvidersContext) {
	cfg := ai.LoadConfig()

	repository := aiproviders.NewRepository(dbContext)
	service := aiproviders.NewService(repository, cfg)

	manager := ai.NewManager(nil)
	claudeCLIHolder := &claudeCLIQuotaHolder{}
	var usageRecorder ai.UsageRecorder
	if dbContext != nil && dbContext.GetDatabase() != nil {
		usageRecorder = aiusage.NewRepository(dbContext)
	}

	if dbContext != nil && dbContext.GetDatabase() != nil {
		if err := service.EnsureDefaults(); err != nil {
			log.Printf("AI providers: failed to seed defaults: %v\n", err)
		}
	}

	rebuild := func() {
		models, err := service.GetProviderModels()
		if err != nil {
			log.Printf("AI providers: failed to load configuration: %v\n", err)
			return
		}
		providers, named := buildProvidersFromModels(models, cfg, usageRecorder, taskRuns)
		manager.Swap(buildServiceFromProviders(providers))
		// Repopulate the by-name registry so the e-mail analysis sees a provider
		// toggle without a restart (hot-swap).
		manager.SwapNamed(named)
		claudeCLIHolder.Set(findClaudeCLIProvider(named[string(aiproviders.ProviderClaudeCLI)]))
	}

	if dbContext != nil && dbContext.GetDatabase() != nil {
		rebuild()
	}
	service.SetOnChange(rebuild)

	handler := aiproviders.NewHandler(service)
	testService := aiproviders.NewClaudeCLITestService(repository, aiproviders.NewClaudeCLIProbe)
	statusService := aiproviders.NewClaudeCLIStatusService(repository, claudeCLIHolder.UnavailableUntil, testService)
	handler.SetClaudeCLI(testService, statusService)

	return manager, &AIProvidersContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
		ClaudeCLI:  claudeCLIHolder,
	}
}

// newOllamaContext builds the Ollama management module. The daemon base URL is
// resolved dynamically from the persisted provider configuration so changes
// made through the UI take effect without a restart.
func newOllamaContext(aiProvidersService aiproviders.ServiceInterface, jobsRepository jobs.RepositoryInterface) *OllamaContext {
	cfg := ai.LoadConfig()
	fallbackBaseURL := cfg.OllamaBaseURL

	resolver := func() string {
		if aiProvidersService != nil {
			if models, err := aiProvidersService.GetProviderModels(); err == nil {
				for _, model := range models {
					if model.Name == aiproviders.ProviderOllama && strings.TrimSpace(model.BaseURL) != "" {
						return model.BaseURL
					}
				}
			}
		}
		return fallbackBaseURL
	}

	// enabled reads the live provider config so the autostart only fires when the
	// operator actually turned Ollama on (matches buildProvidersFromModels).
	enabled := func() bool {
		if aiProvidersService == nil {
			return false
		}
		models, err := aiProvidersService.GetProviderModels()
		if err != nil {
			return false
		}
		for _, model := range models {
			if model.Name == aiproviders.ProviderOllama {
				return model.Enabled
			}
		}
		return false
	}

	service := ollamamgmt.NewService(resolver, jobsRepository)
	handler := ollamamgmt.NewHandler(service)
	daemon := ollamamgmt.NewDaemonManager(ollamamgmt.DaemonConfig{
		Autostart:    cfg.OllamaAutostart,
		Binary:       cfg.OllamaBinary,
		StartTimeout: cfg.OllamaStartTimeout,
	}, resolver, enabled)

	return &OllamaContext{
		Handler: handler,
		Service: service,
		Daemon:  daemon,
	}
}

func aiTaskTypes() []ai.TaskType {
	return []ai.TaskType{
		ai.TaskClassification,
		ai.TaskExtraction,
		ai.TaskSummarization,
		ai.TaskGeneration,
		ai.TaskSimple,
		ai.TaskComplex,
	}
}

func providerTimeout(model aiproviders.ProviderModel, cfg ai.Config) time.Duration {
	if model.Params.TimeoutSeconds > 0 {
		return time.Duration(model.Params.TimeoutSeconds) * time.Second
	}
	return cfg.DefaultTimeout
}

func claudeCLITimeout(model aiproviders.ProviderModel) time.Duration {
	if model.Params.TimeoutSeconds > 0 {
		return time.Duration(model.Params.TimeoutSeconds) * time.Second
	}
	return aiproviders.DefaultClaudeCLITimeoutSeconds * time.Second
}

// withProviderRetry wraps a provider with its own persisted retry policy, so
// each provider's timeout/retry tuning (from the ai_providers table) is applied
// independently.
func withProviderRetry(provider ai.Provider, model aiproviders.ProviderModel) ai.Provider {
	backoff := time.Duration(model.Params.RetryBackoffMS) * time.Millisecond
	return ai.WithRetry(provider, model.Params.MaxRetries, backoff)
}

// buildServiceFromProviders builds the task router over an already-constructed,
// priority-ordered provider list (the first becomes primary, the rest
// fallbacks). Operational tuning (model, base_url, timeout, retries) is baked
// into each provider by buildProvidersFromModels. Returns nil when the list is
// empty, which callers treat as "AI unavailable".
func buildServiceFromProviders(providers []ai.Provider) ai.ServiceInterface {
	if len(providers) == 0 {
		log.Println("AI service has no enabled providers")
		return nil
	}

	router := ai.NewRouter()
	for _, taskType := range aiTaskTypes() {
		router.RegisterChain(taskType, providers...)
	}

	log.Printf("AI service enabled with %d provider(s)\n", len(providers))
	return ai.NewService(router)
}

// buildProvidersFromModels constructs the enabled providers once, returning both
// the priority-ordered chain (for the router) and a by-name map (for the
// Manager's Named lookup, used by the e-mail analysis to pin a provider). A cloud
// provider with no API key is skipped from both.
func buildProvidersFromModels(models []aiproviders.ProviderModel, cfg ai.Config, usageRecorder ai.UsageRecorder, taskRuns claudecli.TaskRunStarter) ([]ai.Provider, map[string]ai.Provider) {
	var providers []ai.Provider
	named := make(map[string]ai.Provider)

	for _, model := range models {
		if !model.Enabled {
			continue
		}

		switch model.Name {
		case aiproviders.ProviderOllama:
			keepAlive := model.Params.KeepAlive
			if keepAlive == "" {
				keepAlive = cfg.OllamaKeepAlive
			}
			base := ollama.NewProvider(model.BaseURL, model.Model, keepAlive, providerTimeout(model, cfg))
			provider := ai.WithUsageRecording(withProviderRetry(base, model), usageRecorder)
			providers = append(providers, provider)
			named[string(aiproviders.ProviderOllama)] = provider
			log.Printf("AI provider enabled: ollama (%s @ %s)\n", model.Model, model.BaseURL)
		case aiproviders.ProviderOpenAI:
			if cfg.OpenAIAPIKey == "" {
				log.Println("AI provider openai enabled but no API key configured; skipping")
				continue
			}
			base := openai.NewProvider(cfg.OpenAIAPIKey, model.Model, model.BaseURL, providerTimeout(model, cfg))
			provider := ai.WithUsageRecording(withProviderRetry(base, model), usageRecorder)
			providers = append(providers, provider)
			named[string(aiproviders.ProviderOpenAI)] = provider
			log.Printf("AI provider enabled: openai (%s)\n", model.Model)
		case aiproviders.ProviderAnthropic:
			if cfg.AnthropicAPIKey == "" {
				log.Println("AI provider anthropic enabled but no API key configured; skipping")
				continue
			}
			base := anthropic.NewProvider(cfg.AnthropicAPIKey, model.Model, providerTimeout(model, cfg))
			provider := ai.WithUsageRecording(withProviderRetry(base, model), usageRecorder)
			providers = append(providers, provider)
			named[string(aiproviders.ProviderAnthropic)] = provider
			log.Printf("AI provider enabled: anthropic (%s)\n", model.Model)
		case aiproviders.ProviderClaudeCLI:
			base := claudecli.New(claudecli.Config{
				BinaryPath:       model.Params.BinaryPath,
				ConfigDir:        model.Params.ConfigDir,
				Model:            model.Model,
				Timeout:          claudeCLITimeout(model),
				BatchSize:        model.Params.BatchSize,
				AllowedFunctions: model.Params.AllowedFunctions,
			}, claudecli.WithTaskRunStarter(taskRuns))
			provider := ai.WithUsageRecording(withProviderRetry(base, model), usageRecorder)
			providers = append(providers, provider)
			named[string(aiproviders.ProviderClaudeCLI)] = provider
			log.Printf("AI provider enabled: claude_cli (%s)\n", model.Model)
		}
	}

	return providers, named
}

func newTakeoutContext(
	dbContext *database.DbContext,
	loggerService logger.LoggerServiceInterface,
	libraryResolver takeout.LibraryResolverInterface,
	jobsRepository jobs.RepositoryInterface,
	notificationService notifications.ServiceInterface,
) *TakeoutContext {
	importRepository := takeout.NewImportRepository(dbContext)
	service := takeout.NewService(jobsRepository, libraryResolver, notificationService, importRepository, importRepository)
	handler := takeout.NewHandler(service, loggerService)
	return &TakeoutContext{
		Handler:           handler,
		Service:           service,
		ImportRepository:  importRepository,
		SidecarRepository: takeout.NewSidecarRepository(dbContext),
	}
}

// distributionDownloadsDir is where pre-built client apps (APKs, the browser
// extension zip) and their manifest.json are shipped, next to ./dist. CI builds
// the artifacts and the updater syncs this directory in place; the server only
// hosts them, it never builds them.
const distributionDownloadsDir = "./downloads"

// newDistributionContext wires the client-app download catalog. It is
// filesystem-backed (no DB): a missing downloads/ directory simply yields an
// empty catalog, so the dev server, which ships no artifacts, degrades cleanly.
func newDistributionContext() *DistributionContext {
	repository := distribution.NewRepository(distributionDownloadsDir)
	service := distribution.NewService(repository)
	handler := distribution.NewHandler(service)
	return &DistributionContext{
		Handler:    handler,
		Service:    service,
		Repository: repository,
	}
}
