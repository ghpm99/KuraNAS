package app

import (
	"nas-go/api/internal/api/v1/accesscontrol"
	"nas-go/api/internal/api/v1/aiproviders"
	"nas-go/api/internal/api/v1/clientidentity"
	"nas-go/api/internal/api/v1/email"
	"nas-go/api/internal/api/v1/health"
	"nas-go/api/internal/api/v1/image"
	"nas-go/api/internal/api/v1/music"
	"nas-go/api/internal/api/v1/vault"
	"nas-go/api/internal/config"
	"nas-go/api/internal/dav"
	"nas-go/api/internal/mcpserver"
	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/i18n"
	"net"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, context *AppContext) {

	registerAccessControlMiddleware(router, context)
	registerCorsRoutes(router, context)
	registerWebDAVRoutesBeforeGzip(router, context)
	registerMCPRoutesBeforeGzip(router, context)
	router.Use(newResponseCompressionMiddleware())
	registerSwaggerRoutes(router)
	routesV1 := router.Group("/api/v1")
	registerSystemMonitorMiddleware(routesV1, context)
	RegisterFilesRoutes(routesV1, context)
	RegisterDiaryRoutes(routesV1, context)
	RegisterMusicRoutes(routesV1, context)
	RegisterVideoRoutes(routesV1, context)
	RegisterAnalyticsRoutes(routesV1, context)
	RegisterJobsRoutes(routesV1, context)
	RegisterConfigRoutes(routesV1, context)
	RegisterUpdateRoutes(routesV1, context)
	RegisterSearchRoutes(routesV1, context)
	RegisterDocumentTextRoutes(routesV1, context)
	RegisterNotificationRoutes(routesV1, context)
	RegisterCapturesRoutes(routesV1, context)
	RegisterLibrariesRoutes(routesV1, context)
	RegisterAIProvidersRoutes(routesV1, context)
	RegisterOllamaRoutes(routesV1, context)
	RegisterAssistantRoutes(routesV1, context)
	RegisterWatchFoldersRoutes(routesV1, context)
	RegisterTakeoutRoutes(routesV1, context)
	RegisterDistributionRoutes(routesV1, context)
	RegisterIngestRoutes(routesV1, context)
	RegisterHealthRoutes(routesV1)
	RegisterAccessControlRoutes(routesV1, context)
	RegisterTrashRoutes(routesV1, context)
	RegisterBackupRoutes(routesV1, context)
	RegisterTieringRoutes(routesV1, context)
	RegisterAutoShutdownRoutes(routesV1, context)
	RegisterSystemMonitorRoutes(routesV1, context)
	RegisterVacuumRoutes(routesV1, context)
	RegisterStorageRootsRoutes(routesV1, context)
	RegisterStoragePathsRoutes(routesV1, context)
	RegisterIndexingRoutes(routesV1, context)
	RegisterEmailRoutes(routesV1, context)
	RegisterVaultRoutes(routesV1, context)
	registerReactRoutes(router)
}

// registerWebDAVRoutesBeforeGzip mounts the WebDAV tree under /dav when
// enabled (WEBDAV_ENABLED env, default off); with the flag off the route does
// not exist. It must run after the IP whitelist and before the gzip
// middleware: compressing PUT/PROPFIND bodies corrupts them for native clients.
func registerWebDAVRoutesBeforeGzip(router *gin.Engine, context *AppContext) {
	if !config.AppConfig.EnableWebDAV {
		return
	}

	var coldFiles dav.ColdFileCatalog
	if context != nil && context.DB != nil {
		coldFiles = dav.NewColdFileRepository(context.DB)
	}
	handler := gin.WrapH(dav.NewHandler(coldFiles, newWebDAVTrashMover(context)))
	for _, davPath := range []string{dav.Prefix + "/*path", dav.Prefix} {
		router.Any(davPath, handler)
		for _, webDAVMethod := range webDAVOnlyMethods {
			router.Handle(webDAVMethod, davPath, handler)
		}
	}
}

// registerMCPRoutesBeforeGzip mounts the MCP endpoint the Claude Code CLI calls
// during an AI run, before gzip: the Streamable HTTP transport must not be
// compressed or buffered.
func registerMCPRoutesBeforeGzip(router *gin.Engine, context *AppContext) {
	if context == nil || context.MCPRuns == nil {
		return
	}
	isProviderEnabled := func() bool { return isClaudeCLIProviderEnabled(context.AI) }
	mcpserver.NewHandler(context.MCPRuns, newMCPToolsetCatalog(searchFilesOf(context)), isProviderEnabled).RegisterRoutes(router)
}

type namedProviderLookup interface {
	Named(name string) ai.Provider
}

func isClaudeCLIProviderEnabled(aiService ai.ServiceInterface) bool {
	lookup, isLookup := aiService.(namedProviderLookup)
	if !isLookup {
		return false
	}
	return lookup.Named(string(aiproviders.ProviderClaudeCLI)) != nil
}

func newWebDAVTrashMover(context *AppContext) dav.TrashMover {
	if context == nil || context.Files == nil || context.Files.Service == nil || context.Trash == nil || context.Trash.Service == nil {
		return nil
	}
	return newDavTrashMover(context.Files.Service, context.Trash.Service)
}

var webDAVOnlyMethods = []string{"PROPFIND", "PROPPATCH", "MKCOL", "COPY", "MOVE", "LOCK", "UNLOCK"}

func RegisterIndexingRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Indexing == nil || context.Indexing.Handler == nil {
		return
	}

	router.POST("/indexing/reindex", context.Indexing.Handler.ReindexHandler)
	router.GET("/indexing/scan-status", context.Indexing.Handler.ScanStatusHandler)
	router.GET("/indexing/pending-stages", context.Indexing.Handler.PendingStagesHandler)
	router.POST("/files/update", context.Indexing.Handler.UpdateFilesHandler)
}

func RegisterStorageRootsRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.StorageRoots == nil || context.StorageRoots.Handler == nil {
		return
	}

	group := router.Group("/storage-roots")
	group.GET("", context.StorageRoots.Handler.GetStorageRootsHandler)
	group.POST("", context.StorageRoots.Handler.CreateStorageRootHandler)
	group.PUT("/:id", context.StorageRoots.Handler.UpdateStorageRootHandler)
	group.DELETE("/:id", context.StorageRoots.Handler.DeleteStorageRootHandler)
	group.GET("/:id/situation", context.StorageRoots.Handler.GetStorageRootSituationHandler)
	group.GET("/:id/indexed-items", context.StorageRoots.Handler.GetStorageRootIndexedItemsHandler)
	group.GET("/:id/volume-space", context.StorageRoots.Handler.GetStorageRootVolumeSpaceHandler)
}

func RegisterStoragePathsRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.StoragePaths == nil || context.StoragePaths.Handler == nil {
		return
	}

	router.POST("/storage-paths/check", context.StoragePaths.Handler.CheckPathHandler)
}

// RegisterEmailRoutes mounts the e-mail accounts feature. When the context is
// nil (no/invalid EMAIL_TOKEN_KEY) the routes still exist but every one of
// them answers an explicit i18n error — the feature refuses to run without
// encryption at rest.
func RegisterEmailRoutes(router *gin.RouterGroup, context *AppContext) {
	group := router.Group("/email")
	group.GET("/status", email.FeatureStatusHandler(resolveEmailFeatureStatus(context)))

	if context == nil || context.Email == nil || context.Email.Handler == nil {
		group.Any("/accounts", email.DisabledHandler)
		group.Any("/accounts/*rest", email.DisabledHandler)
		group.Any("/oauth/google/callback", email.DisabledHandler)
		group.Any("/messages", email.DisabledHandler)
		group.Any("/messages/*rest", email.DisabledHandler)
		group.Any("/settings/*rest", email.DisabledHandler)
		return
	}

	handler := context.Email.Handler
	group.GET("/accounts", handler.GetAccountsHandler)
	group.DELETE("/accounts/:id", handler.DeleteAccountHandler)
	group.PUT("/accounts/:id/sync-enabled", handler.UpdateSyncEnabledHandler)
	group.POST("/accounts/google/auth-url", handler.GoogleAuthURLHandler)
	group.GET("/oauth/google/callback", handler.GoogleCallbackHandler)
	group.POST("/accounts/microsoft/device-code", handler.MicrosoftDeviceCodeHandler)
	group.GET("/accounts/microsoft/device-code/status", handler.MicrosoftDeviceCodeStatusHandler)
	group.POST("/accounts/:id/sync", handler.SyncAccountHandler)
	group.GET("/messages", handler.GetMessagesHandler)
	group.GET("/messages/:id/summary", handler.GetMessageSummaryHandler)
	group.GET("/settings/provider", handler.GetProviderHandler)
	group.PUT("/settings/provider", handler.SetProviderHandler)
}

func RegisterVaultRoutes(router *gin.RouterGroup, context *AppContext) {
	group := router.Group("/vault")

	if context == nil || context.Vault == nil {
		group.Any("", vault.DisabledHandler)
		group.Any("/*rest", vault.DisabledHandler)
		return
	}

	context.Vault.Handler.RegisterRoutes(group)
}

func resolveEmailFeatureStatus(context *AppContext) email.FeatureStatusDto {
	return email.ResolveFeatureStatus(email.FeatureStatusConfig{
		IsEncryptionKeyUsable: context != nil && context.Email != nil,
		GoogleClientID:        config.AppConfig.EmailGoogleClientID,
		GoogleClientSecret:    config.AppConfig.EmailGoogleClientSecret,
		MicrosoftClientID:     config.AppConfig.EmailMSClientID,
	})
}

func RegisterTrashRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Trash == nil || context.Trash.Handler == nil {
		return
	}

	group := router.Group("/trash")
	group.GET("", context.Trash.Handler.GetTrashItemsHandler)
	group.GET("/summary", context.Trash.Handler.GetTrashSummaryHandler)
	group.POST("/restore", context.Trash.Handler.RestoreTrashItemsHandler)
	group.POST("/delete", context.Trash.Handler.DeleteTrashItemsHandler)
	group.POST("/:id/restore", context.Trash.Handler.RestoreTrashItemHandler)
	group.DELETE("/:id", context.Trash.Handler.DeleteTrashItemHandler)
	group.DELETE("", context.Trash.Handler.EmptyTrashHandler)
	group.GET("/retention", context.Trash.Handler.GetTrashRetentionHandler)
	group.PUT("/retention", context.Trash.Handler.UpdateTrashRetentionHandler)
}

func RegisterBackupRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Backup == nil || context.Backup.Handler == nil {
		return
	}

	group := router.Group("/backup")
	group.GET("/settings", context.Backup.Handler.GetSettingsHandler)
	group.PUT("/settings", context.Backup.Handler.UpdateSettingsHandler)
	group.GET("/status", context.Backup.Handler.GetStatusHandler)
	group.GET("/pending", context.Backup.Handler.GetPendingHandler)
	group.GET("/last-run-report", context.Backup.Handler.GetLastRunReportHandler)
	group.POST("/run", context.Backup.Handler.RunNowHandler)
}

func RegisterTieringRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Tiering == nil || context.Tiering.Handler == nil {
		return
	}

	group := router.Group("/tiering")
	group.GET("/settings", context.Tiering.Handler.GetSettingsHandler)
	group.PUT("/settings", context.Tiering.Handler.UpdateSettingsHandler)
	group.GET("/status", context.Tiering.Handler.GetStatusHandler)
	group.GET("/usage", context.Tiering.Handler.GetUsageHandler)
	group.GET("/last-run-report", context.Tiering.Handler.GetLastRunReportHandler)
	group.POST("/promote/:file_id", context.Tiering.Handler.PromoteFileHandler)
}

func RegisterAutoShutdownRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.AutoShutdown == nil || context.AutoShutdown.Handler == nil {
		return
	}

	group := router.Group("/auto-shutdown")
	group.GET("/settings", context.AutoShutdown.Handler.GetSettingsHandler)
	group.PUT("/settings", context.AutoShutdown.Handler.UpdateSettingsHandler)
	group.GET("/suggested-time", context.AutoShutdown.Handler.GetSuggestedTimeHandler)
	group.GET("/status", context.AutoShutdown.Handler.GetStatusHandler)
	group.POST("/cancel", context.AutoShutdown.Handler.CancelHandler)
	group.GET("/last-run", context.AutoShutdown.Handler.GetLastRunHandler)
}

func registerSystemMonitorMiddleware(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.SystemMonitor == nil {
		return
	}
	router.Use(context.SystemMonitor.Middleware())
}

func RegisterSystemMonitorRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.SystemMonitor == nil {
		return
	}

	handler := context.SystemMonitor.Handler
	group := router.Group("/system-monitor")
	group.GET("/status", handler.GetStatusHandler)
	group.GET("/summary", handler.GetSummaryHandler)
	group.GET("/incidents", handler.ListIncidentsHandler)
	group.GET("/incidents/:id", handler.GetIncidentHandler)
	group.GET("/incidents/:id/evidence", handler.ListEvidenceHandler)
}

func RegisterVacuumRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Vacuum == nil || context.Vacuum.Handler == nil {
		return
	}

	handler := context.Vacuum.Handler
	group := router.Group("/vacuum")
	group.GET("/settings", handler.GetSettingsHandler)
	group.PUT("/settings", handler.UpdateSettingsHandler)
	group.POST("/connection-test", handler.TestConnectionHandler)
	group.POST("/discovery", handler.DiscoverHandler)
	group.GET("/status", handler.GetStatusHandler)
	group.POST("/commands", handler.SendCommandHandler)
	group.POST("/remote-control", handler.SendRemoteControlHandler)
	group.GET("/preferences", handler.GetPreferencesHandler)
	group.PATCH("/preferences", handler.UpdatePreferencesHandler)
	group.GET("/consumables", handler.GetConsumablesHandler)
	group.POST("/consumables/:part/reset", handler.ResetConsumableHandler)
	group.GET("/totals", handler.GetTotalsHandler)
	group.GET("/cloud-settings", handler.GetCloudSettingsHandler)
	group.PUT("/cloud-settings", handler.UpdateCloudSettingsHandler)
	group.POST("/cloud-connection-test", handler.TestCloudConnectionHandler)
	group.GET("/map", handler.GetMapHandler)
	group.GET("/rooms", handler.GetRoomsHandler)
	group.PUT("/rooms/:id", handler.UpdateRoomHandler)
	group.GET("/path", handler.GetPathHandler)
	group.POST("/room-cleaning", handler.CleanRoomsHandler)
	group.POST("/spot-cleaning", handler.CleanSpotHandler)
}

// registerAccessControlMiddleware installs the IP whitelist in front of every
// route — API, assets, SPA and Swagger alike. It runs before CORS so a blocked
// origin gets its 403 straight away. Without an access-control service it
// still installs the middleware, failing closed: only loopback gets through.
func registerAccessControlMiddleware(router *gin.Engine, context *AppContext) {
	router.Use(accesscontrol.NewMiddleware(accessControlServiceOf(context)))
}

func accessControlServiceOf(context *AppContext) accesscontrol.ServiceInterface {
	if context == nil || context.AccessControl == nil || context.AccessControl.Service == nil {
		return nil
	}
	return context.AccessControl.Service
}

func RegisterAccessControlRoutes(router *gin.RouterGroup, context *AppContext) {
	webDAVStatusHandler := accesscontrol.NewWebDAVStatusHandler(config.AppConfig.EnableWebDAV, dav.Prefix+"/")
	router.GET("/access-control/webdav", webDAVStatusHandler.GetWebDAVStatusHandler)

	if context == nil || context.AccessControl == nil || context.AccessControl.Handler == nil {
		return
	}

	group := router.Group("/access-control")
	group.GET("/ips", context.AccessControl.Handler.GetAllowedIPsHandler)
	group.POST("/ips", context.AccessControl.Handler.CreateAllowedIPHandler)
	group.PUT("/ips/:id", context.AccessControl.Handler.UpdateAllowedIPHandler)
	group.DELETE("/ips/:id", context.AccessControl.Handler.DeleteAllowedIPHandler)
	group.GET("/client-ip", context.AccessControl.Handler.GetClientIPHandler)
}

func RegisterFilesRoutes(router *gin.RouterGroup, context *AppContext) {

	files := router.Group("/files")

	files.GET("/", context.Files.Handler.GetFilesHandler)
	files.GET("/tree", context.Files.Handler.GetFilesTreeHandler)
	files.GET("/search", context.Files.Handler.SearchFilesHandler)
	files.GET("/:id", context.Files.Handler.GetChildrenByIdHandler)
	files.GET("/starred", context.Files.Handler.GetStarredFilesHandler)
	files.GET("/starred/counts", context.Files.Handler.GetStarredCountsHandler)
	files.GET("/recent-files", context.Files.Handler.GetRecentlyAccessedFilesHandler)
	files.GET("/recently-changed", context.Files.Handler.GetRecentlyChangedFilesHandler)
	files.GET("/recent/:id", context.Files.Handler.GetRecentAccessByFileHandler)
	files.GET("/ancestors/:id", context.Files.Handler.GetFileAncestorsHandler)
	files.GET("/folder-stats/:id", context.Files.Handler.GetFolderStatsHandler)
	files.GET("/location/:id", context.Files.Handler.GetFileLocationHandler)
	files.GET("/by-disk-path", context.Files.Handler.GetFileByDiskPathHandler)
	files.GET("/path", context.Files.Handler.GetFilesByPathHandler)
	files.GET("/path/:path", context.Files.Handler.GetFilesByPathHandler)
	files.GET("/thumbnail/:id", context.Files.Handler.GetFileThumbnailHandler)
	files.GET("/blob/:id", context.Files.Handler.GetBlobFileHandler)
	files.GET("/download/:id", context.Files.Handler.DownloadFileHandler)
	files.GET("/download-zip", context.Files.Handler.DownloadZipHandler)
	files.GET("/download-zip/summary", context.Files.Handler.GetDownloadZipSummaryHandler)
	files.POST("/upload", context.Files.Handler.UploadFilesHandler)
	files.POST("/upload/init", context.Files.Handler.InitUploadHandler)
	files.POST("/upload/chunk", context.Files.Handler.UploadChunkHandler)
	files.POST("/upload/complete", context.Files.Handler.CompleteUploadHandler)
	files.GET("/upload/:upload_id", context.Files.Handler.GetUploadStatusHandler)
	files.DELETE("/upload/:upload_id", context.Files.Handler.CancelUploadHandler)
	files.POST("/folder", context.Files.Handler.CreateFolderHandler)
	files.POST("/move", context.Files.Handler.MoveFileHandler)
	files.POST("/copy", context.Files.Handler.CopyFileHandler)
	files.POST("/rename", context.Files.Handler.RenameFileHandler)
	files.DELETE("/path", context.Files.Handler.DeleteFileHandler)
	files.POST("/starred/:id", context.Files.Handler.StarreFileHandler)
	files.POST("/starred", context.Files.Handler.SetFilesStarredHandler)
	files.PUT("/starred/:id", context.Files.Handler.SetFileStarredHandler)
	files.GET("/total-space-used", context.Files.Handler.GetTotalSpaceUsedHandler)
	files.GET("/total-files", context.Files.Handler.GetTotalFilesHandler)
	files.GET("/total-directory", context.Files.Handler.GetTotalDirectoryHandler)
	files.GET("/report-size-by-format", context.Files.Handler.GetReportSizeByFormatHandler)
	files.GET("/top-files-by-size", context.Files.Handler.GetTopFilesBySizeHandler)
	files.GET("/duplicate-files", context.Files.Handler.GetDuplicateFilesHandler)
	if context.Image != nil {
		files.GET("/images", context.Image.Handler.GetImagesHandler)
		files.GET("/images/classification/pending-count", context.Image.Handler.GetPendingAIClassificationCountHandler)
		files.POST("/images/classification/backfill", context.Image.Handler.EnqueueClassificationBackfillHandler)
		if context.Image.SummaryHandler != nil {
			router.GET("/image/metadata/:file_id", context.Image.SummaryHandler.GetImageSummaryHandler)
		}
		if context.Image.LibraryHandler != nil {
			router.GET("/image/library", context.Image.LibraryHandler.ListLibraryImagesHandler)
			router.GET("/image/library/count", context.Image.LibraryHandler.CountLibraryImagesHandler)
			router.GET("/image/library/neighbors/:file_id", context.Image.LibraryHandler.ListLibraryNeighborsHandler)
			router.GET("/image/library/timeline", context.Image.LibraryHandler.ListLibraryTimelineHandler)
			router.GET("/image/library/facets/cameras", context.Image.LibraryHandler.ListLibraryCameraFacetsHandler)
			router.GET("/image/library/facets/formats", context.Image.LibraryHandler.ListLibraryFormatFacetsHandler)
			router.GET("/image/library/folders", context.Image.LibraryHandler.ListLibraryFoldersHandler)
		}
		if context.Image.AlbumHandler != nil {
			router.GET("/image/albums", context.Image.AlbumHandler.ListAlbumsHandler)
			router.POST("/image/albums", context.Image.AlbumHandler.CreateAlbumHandler)
			router.GET("/image/albums/:id", context.Image.AlbumHandler.GetAlbumHandler)
			router.PUT("/image/albums/:id", context.Image.AlbumHandler.UpdateAlbumHandler)
			router.DELETE("/image/albums/:id", context.Image.AlbumHandler.DeleteAlbumHandler)
			router.GET("/image/albums/:id/items", context.Image.AlbumHandler.ListAlbumItemsHandler)
			router.POST("/image/albums/:id/items", context.Image.AlbumHandler.AddAlbumItemsHandler)
			router.DELETE("/image/albums/:id/items", context.Image.AlbumHandler.RemoveAlbumItemsHandler)
		}
	}
}

func RegisterDiaryRoutes(router *gin.RouterGroup, context *AppContext) {

	diaryGroup := router.Group("/diary")

	diaryGroup.GET("/", context.Diary.Handler.GetDiaryHandler)
	diaryGroup.GET("/summary", context.Diary.Handler.GetSummaryHandler)
	diaryGroup.GET("/names", context.Diary.Handler.GetRecentActivityNamesHandler)
	diaryGroup.POST("/", context.Diary.Handler.CreateDiaryHandler)
	diaryGroup.PUT("/:id", context.Diary.Handler.UpdateDiaryHandler)
	diaryGroup.POST("/copy", context.Diary.Handler.DuplicateDiaryHandler)
	diaryGroup.POST("/stop", context.Diary.Handler.StopDiaryHandler)
	diaryGroup.DELETE("/:id", context.Diary.Handler.DeleteDiaryHandler)
}

func RegisterMusicRoutes(router *gin.RouterGroup, context *AppContext) {
	// Legacy file-browse routes for music — same paths as before, now served by music handler.
	// These must be registered on the /files group so the paths stay identical for all clients.
	filesGroup := router.Group("/files")
	filesGroup.GET("/music", context.Music.Handler.GetMusicHandler)
	filesGroup.GET("/stream/:id", context.Music.Handler.StreamAudioHandler)
	if context.Music.SummaryHandler != nil {
		router.GET("/music/metadata/:file_id", context.Music.SummaryHandler.GetAudioSummaryHandler)
	}
	musicBrowse := filesGroup.Group("/music")
	musicBrowse.GET("/artists", context.Music.Handler.GetMusicArtistsHandler)
	musicBrowse.GET("/artists/:name", context.Music.Handler.GetMusicByArtistHandler)
	musicBrowse.GET("/albums", context.Music.Handler.GetMusicAlbumsHandler)
	musicBrowse.GET("/albums/:name", context.Music.Handler.GetMusicByAlbumHandler)
	musicBrowse.GET("/genres", context.Music.Handler.GetMusicGenresHandler)
	musicBrowse.GET("/genres/:name", context.Music.Handler.GetMusicByGenreHandler)
	musicBrowse.GET("/folders", context.Music.Handler.GetMusicFoldersHandler)

	playlists := router.Group("/music/playlists")
	library := router.Group("/music/library")

	router.GET("/music/search", context.Music.Handler.SearchLibraryTracksHandler)

	playlists.GET("/", context.Music.Handler.GetPlaylistsHandler)
	playlists.POST("/", context.Music.Handler.CreatePlaylistHandler)
	playlists.POST("/rules/preview", context.Music.Handler.PreviewPlaylistRulesHandler)
	playlists.GET("/now-playing", context.Music.Handler.GetNowPlayingHandler)
	playlists.GET("/system", context.Music.Handler.GetAutomaticPlaylistsHandler)
	playlists.GET("/:id", context.Music.Handler.GetPlaylistByIDHandler)
	playlists.PUT("/:id", context.Music.Handler.UpdatePlaylistHandler)
	playlists.DELETE("/:id", context.Music.Handler.DeletePlaylistHandler)
	playlists.GET("/:id/tracks", context.Music.Handler.GetPlaylistTracksHandler)
	playlists.GET("/:id/queue", context.Music.Handler.GetPlaylistQueueHandler)
	playlists.POST("/:id/tracks", context.Music.Handler.AddPlaylistTrackHandler)
	playlists.DELETE("/:id/tracks/:fileId", context.Music.Handler.RemovePlaylistTrackHandler)
	playlists.PUT("/:id/tracks/reorder", context.Music.Handler.ReorderPlaylistTracksHandler)

	library.GET("", context.Music.Handler.GetLibraryTracksHandler)
	library.GET("/", context.Music.Handler.GetLibraryTracksHandler)
	library.GET("/tracks/:file_id", context.Music.Handler.GetLibraryTrackByIDHandler)
	library.GET("/home", context.Music.Handler.GetHomeCatalogHandler)
	library.GET("/most-played", context.Music.Handler.GetMostPlayedTracksHandler)
	library.GET("/recent-plays", context.Music.Handler.GetRecentlyPlayedTracksHandler)
	router.POST("/music/plays", context.Music.Handler.RecordPlayHandler)
	router.PUT("/music/tracks/metadata", context.Music.Handler.UpdateTracksMetadataHandler)
	router.PUT("/music/tracks/:file_id/metadata", context.Music.Handler.UpdateTrackMetadataHandler)
	library.PUT("/genres/:key", context.Music.Handler.RenameGenreHandler)
	library.GET("/artists", context.Music.Handler.GetLibraryArtistsHandler)
	library.GET("/artists/:key", context.Music.Handler.GetLibraryArtistSummaryHandler)
	library.GET("/artists/:key/albums", context.Music.Handler.GetLibraryAlbumsByArtistHandler)
	library.GET("/artists/:key/tracks", context.Music.Handler.GetLibraryTracksByArtistHandler)
	library.GET("/artists/:key/queue", context.Music.Handler.GetLibraryQueueByArtistHandler)
	library.GET("/albums", context.Music.Handler.GetLibraryAlbumsHandler)
	library.GET("/albums/:key", context.Music.Handler.GetLibraryAlbumSummaryHandler)
	library.GET("/albums/:key/tracks", context.Music.Handler.GetLibraryTracksByAlbumHandler)
	library.GET("/albums/:key/queue", context.Music.Handler.GetLibraryQueueByAlbumHandler)
	if context.Music.CoverHandler != nil {
		router.GET("/music/tracks/:file_id/cover", context.Music.CoverHandler.GetTrackCoverHandler)
		library.GET("/albums/:key/cover", context.Music.CoverHandler.GetAlbumCoverHandler)
	}
	if context.Music.TranscodeHandler != nil {
		router.GET("/music/tracks/:file_id/stream", context.Music.TranscodeHandler.StreamTranscodedTrackHandler)
	}
	library.GET("/genres", context.Music.Handler.GetLibraryGenresHandler)
	library.GET("/genres/:key", context.Music.Handler.GetLibraryGenreSummaryHandler)
	library.GET("/genres/:key/tracks", context.Music.Handler.GetLibraryTracksByGenreHandler)
	library.GET("/genres/:key/queue", context.Music.Handler.GetLibraryQueueByGenreHandler)
	library.GET("/folders", context.Music.Handler.GetLibraryFoldersHandler)
	library.GET("/folders/:key", context.Music.Handler.GetLibraryFolderSummaryHandler)
	library.GET("/folders/:key/tracks", context.Music.Handler.GetLibraryTracksByFolderHandler)
	library.GET("/folders/:key/queue", context.Music.Handler.GetLibraryQueueByFolderHandler)

	playerState := router.Group("/music/player-state")
	playerState.GET("/", context.Music.Handler.GetPlayerStateHandler)
	playerState.PUT("/", context.Music.Handler.UpdatePlayerStateHandler)
	playerState.POST("/", context.Music.Handler.UpdatePlayerStateHandler)
	playerState.GET("/queue", context.Music.Handler.GetPlayerQueueHandler)
	playerState.PUT("/queue", context.Music.Handler.ReplacePlayerQueueHandler)
	playerState.POST("/queue", context.Music.Handler.ReplacePlayerQueueHandler)
}

func RegisterConfigRoutes(router *gin.RouterGroup, context *AppContext) {
	configurations := router.Group("/configuration")

	configurations.GET("/translation", context.Configuration.Handler.GetTranslationJson)
	configurations.GET("/about", context.Configuration.Handler.GetAboutHandler)
	if context.Dependencies != nil && context.Dependencies.Handler != nil {
		configurations.GET("/dependencies", context.Dependencies.Handler.ListDependenciesHandler)
	}
	configurations.GET("/settings", context.Configuration.Handler.GetSettingsHandler)
	configurations.PUT("/settings", context.Configuration.Handler.UpdateSettingsHandler)

	env := configurations.Group("/env", loopbackOnlyMiddleware())
	env.GET("", context.Configuration.Handler.GetEnvConfigHandler)
	env.PUT("", context.Configuration.Handler.UpdateEnvConfigHandler)
	env.POST("/test-db", context.Configuration.Handler.TestEnvDatabaseHandler)
	env.POST("/test-path", context.Configuration.Handler.TestEnvPathHandler)
}

// loopbackOnlyMiddleware rejects any request whose TCP peer is not the loopback
// interface. It reads RemoteAddr directly (not X-Forwarded-For) so a forged
// header cannot grant access to the .env editor.
const loopbackOnlyRefusalReason = "loopback_only"

func loopbackOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
		if err != nil {
			host = c.Request.RemoteAddr
		}
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":  i18n.GetMessage("ERROR_ENV_LOOPBACK_ONLY"),
				"reason": loopbackOnlyRefusalReason,
			})
			return
		}
		c.Next()
	}
}

func RegisterVideoRoutes(router *gin.RouterGroup, context *AppContext) {
	// Browse/streaming endpoints moved from the files domain — paths unchanged
	// (/files/...) to preserve the HTTP contract; only the owner changed.
	filesGroup := router.Group("/files")
	filesGroup.GET("/videos", context.Video.Handler.GetVideosHandler)
	filesGroup.GET("/video-stream/:id", context.Video.Handler.StreamVideoHandler)
	if context.Video.SummaryHandler != nil {
		router.GET("/video/metadata/:file_id", context.Video.SummaryHandler.GetVideoSummaryHandler)
	}
	if context.Video.AudioTrackHandler != nil {
		router.GET("/video/metadata/:file_id/audio-tracks", context.Video.AudioTrackHandler.ListAudioTracksHandler)
	}
	if context.Video.RemuxStartHandler != nil {
		router.GET("/video/stream/:file_id/remux/start", context.Video.RemuxStartHandler.GetRemuxStartHandler)
	}
	if context.Video.RemuxHandler != nil {
		router.GET("/video/stream/:file_id/remux", context.Video.RemuxHandler.StreamRemuxedVideoHandler)
	}
	if context.Video.TranscodeHandler != nil {
		router.GET("/video/stream/:file_id/transcode", context.Video.TranscodeHandler.StreamTranscodedVideoHandler)
	}
	if context.Video.SubtitleHandler != nil {
		router.GET("/video/subtitles/:id", context.Video.SubtitleHandler.ListVideoSubtitlesHandler)
		router.GET("/video/subtitles/:id/vtt", context.Video.SubtitleHandler.GetSubtitleWebVttHandler)
		router.GET("/video/subtitles/:id/embedded/:stream_index/vtt", context.Video.SubtitleHandler.GetEmbeddedSubtitleWebVttHandler)
	}
	filesGroup.GET("/video-thumbnail/:id", context.Video.Handler.GetVideoThumbnailHandler)
	filesGroup.GET("/video-preview/:id", context.Video.Handler.GetVideoPreviewHandler)

	playback := router.Group("/video/playback")
	catalog := router.Group("/video/catalog")
	library := router.Group("/video/library")
	playlists := router.Group("/video/playlists")

	playback.POST("/start", context.Video.Handler.StartPlaybackHandler)
	playback.GET("/state", context.Video.Handler.GetPlaybackStateHandler)
	playback.PUT("/state", context.Video.Handler.UpdatePlaybackStateHandler)
	playback.POST("/state", context.Video.Handler.UpdatePlaybackStateHandler)
	playback.POST("/next", context.Video.Handler.NextVideoHandler)
	playback.POST("/previous", context.Video.Handler.PreviousVideoHandler)
	playback.POST("/behavior", context.Video.Handler.TrackBehaviorEventHandler)
	catalog.GET("/home", context.Video.Handler.GetHomeCatalogHandler)
	library.GET("/files", context.Video.Handler.ListLibraryVideosHandler)
	library.GET("/folders", context.Video.Handler.ListLibraryFoldersHandler)
	library.GET("/folders/videos", context.Video.Handler.ListLibraryFolderVideosHandler)
	library.GET("/movies", context.Video.Handler.ListLibraryMoviesHandler)
	router.GET("/video/movies/:file_id/poster", context.Video.Handler.GetMoviePosterHandler)
	router.GET("/video/continue", context.Video.Handler.GetContinueWatchingHandler)
	router.PUT("/video/progress/:file_id/watched", context.Video.Handler.SetVideoWatchedHandler)
	library.PUT("/files/:file_id/classification", context.Video.Handler.SetVideoClassificationHandler)
	library.PUT("/files/:file_id/episode", context.Video.Handler.SetVideoEpisodeHandler)

	playlists.GET("/", context.Video.Handler.GetPlaylistsHandler)
	playlists.GET("", context.Video.Handler.GetPlaylistsHandler)
	playlists.GET("/section/:section", context.Video.Handler.GetPlaylistsBySectionHandler)
	playlists.GET("/search", context.Video.Handler.SearchPlaylistsHandler)
	playlists.GET("/hidden", context.Video.Handler.GetHiddenPlaylistsHandler)
	playlists.GET("/memberships", context.Video.Handler.GetPlaylistMembershipsHandler)
	playlists.GET("/by-video/:file_id", context.Video.Handler.GetPlaylistsByVideoHandler)
	playlists.POST("", context.Video.Handler.CreateCustomPlaylistHandler)
	playlists.POST("/", context.Video.Handler.CreateCustomPlaylistHandler)
	playlists.DELETE("/:id", context.Video.Handler.DeleteCustomPlaylistHandler)
	playlists.POST("/rebuild", context.Video.Handler.RebuildPlaylistsHandler)
	playlists.GET("/unassigned", context.Video.Handler.GetUnassignedVideosHandler)
	playlists.PUT("/:id/reorder", context.Video.Handler.ReorderPlaylistHandler)
	playlists.GET("/:id", context.Video.Handler.GetPlaylistByIDHandler)
	playlists.GET("/:id/items", context.Video.Handler.GetPlaylistItemsPageHandler)
	playlists.GET("/:id/poster", context.Video.Handler.GetPlaylistPosterHandler)
	playlists.PUT("/:id", context.Video.Handler.UpdatePlaylistHandler)
	playlists.PUT("/:id/watched", context.Video.Handler.SetPlaylistWatchedHandler)
	playlists.PUT("/:id/hidden", context.Video.Handler.SetPlaylistHiddenHandler)
	playlists.POST("/:id/videos", context.Video.Handler.AddPlaylistVideoHandler)
	playlists.DELETE("/:id/videos/:videoId", context.Video.Handler.RemovePlaylistVideoHandler)
}

func RegisterUpdateRoutes(router *gin.RouterGroup, context *AppContext) {
	update := router.Group("/update")

	update.GET("/status", context.UpdateHandler.GetUpdateStatusHandler)
	update.POST("/apply", context.UpdateHandler.ApplyUpdateHandler)
}

func RegisterSearchRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Search == nil || context.Search.Handler == nil {
		return
	}

	search := router.Group("/search")
	search.GET("/global", context.Search.Handler.SearchGlobalHandler)
	search.GET("/global/ai", context.Search.Handler.SearchGlobalWithAIHandler)
}

func RegisterAnalyticsRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Analytics == nil || context.Analytics.Handler == nil {
		return
	}
	handler := context.Analytics.Handler
	analytics := router.Group("/analytics")
	analytics.GET("/storage", handler.GetStorageHandler)
	analytics.GET("/timeseries", handler.GetTimeSeriesHandler)
	analytics.GET("/types", handler.GetTypesHandler)
	analytics.GET("/extensions", handler.GetExtensionsHandler)
	analytics.GET("/recent-files", handler.GetRecentFilesHandler)
	analytics.GET("/top-folders", handler.GetTopFoldersHandler)
	analytics.GET("/hot-folders", handler.GetHotFoldersHandler)
	analytics.GET("/duplicates", handler.GetDuplicatesHandler)
	analytics.GET("/duplicates/groups", handler.GetDuplicateGroupsHandler)
	analytics.GET("/library", handler.GetLibraryHandler)
	analytics.GET("/processing", handler.GetProcessingHandler)
	analytics.GET("/processing/failures", handler.GetProcessingFailuresHandler)
	analytics.POST("/processing/retry-failed", handler.RetryFailedProcessingHandler)
	analytics.GET("/health", handler.GetHealthHandler)
	analytics.GET("/ai-usage", handler.GetAIUsageHandler)
	analytics.GET("/trash", handler.GetTrashHandler)
	analytics.GET("/insights", handler.GetInsightsHandler)
}

func RegisterJobsRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Jobs == nil || context.Jobs.Handler == nil {
		return
	}

	jobs := router.Group("/jobs")
	jobs.GET("/active-count", context.Jobs.Handler.GetActiveJobsCountHandler)
	jobs.GET("/:id", context.Jobs.Handler.GetJobByIDHandler)
	jobs.GET("", context.Jobs.Handler.ListJobsHandler)
	jobs.GET("/:id/steps", context.Jobs.Handler.GetStepsByJobIDHandler)
	jobs.POST("/:id/cancel", context.Jobs.Handler.CancelJobHandler)
	jobs.POST("/:id/retry", context.Jobs.Handler.RetryJobHandler)
}

func RegisterNotificationRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Notifications == nil || context.Notifications.Handler == nil {
		return
	}

	notifs := router.Group("/notifications")
	notifs.GET("", context.Notifications.Handler.ListNotificationsHandler)
	notifs.GET("/unread-count", context.Notifications.Handler.GetUnreadCountHandler)
	notifs.GET("/:id", context.Notifications.Handler.GetNotificationByIDHandler)
	notifs.PUT("/:id/read", context.Notifications.Handler.MarkAsReadHandler)
	notifs.PUT("/:id/unread", context.Notifications.Handler.MarkAsUnreadHandler)
	notifs.PUT("/read-all", context.Notifications.Handler.MarkAllAsReadHandler)
	notifs.DELETE("/read", context.Notifications.Handler.DeleteReadNotificationsHandler)
	notifs.DELETE("/:id", context.Notifications.Handler.DeleteNotificationHandler)
}

func RegisterCapturesRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Captures == nil || context.Captures.Handler == nil {
		return
	}

	capturesGroup := router.Group("/captures")
	capturesGroup.POST("/upload", context.Captures.Handler.UploadCaptureHandler)
	capturesGroup.POST("/upload/init", context.Captures.Handler.InitCaptureUploadHandler)
	capturesGroup.POST("/upload/chunk", context.Captures.Handler.UploadCaptureChunkHandler)
	capturesGroup.POST("/upload/complete", context.Captures.Handler.CompleteCaptureUploadHandler)
	capturesGroup.GET("", context.Captures.Handler.GetCapturesHandler)
	capturesGroup.GET("/platforms", context.Captures.Handler.GetCapturePlatformsHandler)
	capturesGroup.GET("/:id", context.Captures.Handler.GetCaptureByIDHandler)
	capturesGroup.DELETE("/:id", context.Captures.Handler.DeleteCaptureHandler)
	capturesGroup.POST("/:id/promote", context.Captures.Handler.RetryCapturePromotionHandler)
}

func RegisterLibrariesRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Libraries == nil || context.Libraries.Handler == nil {
		return
	}

	libraries := router.Group("/libraries")
	libraries.GET("", context.Libraries.Handler.GetLibrariesHandler)
	libraries.GET("/", context.Libraries.Handler.GetLibrariesHandler)
	libraries.PUT("/:category", context.Libraries.Handler.UpdateLibraryHandler)
	libraries.POST("/:category/check", context.Libraries.Handler.CheckLibraryPathHandler)
}

func RegisterAIProvidersRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.AIProviders == nil || context.AIProviders.Handler == nil {
		return
	}

	providers := router.Group("/ai/providers")
	providers.GET("", context.AIProviders.Handler.GetProvidersHandler)
	providers.GET("/", context.AIProviders.Handler.GetProvidersHandler)
	providers.PUT("/:name", context.AIProviders.Handler.UpdateProviderHandler)
	providers.POST("/claude_cli/test", context.AIProviders.Handler.TestClaudeCLIHandler)
	providers.GET("/claude_cli/status", context.AIProviders.Handler.GetClaudeCLIStatusHandler)
}

func RegisterOllamaRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Ollama == nil || context.Ollama.Handler == nil {
		return
	}

	ollamaGroup := router.Group("/ai/ollama")
	ollamaGroup.GET("/status", context.Ollama.Handler.GetStatusHandler)
	ollamaGroup.GET("/models", context.Ollama.Handler.ListModelsHandler)
	ollamaGroup.POST("/models/pull", context.Ollama.Handler.PullModelHandler)
	ollamaGroup.DELETE("/models/:name", context.Ollama.Handler.DeleteModelHandler)
}

func RegisterAssistantRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Assistant == nil || context.Assistant.Handler == nil {
		return
	}

	assistantGroup := router.Group("/assistant")
	assistantGroup.POST("/chat", context.Assistant.Handler.ChatHandler)
	assistantGroup.POST("/chat/stream", context.Assistant.Handler.ChatStreamHandler)
	assistantGroup.GET("/conversations", context.Assistant.Handler.ListConversationsHandler)
	assistantGroup.GET("/conversations/:id/messages", context.Assistant.Handler.GetMessagesHandler)
	assistantGroup.DELETE("/conversations/:id", context.Assistant.Handler.DeleteConversationHandler)
}

func RegisterWatchFoldersRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.WatchFolders == nil || context.WatchFolders.Handler == nil {
		return
	}

	watchFolders := router.Group("/watch-folders")
	watchFolders.GET("", context.WatchFolders.Handler.GetWatchFoldersHandler)
	watchFolders.GET("/", context.WatchFolders.Handler.GetWatchFoldersHandler)
	watchFolders.POST("", context.WatchFolders.Handler.CreateWatchFolderHandler)
	watchFolders.POST("/", context.WatchFolders.Handler.CreateWatchFolderHandler)
	watchFolders.PUT("/:id", context.WatchFolders.Handler.UpdateWatchFolderHandler)
	watchFolders.DELETE("/:id", context.WatchFolders.Handler.DeleteWatchFolderHandler)
}

func RegisterTakeoutRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Takeout == nil || context.Takeout.Handler == nil {
		return
	}

	takeoutRoutes := router.Group("/takeout")
	takeoutRoutes.POST("/upload/init", context.Takeout.Handler.InitUploadHandler)
	takeoutRoutes.POST("/upload/chunk", context.Takeout.Handler.UploadChunkHandler)
	takeoutRoutes.POST("/upload/complete", context.Takeout.Handler.CompleteUploadHandler)
	takeoutRoutes.GET("/upload/:upload_id", context.Takeout.Handler.GetUploadStatusHandler)
	takeoutRoutes.GET("/imports", context.Takeout.Handler.ListImportsHandler)
	takeoutRoutes.GET("/imports/:id", context.Takeout.Handler.GetImportHandler)
	takeoutRoutes.DELETE("/upload/:upload_id", context.Takeout.Handler.CancelUploadHandler)
}

func RegisterDistributionRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Distribution == nil || context.Distribution.Handler == nil {
		return
	}

	downloads := router.Group("/downloads")
	downloads.GET("", context.Distribution.Handler.GetDownloadsHandler)
	downloads.GET("/", context.Distribution.Handler.GetDownloadsHandler)
	downloads.GET("/:id", context.Distribution.Handler.DownloadFileHandler)
}

// RegisterIngestRoutes mounts the server-side media-fetch feature: pull a URL
// with yt-dlp into a watched library root. Mounted under /ingest because
// /downloads is owned by the distribution feature (pre-built client apps).
func RegisterIngestRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.Ingest == nil || context.Ingest.Handler == nil {
		return
	}

	group := router.Group("/ingest")
	group.POST("/fetch", context.Ingest.Handler.FetchHandler)
	group.GET("/targets", context.Ingest.Handler.GetTargetsHandler)
	group.GET("/presets", context.Ingest.Handler.GetPresetsHandler)

	if context.Ingest.DownloadsHandler != nil {
		group.GET("/downloads", context.Ingest.DownloadsHandler.ListDownloadsHandler)
		group.GET("/downloads/:id", context.Ingest.DownloadsHandler.GetDownloadHandler)
		group.POST("/downloads/:id/retry", context.Ingest.DownloadsHandler.RetryDownloadHandler)
	}

	if context.Ingest.YtDlpHandler != nil {
		group.GET("/ytdlp/status", context.Ingest.YtDlpHandler.GetStatusHandler)
		group.POST("/ytdlp/update", context.Ingest.YtDlpHandler.UpdateHandler)
	}
}

func RegisterHealthRoutes(router *gin.RouterGroup) {
	healthHandler := health.NewHandler()
	router.GET("/health", healthHandler.GetHealthHandler)
}

func registerReactRoutes(router *gin.Engine) {
	router.Group("/assets", cacheControlMiddleware("public, max-age=31536000, immutable")).
		Static("/", "./dist/assets")

	router.NoRoute(func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		c.File("./dist/index.html")
	})
}

func cacheControlMiddleware(value string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", value)
		c.Next()
	}
}

func registerCorsRoutes(router *gin.Engine, context *AppContext) {
	// CORS is intentionally wide open. It is not an access-control barrier here:
	// the IP whitelist (registered before this middleware) and the closed network
	// are what protect the server. CORS only governs whether a browser lets JS
	// from another origin read responses — so allowing any origin simply lets any
	// future frontend talk to the API without re-touching this config. There is no
	// cookie/session auth, so AllowCredentials stays off (it is also invalid to
	// combine with a "*" origin).
	router.Use(cors.New(cors.Config{
		AllowOrigins:  []string{"*"},
		AllowMethods:  []string{"GET", "HEAD", "PUT", "POST", "PATCH", "DELETE"},
		AllowHeaders:  []string{"Origin", "Content-Type", "Range", clientidentity.Header, vault.SessionHeader},
		ExposeHeaders: []string{"Content-Length", "Content-Range", vault.SessionExpiresAtHeader},
		MaxAge:        12 * time.Hour,
	}))
}

func RegisterDocumentTextRoutes(router *gin.RouterGroup, context *AppContext) {
	if context == nil || context.DocumentText == nil || context.DocumentText.Handler == nil {
		return
	}

	documents := router.Group("/documents")
	documents.GET("", context.DocumentText.Handler.ListDocumentsHandler)
	documents.GET("/count", context.DocumentText.Handler.CountDocumentsHandler)
	documents.GET("/search", context.DocumentText.Handler.SearchDocumentsHandler)
	documents.GET("/search/count", context.DocumentText.Handler.CountSearchDocumentsHandler)
	documents.GET("/:file_id/index-state", context.DocumentText.Handler.GetIndexStateHandler)
	documents.GET("/:file_id/text", context.DocumentText.Handler.GetDocumentTextHandler)
	documents.POST("/:file_id/reindex", context.DocumentText.Handler.ReindexDocumentHandler)
}

func newMCPToolsetCatalog(searchFiles mcpserver.FileSearchFunc) mcpserver.ToolsetCatalog {
	return mcpserver.NewToolsetCatalog(
		mcpserver.NewAssistantToolset(ai.FunctionAssistantChat, searchFiles),
		mcpserver.NewAssistantToolset(ai.FunctionAssistantAgent, searchFiles),
		mcpserver.NewTaskToolset(ai.FunctionMusicArtistClusters, music.ValidateArtistClustersResult),
		mcpserver.NewTaskToolset(ai.FunctionImageClassification, image.ValidateClassificationResult),
	)
}
