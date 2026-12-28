package migrations

import (
	"database/sql"
	_ "embed"
)

//go:embed queries/0001_create_home_file_table.sql
var CreateHomeFileTableQuery string

//go:embed queries/0002_add_file_starred_column.sql
var CreateFileStarredColumnQuery string

//go:embed queries/0003_create_recent_file_table.sql
var CreateRecentFileTableQuery string

//go:embed queries/0004_create_home_file_index.sql
var CreateHomeFileIndex4Query string

//go:embed queries/0005_create_home_file_index.sql
var CreateHomeFileIndex5Query string

//go:embed queries/0006_create_home_file_index.sql
var CreateHomeFileIndex6Query string

//go:embed queries/0007_create_home_file_index.sql
var CreateHomeFileIndex7Query string

//go:embed queries/0008_create_image_metadata_table.sql
var CreateImageMetadataTableQuery string

//go:embed queries/0009_create_audio_metadata_table.sql
var CreateAudioMetadataTableQuery string

//go:embed queries/0010_create_video_metadata_table.sql
var CreateVideoMetadataTableQuery string

//go:embed queries/0001_create_diary_table.sql
var CreateDiaryTableQuery string

//go:embed queries/0001_create_log_table.sql
var CreateLogTableQuery string

//go:embed queries/0011_create_playlist_table.sql
var CreatePlaylistTableQuery string

//go:embed queries/0012_create_playlist_track_table.sql
var CreatePlaylistTrackTableQuery string

//go:embed queries/0013_create_player_state_table.sql
var CreatePlayerStateTableQuery string

//go:embed queries/0030_create_music_artist_clusters_table.sql
var CreateMusicArtistClustersTableQuery string

//go:embed queries/0014_create_video_playback_tables.sql
var CreateVideoPlaybackTablesQuery string

//go:embed queries/0015_extend_video_playlist_for_smart_grouping.sql
var ExtendVideoPlaylistForSmartGroupingQuery string

//go:embed queries/0016_create_worker_job_tables.sql
var CreateWorkerJobTablesQuery string

//go:embed queries/0017_create_video_behavior_event_table.sql
var CreateVideoBehaviorEventTableQuery string

//go:embed queries/0018_update_video_playlist_type_check.sql
var UpdateVideoPlaylistTypeCheckQuery string

//go:embed queries/0019_add_image_classification_columns.sql
var AddImageClassificationColumnsQuery string

//go:embed queries/0020_create_app_settings_table.sql
var CreateAppSettingsTableQuery string

//go:embed queries/0021_create_notifications_table.sql
var CreateNotificationsTableQuery string

//go:embed queries/0022_create_system_event_log_table.sql
var CreateSystemEventLogTableQuery string

//go:embed queries/0023_create_captures_table.sql
var CreateCapturesTableQuery string

//go:embed queries/0024_create_libraries_table.sql
var CreateLibrariesTableQuery string

//go:embed queries/0025_create_ai_providers_table.sql
var CreateAIProvidersTableQuery string

//go:embed queries/0026_create_watch_folders_table.sql
var CreateWatchFoldersTableQuery string

//go:embed queries/0027_worker_step_timeout_tracking.sql
var WorkerStepTimeoutTrackingQuery string

//go:embed queries/0028_dedupe_pending_jobs_idempotency.sql
var DedupePendingJobsIdempotencyQuery string

//go:embed queries/0029_add_image_suggested_name.sql
var AddImageSuggestedNameQuery string

//go:embed queries/0031_create_assistant_tables.sql
var CreateAssistantTablesQuery string

//go:embed queries/0032_extend_system_event_type_check.sql
var ExtendSystemEventTypeCheckQuery string

//go:embed queries/0033_extend_system_event_type_check_ollama.sql
var ExtendSystemEventTypeCheckOllamaQuery string

//go:embed queries/0034_create_allowed_ip_table.sql
var CreateAllowedIPTableQuery string

//go:embed queries/0035_create_home_file_path_prefix_index.sql
var CreateHomeFilePathPrefixIndexQuery string

//go:embed queries/0036_create_trash_item_table.sql
var CreateTrashItemTableQuery string

//go:embed queries/0037_create_storage_root_table.sql
var CreateStorageRootTableQuery string

//go:embed queries/0038_create_email_account_table.sql
var CreateEmailAccountTableQuery string

//go:embed queries/0039_add_file_physical_path_column.sql
var AddFilePhysicalPathColumnQuery string

//go:embed queries/0040_create_email_message_table.sql
var CreateEmailMessageTableQuery string

//go:embed queries/0041_create_email_analysis_table.sql
var CreateEmailAnalysisTableQuery string

//go:embed queries/0042_add_capture_episode_key.sql
var AddCaptureEpisodeKeyQuery string

//go:embed queries/0043_expand_captures_table.sql
var ExpandCapturesTableQuery string

//go:embed queries/0044_add_image_ai_classified_at.sql
var AddImageAIClassifiedAtQuery string

//go:embed queries/0045_create_home_file_children_sort_indexes.sql
var CreateHomeFileChildrenSortIndexesQuery string

//go:embed queries/0046_create_starred_and_recent_access_indexes.sql
var CreateStarredAndRecentAccessIndexesQuery string

//go:embed queries/0047_create_home_file_physical_path_index.sql
var CreateHomeFilePhysicalPathIndexQuery string

//go:embed queries/0048_create_home_file_name_trigram_index.sql
var CreateHomeFileNameTrigramIndexQuery string

//go:embed queries/0049_lowercase_home_file_format.sql
var LowercaseHomeFileFormatQuery string

//go:embed queries/0050_add_image_taken_at.sql
var AddImageTakenAtQuery string

//go:embed queries/0051_create_image_library_indexes.sql
var CreateImageLibraryIndexesQuery string

//go:embed queries/0052_create_image_album_tables.sql
var CreateImageAlbumTablesQuery string

//go:embed queries/0053_add_image_ai_content_search.sql
var AddImageAIContentSearchQuery string

//go:embed queries/0054_create_audio_metadata_search_trigram_indexes.sql
var CreateAudioMetadataSearchTrigramIndexesQuery string

//go:embed queries/0055_create_audio_metadata_title_trigram_index.sql
var CreateAudioMetadataTitleTrigramIndexQuery string

//go:embed queries/0056_create_search_fold_function_and_indexes.sql
var CreateSearchFoldFunctionAndIndexesQuery string

//go:embed queries/0057_create_document_text_table.sql
var CreateDocumentTextTableQuery string

//go:embed queries/0058_add_audio_metadata_disc_track_numbers.sql
var AddAudioMetadataDiscTrackNumbersQuery string

//go:embed queries/0059_add_audio_metadata_catalog_keys.sql
var AddAudioMetadataCatalogKeysQuery string

//go:embed queries/0060_create_player_queue_table.sql
var CreatePlayerQueueTableQuery string

//go:embed queries/0061_create_music_play_event_table.sql
var CreateMusicPlayEventTableQuery string

//go:embed queries/0062_add_audio_metadata_album_grouping.sql
var AddAudioMetadataAlbumGroupingQuery string

//go:embed queries/0063_create_video_watch_progress_table.sql
var CreateVideoWatchProgressTableQuery string

//go:embed queries/0064_add_video_metadata_classification.sql
var AddVideoMetadataClassificationQuery string

//go:embed queries/0065_defer_video_playlist_item_order_unique.sql
var DeferVideoPlaylistItemOrderUniqueQuery string

//go:embed queries/0066_create_home_file_parent_path_fold_trigram_index.sql
var CreateHomeFileParentPathFoldTrigramIndexQuery string

//go:embed queries/0067_add_video_playlist_name_key.sql
var AddVideoPlaylistNameKeyQuery string

//go:embed queries/0068_backfill_video_playlist_name_key.sql
var BackfillVideoPlaylistNameKeyQuery string

//go:embed queries/0069_add_home_file_starred_at.sql
var AddHomeFileStarredAtQuery string

//go:embed queries/0070_cascade_file_dependents_on_file_delete.sql
var CascadeFileDependentsOnFileDeleteQuery string

//go:embed queries/0071_add_trash_item_is_directory.sql
var AddTrashItemIsDirectoryQuery string

//go:embed queries/0072_create_takeout_import_table.sql
var CreateTakeoutImportTableQuery string

//go:embed queries/0073_create_audio_metadata_override.sql
var CreateAudioMetadataOverrideQuery string

//go:embed queries/0074_add_audio_metadata_catalog_keys_version.sql
var AddAudioMetadataCatalogKeysVersionQuery string

//go:embed queries/0075_create_takeout_photo_sidecar.sql
var CreateTakeoutPhotoSidecarQuery string

//go:embed queries/0076_add_playlist_rules.sql
var AddPlaylistRulesQuery string

//go:embed queries/0077_create_video_manual_override.sql
var CreateVideoManualOverrideQuery string

//go:embed queries/0078_add_document_text_index_state.sql
var AddDocumentTextIndexStateQuery string

//go:embed queries/0079_add_capture_failure_reason.sql
var AddCaptureFailureReasonQuery string

//go:embed queries/0080_create_ingest_download_table.sql
var CreateIngestDownloadTableQuery string

//go:embed queries/0081_create_ai_usage_call_table.sql
var CreateAIUsageCallTableQuery string

//go:embed queries/0082_add_notification_target.sql
var AddNotificationTargetQuery string

//go:embed queries/0083_create_notifications_created_at_id_index.sql
var CreateNotificationsCreatedAtIdIndexQuery string

//go:embed queries/0084_add_assistant_message_status.sql
var AddAssistantMessageStatusQuery string

//go:embed queries/0085_create_disabled_storage_root_prefix_view.sql
var CreateDisabledStorageRootPrefixViewQuery string

//go:embed queries/0086_create_storage_run_report_table.sql
var CreateStorageRunReportTableQuery string

//go:embed queries/0087_add_watch_folder_imported_count.sql
var AddWatchFolderImportedCountQuery string

//go:embed queries/0088_dedupe_home_file_active_path_and_create_unique_index.sql
var DedupeHomeFileActivePathAndCreateUniqueIndexQuery string

//go:embed queries/0089_add_player_state_is_playing.sql
var AddPlayerStateIsPlayingQuery string

//go:embed queries/0090_extend_system_event_type_check_machine_shutdown.sql
var ExtendSystemEventTypeCheckMachineShutdownQuery string

//go:embed queries/0091_create_home_file_recently_changed_index.sql
var CreateHomeFileRecentlyChangedIndexQuery string

//go:embed queries/0092_create_vault_tables.sql
var CreateVaultTablesQuery string

//go:embed queries/0093_add_claude_cli_ai_provider.sql
var AddClaudeCLIAIProviderQuery string

//go:embed queries/0094_add_assistant_conversation_provider_session.sql
var AddAssistantConversationProviderSessionQuery string

//go:embed queries/0095_create_auto_shutdown_run_table.sql
var CreateAutoShutdownRunTableQuery string

//go:embed queries/0097_create_system_monitor_tables.sql
var CreateSystemMonitorTablesQuery string

func defaultMigrationFunc(query string) func(tx *sql.Tx) error {
	return func(tx *sql.Tx) error {
		_, err := tx.Exec(query)
		return err
	}
}

func fileMigrationList() {
	addMigration("0001_create_home_file_table",
		defaultMigrationFunc(CreateHomeFileTableQuery))

	addMigration("0002_add_file_starred_column",
		defaultMigrationFunc(CreateFileStarredColumnQuery))

	addMigration("0003_create_recent_file_table",
		defaultMigrationFunc(CreateRecentFileTableQuery))

	addMigration("0004_create_home_file_index_4",
		defaultMigrationFunc(CreateHomeFileIndex4Query))

	addMigration("0005_create_home_file_index_5",
		defaultMigrationFunc(CreateHomeFileIndex5Query))

	addMigration("0006_create_home_file_index_6",
		defaultMigrationFunc(CreateHomeFileIndex6Query))

	addMigration("0007_create_home_file_index_7",
		defaultMigrationFunc(CreateHomeFileIndex7Query))

	addMigration("0008_create_image_metadata_table",
		defaultMigrationFunc(CreateImageMetadataTableQuery))

	addMigration("0009_create_audio_metadata_table",
		defaultMigrationFunc(CreateAudioMetadataTableQuery))

	addMigration("0010_create_video_metadata_table",
		defaultMigrationFunc(CreateVideoMetadataTableQuery))

	addMigration("0019_add_image_classification_columns",
		defaultMigrationFunc(AddImageClassificationColumnsQuery))

	addMigration("0029_add_image_suggested_name",
		defaultMigrationFunc(AddImageSuggestedNameQuery))

	addMigration("0044_add_image_ai_classified_at",
		defaultMigrationFunc(AddImageAIClassifiedAtQuery))

	addMigration("0035_create_home_file_path_prefix_index",
		defaultMigrationFunc(CreateHomeFilePathPrefixIndexQuery))

	addMigration("0039_add_file_physical_path_column",
		defaultMigrationFunc(AddFilePhysicalPathColumnQuery))

	addMigration("0045_create_home_file_children_sort_indexes",
		defaultMigrationFunc(CreateHomeFileChildrenSortIndexesQuery))

	addMigration("0046_create_starred_and_recent_access_indexes",
		defaultMigrationFunc(CreateStarredAndRecentAccessIndexesQuery))

	addMigration("0047_create_home_file_physical_path_index",
		defaultMigrationFunc(CreateHomeFilePhysicalPathIndexQuery))

	addMigration("0091_create_home_file_recently_changed_index",
		defaultMigrationFunc(CreateHomeFileRecentlyChangedIndexQuery))

	addMigration("0048_create_home_file_name_trigram_index",
		defaultMigrationFunc(CreateHomeFileNameTrigramIndexQuery))

	addMigration("0049_lowercase_home_file_format",
		defaultMigrationFunc(LowercaseHomeFileFormatQuery))

	addMigration("0050_add_image_taken_at",
		defaultMigrationFunc(AddImageTakenAtQuery))

	addMigration("0051_create_image_library_indexes",
		defaultMigrationFunc(CreateImageLibraryIndexesQuery))

	addMigration("0052_create_image_album_tables",
		defaultMigrationFunc(CreateImageAlbumTablesQuery))

	addMigration("0053_add_image_ai_content_search",
		defaultMigrationFunc(AddImageAIContentSearchQuery))

	addMigration("0054_create_audio_metadata_search_trigram_indexes",
		defaultMigrationFunc(CreateAudioMetadataSearchTrigramIndexesQuery))

	addMigration("0055_create_audio_metadata_title_trigram_index",
		defaultMigrationFunc(CreateAudioMetadataTitleTrigramIndexQuery))

	addMigration("0056_create_search_fold_function_and_indexes",
		defaultMigrationFunc(CreateSearchFoldFunctionAndIndexesQuery))

	addMigrationRequiring("0057_create_document_text_table",
		[]string{"0001_create_home_file_table", "0056_create_search_fold_function_and_indexes"},
		defaultMigrationFunc(CreateDocumentTextTableQuery))

	addMigrationRequiring("0058_add_audio_metadata_disc_track_numbers",
		[]string{"0009_create_audio_metadata_table"},
		defaultMigrationFunc(AddAudioMetadataDiscTrackNumbersQuery))

	addMigrationRequiring("0059_add_audio_metadata_catalog_keys",
		[]string{"0058_add_audio_metadata_disc_track_numbers", "0001_create_home_file_table"},
		defaultMigrationFunc(AddAudioMetadataCatalogKeysQuery))

	addMigrationRequiring("0060_create_player_queue_table",
		[]string{"0013_create_player_state_table", "0001_create_home_file_table"},
		defaultMigrationFunc(CreatePlayerQueueTableQuery))

	addMigrationRequiring("0061_create_music_play_event_table",
		[]string{"0001_create_home_file_table"},
		defaultMigrationFunc(CreateMusicPlayEventTableQuery))

	addMigrationRequiring("0062_add_audio_metadata_album_grouping",
		[]string{"0059_add_audio_metadata_catalog_keys"},
		defaultMigrationFunc(AddAudioMetadataAlbumGroupingQuery))

	addMigrationRequiring("0063_create_video_watch_progress_table",
		[]string{"0001_create_home_file_table"},
		defaultMigrationFunc(CreateVideoWatchProgressTableQuery))

	addMigrationRequiring("0064_add_video_metadata_classification",
		[]string{"0010_create_video_metadata_table"},
		defaultMigrationFunc(AddVideoMetadataClassificationQuery))

	addMigrationRequiring("0065_defer_video_playlist_item_order_unique",
		[]string{"0014_create_video_playback_tables"},
		defaultMigrationFunc(DeferVideoPlaylistItemOrderUniqueQuery))

	addMigrationRequiring("0066_create_home_file_parent_path_fold_trigram_index",
		[]string{"0001_create_home_file_table", "0056_create_search_fold_function_and_indexes"},
		defaultMigrationFunc(CreateHomeFileParentPathFoldTrigramIndexQuery))

	addMigrationRequiring("0067_add_video_playlist_name_key",
		[]string{"0015_extend_video_playlist_for_smart_grouping"},
		defaultMigrationFunc(AddVideoPlaylistNameKeyQuery))

	addMigrationRequiring("0068_backfill_video_playlist_name_key",
		[]string{"0067_add_video_playlist_name_key"},
		defaultMigrationFunc(BackfillVideoPlaylistNameKeyQuery))

	addMigrationRequiring("0069_add_home_file_starred_at",
		[]string{"0002_add_file_starred_column"},
		defaultMigrationFunc(AddHomeFileStarredAtQuery))

	addMigrationRequiring("0070_cascade_file_dependents_on_file_delete",
		[]string{
			"0003_create_recent_file_table",
			"0008_create_image_metadata_table",
			"0009_create_audio_metadata_table",
			"0010_create_video_metadata_table",
		},
		defaultMigrationFunc(CascadeFileDependentsOnFileDeleteQuery))

	addMigrationRequiring("0088_dedupe_home_file_active_path_and_create_unique_index",
		[]string{
			"0003_create_recent_file_table",
			"0008_create_image_metadata_table",
			"0009_create_audio_metadata_table",
			"0010_create_video_metadata_table",
			"0012_create_playlist_track_table",
			"0013_create_player_state_table",
			"0014_create_video_playback_tables",
			"0015_extend_video_playlist_for_smart_grouping",
			"0017_create_video_behavior_event_table",
			"0023_create_captures_table",
			"0052_create_image_album_tables",
			"0057_create_document_text_table",
			"0060_create_player_queue_table",
			"0061_create_music_play_event_table",
			"0063_create_video_watch_progress_table",
			"0073_create_audio_metadata_override",
			"0076_add_playlist_rules",
			"0077_create_video_manual_override",
		},
		defaultMigrationFunc(DedupeHomeFileActivePathAndCreateUniqueIndexQuery))
}

func diaryMigrationList() {
	addMigration("0001_create_diary_table",
		defaultMigrationFunc(CreateDiaryTableQuery))
}

func logMigrationList() {
	addMigration("0001_create_log_table",
		defaultMigrationFunc(CreateLogTableQuery))
}

func musicMigrationList() {
	addMigration("0011_create_playlist_table",
		defaultMigrationFunc(CreatePlaylistTableQuery))

	addMigration("0012_create_playlist_track_table",
		defaultMigrationFunc(CreatePlaylistTrackTableQuery))

	addMigration("0013_create_player_state_table",
		defaultMigrationFunc(CreatePlayerStateTableQuery))

	addMigration("0030_create_music_artist_clusters_table",
		defaultMigrationFunc(CreateMusicArtistClustersTableQuery))

	addMigrationRequiring("0073_create_audio_metadata_override",
		[]string{
			"0001_create_home_file_table",
			"0056_create_search_fold_function_and_indexes",
			"0062_add_audio_metadata_album_grouping",
		},
		defaultMigrationFunc(CreateAudioMetadataOverrideQuery))

	addMigrationRequiring("0074_add_audio_metadata_catalog_keys_version",
		[]string{"0073_create_audio_metadata_override"},
		defaultMigrationFunc(AddAudioMetadataCatalogKeysVersionQuery))

	addMigrationRequiring("0076_add_playlist_rules",
		[]string{
			"0001_create_home_file_table",
			"0011_create_playlist_table",
			"0030_create_music_artist_clusters_table",
		},
		defaultMigrationFunc(AddPlaylistRulesQuery))

	addMigrationRequiring("0077_create_video_manual_override",
		[]string{
			"0001_create_home_file_table",
			"0014_create_video_playback_tables",
		},
		defaultMigrationFunc(CreateVideoManualOverrideQuery))

	addMigrationRequiring("0078_add_document_text_index_state",
		[]string{"0057_create_document_text_table"},
		defaultMigrationFunc(AddDocumentTextIndexStateQuery))

	addMigrationRequiring("0089_add_player_state_is_playing",
		[]string{"0013_create_player_state_table"},
		defaultMigrationFunc(AddPlayerStateIsPlayingQuery))
}

func videoMigrationList() {
	addMigration("0014_create_video_playback_tables",
		defaultMigrationFunc(CreateVideoPlaybackTablesQuery))

	addMigration("0015_extend_video_playlist_for_smart_grouping",
		defaultMigrationFunc(ExtendVideoPlaylistForSmartGroupingQuery))

	addMigration("0017_create_video_behavior_event_table",
		defaultMigrationFunc(CreateVideoBehaviorEventTableQuery))

	addMigration("0018_update_video_playlist_type_check",
		defaultMigrationFunc(UpdateVideoPlaylistTypeCheckQuery))
}

func workerMigrationList() {
	addMigration("0016_create_worker_job_tables",
		defaultMigrationFunc(CreateWorkerJobTablesQuery))

	addMigration("0027_worker_step_timeout_tracking",
		defaultMigrationFunc(WorkerStepTimeoutTrackingQuery))

	addMigration("0028_dedupe_pending_jobs_idempotency",
		defaultMigrationFunc(DedupePendingJobsIdempotencyQuery))

	addMigrationRequiring("0086_create_storage_run_report_table",
		[]string{"0016_create_worker_job_tables"},
		defaultMigrationFunc(CreateStorageRunReportTableQuery))
}

func configurationMigrationList() {
	addMigration("0020_create_app_settings_table",
		defaultMigrationFunc(CreateAppSettingsTableQuery))
}

func notificationsMigrationList() {
	addMigration("0021_create_notifications_table",
		defaultMigrationFunc(CreateNotificationsTableQuery))

	addMigrationRequiring("0082_add_notification_target",
		[]string{"0021_create_notifications_table"},
		defaultMigrationFunc(AddNotificationTargetQuery))

	addMigrationRequiring("0083_create_notifications_created_at_id_index",
		[]string{"0021_create_notifications_table"},
		defaultMigrationFunc(CreateNotificationsCreatedAtIdIndexQuery))
}

func systemEventMigrationList() {
	addMigration("0022_create_system_event_log_table",
		defaultMigrationFunc(CreateSystemEventLogTableQuery))

	addMigration("0032_extend_system_event_type_check",
		defaultMigrationFunc(ExtendSystemEventTypeCheckQuery))

	addMigration("0033_extend_system_event_type_check_ollama",
		defaultMigrationFunc(ExtendSystemEventTypeCheckOllamaQuery))

	addMigrationRequiring("0090_extend_system_event_type_check_machine_shutdown",
		[]string{"0033_extend_system_event_type_check_ollama"},
		defaultMigrationFunc(ExtendSystemEventTypeCheckMachineShutdownQuery))
}

func capturesMigrationList() {
	addMigration("0023_create_captures_table",
		defaultMigrationFunc(CreateCapturesTableQuery))

	addMigrationRequiring("0042_add_capture_episode_key",
		[]string{"0023_create_captures_table"},
		defaultMigrationFunc(AddCaptureEpisodeKeyQuery))

	// file_id FKs home_file, so home_file must exist first.
	addMigrationRequiring("0043_expand_captures_table",
		[]string{"0023_create_captures_table", "0001_create_home_file_table"},
		defaultMigrationFunc(ExpandCapturesTableQuery))

	addMigrationRequiring("0079_add_capture_failure_reason",
		[]string{"0043_expand_captures_table"},
		defaultMigrationFunc(AddCaptureFailureReasonQuery))
}

func librariesMigrationList() {
	addMigration("0024_create_libraries_table",
		defaultMigrationFunc(CreateLibrariesTableQuery))
}

func aiProvidersMigrationList() {
	addMigration("0025_create_ai_providers_table",
		defaultMigrationFunc(CreateAIProvidersTableQuery))
}

func claudeCLIProviderMigrationList() {
	addMigration("0093_add_claude_cli_ai_provider",
		defaultMigrationFunc(AddClaudeCLIAIProviderQuery))
}

func watchFoldersMigrationList() {
	addMigration("0026_create_watch_folders_table",
		defaultMigrationFunc(CreateWatchFoldersTableQuery))

	addMigrationRequiring("0087_add_watch_folder_imported_count",
		[]string{"0026_create_watch_folders_table"},
		defaultMigrationFunc(AddWatchFolderImportedCountQuery))
}

func assistantMigrationList() {
	addMigration("0031_create_assistant_tables",
		defaultMigrationFunc(CreateAssistantTablesQuery))

	addMigrationRequiring("0084_add_assistant_message_status",
		[]string{"0031_create_assistant_tables"},
		defaultMigrationFunc(AddAssistantMessageStatusQuery))

	addMigrationRequiring("0094_add_assistant_conversation_provider_session",
		[]string{"0031_create_assistant_tables"},
		defaultMigrationFunc(AddAssistantConversationProviderSessionQuery))
}

func accessControlMigrationList() {
	addMigration("0034_create_allowed_ip_table",
		defaultMigrationFunc(CreateAllowedIPTableQuery))
}

func trashMigrationList() {
	addMigration("0036_create_trash_item_table",
		defaultMigrationFunc(CreateTrashItemTableQuery))

	addMigrationRequiring("0071_add_trash_item_is_directory",
		[]string{"0036_create_trash_item_table"},
		defaultMigrationFunc(AddTrashItemIsDirectoryQuery))
}

func storageRootsMigrationList() {
	addMigration("0037_create_storage_root_table",
		defaultMigrationFunc(CreateStorageRootTableQuery))

	addMigrationRequiring("0085_create_disabled_storage_root_prefix_view",
		[]string{"0037_create_storage_root_table"},
		defaultMigrationFunc(CreateDisabledStorageRootPrefixViewQuery))
}

func emailMigrationList() {
	addMigration("0038_create_email_account_table",
		defaultMigrationFunc(CreateEmailAccountTableQuery))

	// email_message has a FK to email_account, and email_analysis a FK to
	// email_message. Declaring the prerequisites keeps them correctly ordered
	// even though they are registered after lower-numbered file migrations.
	addMigrationRequiring("0040_create_email_message_table",
		[]string{"0038_create_email_account_table"},
		defaultMigrationFunc(CreateEmailMessageTableQuery))

	addMigrationRequiring("0041_create_email_analysis_table",
		[]string{"0040_create_email_message_table"},
		defaultMigrationFunc(CreateEmailAnalysisTableQuery))
}

func takeoutMigrationList() {
	addMigrationRequiring("0072_create_takeout_import_table",
		[]string{"0016_create_worker_job_tables"},
		defaultMigrationFunc(CreateTakeoutImportTableQuery))

	addMigration("0075_create_takeout_photo_sidecar",
		defaultMigrationFunc(CreateTakeoutPhotoSidecarQuery))
}

func ingestMigrationList() {
	addMigrationRequiring("0080_create_ingest_download_table",
		[]string{"0016_create_worker_job_tables"},
		defaultMigrationFunc(CreateIngestDownloadTableQuery))
}

func aiUsageMigrationList() {
	addMigration("0081_create_ai_usage_call_table",
		defaultMigrationFunc(CreateAIUsageCallTableQuery))
}

func vaultMigrationList() {
	addMigration("0092_create_vault_tables",
		defaultMigrationFunc(CreateVaultTablesQuery))
}

func systemMonitorMigrationList() {
	addMigration("0097_create_system_monitor_tables",
		defaultMigrationFunc(CreateSystemMonitorTablesQuery))
}

func photoDateMigrationList() {
	addMigrationRequiring("0096_backfill_image_taken_at_from_file_name",
		[]string{"0050_add_image_taken_at"},
		BackfillImageTakenAtFromFileName)
}

func autoShutdownMigrationList() {
	addMigration("0095_create_auto_shutdown_run_table",
		defaultMigrationFunc(CreateAutoShutdownRunTableQuery))
}
