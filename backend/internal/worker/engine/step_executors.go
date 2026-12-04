package engine

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"nas-go/api/internal/hiddensystem"
	"nas-go/api/internal/roots"
	"nas-go/api/internal/storagevolume"
	"nas-go/api/internal/worker/job"
	"os"
	"path/filepath"
	"time"

	"nas-go/api/internal/api/v1/configuration"
	"nas-go/api/internal/api/v1/files"
	imagedom "nas-go/api/internal/api/v1/image"
	jobs "nas-go/api/internal/api/v1/jobs"
	musicdom "nas-go/api/internal/api/v1/music"
	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/internal/api/v1/trash"
	videodom "nas-go/api/internal/api/v1/video"
	"nas-go/api/internal/worker/scan"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/utils"
)

type StepFilePayload struct {
	FileID int            `json:"file_id,omitempty"`
	Path   string         `json:"path,omitempty"`
	File   *files.FileDto `json:"file,omitempty"`
}

func buildStepExecutors(context *WorkerContext) map[job.StepType]StepExecutor {
	executors := map[job.StepType]StepExecutor{}

	executors[job.StepTypeMetadata] = func(step jobs.StepModel) error {
		return executeMetadataStep(context, step)
	}
	executors[job.StepTypeScanFilesystem] = func(step jobs.StepModel) error {
		return executeScanFilesystemStep(context, step)
	}
	executors[job.StepTypeDiffAgainstDB] = func(step jobs.StepModel) error {
		return executeDiffAgainstDBStep(context, step)
	}
	executors[job.StepTypeChecksum] = func(step jobs.StepModel) error {
		return executeChecksumStep(context, step)
	}
	executors[job.StepTypePersist] = func(step jobs.StepModel) error {
		return executePersistStep(context, step)
	}
	executors[job.StepTypeThumbnail] = func(step jobs.StepModel) error {
		return executeThumbnailStep(context, step)
	}
	executors[job.StepTypePlaylistIndex] = func(step jobs.StepModel) error {
		return executePlaylistIndexStep(context, step)
	}
	executors[job.StepTypeVideoPlaylistRebuild] = func(step jobs.StepModel) error {
		return executeVideoPlaylistRebuildStep(context, step)
	}
	executors[job.StepTypeMarkDeleted] = func(step jobs.StepModel) error {
		return executeMarkDeletedStep(context, step)
	}
	executors[job.StepTypeFillMissingStages] = func(step jobs.StepModel) error {
		return executeFillMissingStagesStep(context, step)
	}
	executors[job.StepTypeTakeoutExtract] = func(step jobs.StepModel) error {
		return executeTakeoutExtractStep(context, step)
	}
	executors[job.StepTypeOllamaPull] = func(step jobs.StepModel) error {
		return executeOllamaPullStep(context, step)
	}
	executors[job.StepTypeAIPlaylistCluster] = func(step jobs.StepModel) error {
		return executeAIPlaylistClusterStep(context, step)
	}
	executors[job.StepTypeBackupRun] = func(step jobs.StepModel) error {
		return executeBackupRunStep(context, step)
	}
	executors[job.StepTypeTierMigration] = func(step jobs.StepModel) error {
		return executeTierMigrationStep(context, step)
	}
	executors[job.StepTypeEmailFetch] = func(step jobs.StepModel) error {
		return executeEmailFetchStep(context, step)
	}
	executors[job.StepTypeEmailPrefilter] = func(step jobs.StepModel) error {
		return executeEmailPrefilterStep(context, step)
	}
	executors[job.StepTypeEmailAnalyze] = func(step jobs.StepModel) error {
		return executeEmailAnalyzeStep(context, step)
	}
	executors[job.StepTypeRemoteFetch] = func(step jobs.StepModel) error {
		return executeRemoteFetchStep(context, step)
	}
	executors[job.StepTypeCapturePromote] = func(step jobs.StepModel) error {
		return executeCapturePromoteStep(context, step)
	}
	executors[job.StepTypeImageClassifyEnumerate] = func(step jobs.StepModel) error {
		return executeImageClassifyBatchStep(context, step)
	}
	executors[job.StepTypeImageClassifyBatch] = func(step jobs.StepModel) error {
		return executeImageClassifyBatchStep(context, step)
	}
	executors[job.StepTypeImageMetadataReconcile] = func(step jobs.StepModel) error {
		return executeImageMetadataReconcileStep(context, step)
	}
	executors[job.StepTypeAudioMetadataReconcile] = func(step jobs.StepModel) error {
		return executeAudioMetadataReconcileStep(context, step)
	}
	executors[job.StepTypeVideoMetadataReconcile] = func(step jobs.StepModel) error {
		return executeVideoMetadataReconcileStep(context, step)
	}
	executors[job.StepTypeDocumentTextIndex] = func(step jobs.StepModel) error {
		return executeDocumentTextIndexStep(context, step)
	}

	return executors
}

func decodeStepPayload(payloadRaw []byte) (StepFilePayload, error) {
	if len(payloadRaw) == 0 {
		return StepFilePayload{}, nil
	}

	payload := StepFilePayload{}
	if err := json.Unmarshal(payloadRaw, &payload); err != nil {
		return StepFilePayload{}, fmt.Errorf("decode step payload: %w", err)
	}

	return payload, nil
}

func resolveFileDtoForStep(service files.ServiceInterface, payload StepFilePayload) (files.FileDto, error) {
	if payload.File != nil {
		return *payload.File, nil
	}

	if payload.FileID > 0 {
		fileDto, err := service.GetFileById(payload.FileID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return files.FileDto{}, ErrStepSkipped
			}
			return files.FileDto{}, err
		}
		return fileDto, nil
	}

	if payload.Path == "" {
		return files.FileDto{}, ErrStepSkipped
	}

	info, err := os.Stat(payload.Path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return files.FileDto{}, ErrStepSkipped
		}
		return files.FileDto{}, err
	}

	fileDto := files.FileDto{
		Path:       payload.Path,
		ParentPath: filepath.Dir(payload.Path),
	}
	if parseErr := fileDto.ParseFileInfoToFileDto(info); parseErr != nil {
		return files.FileDto{}, parseErr
	}

	persistedFile, persistedErr := service.GetFileByNameAndPath(fileDto.Name, fileDto.Path)
	if persistedErr == nil {
		return persistedFile, nil
	}
	if !errors.Is(persistedErr, sql.ErrNoRows) {
		return files.FileDto{}, persistedErr
	}

	return fileDto, nil
}

func executeMetadataStep(context *WorkerContext, step jobs.StepModel) error {
	if context == nil || context.FilesService == nil {
		return fmt.Errorf("files service is required for metadata step")
	}

	payload, err := decodeStepPayload(step.Payload)
	if err != nil {
		return err
	}

	fileDto, err := resolveFileDtoForStep(context.FilesService, payload)
	if err != nil {
		return err
	}

	metadata, err := scan.GetMetadata(fileDto, scan.PythonScriptRunner)
	if err != nil {
		return err
	}
	if metadata == nil {
		return ErrStepSkipped
	}

	// If there is no persisted file ID yet, metadata extraction is still valid,
	// but persistence will happen in a dedicated step.
	if fileDto.ID <= 0 {
		log.Printf("[metadata] metadata extracted but file not persisted yet, skipping update (path=%s)\n", fileDto.Path)
		return nil
	}

	// Image metadata is owned by the image domain. Persist it directly via the
	// image repository so files never imports image (one-directional dependency).
	if imgMeta, ok := metadata.(imagedom.MetadataModel); ok {
		imgMeta.FileId = fileDto.ID
		applyTakeoutSidecarToImageMetadata(context, fileDto, &imgMeta)
		if context.ImageRepository != nil {
			dbCtx := context.ImageRepository.GetDbContext()
			upsertErr := dbCtx.ExecTx(func(tx *sql.Tx) error {
				_, err := context.ImageRepository.UpsertImageMetadata(tx, imgMeta)
				return err
			})
			if upsertErr != nil {
				return fmt.Errorf("metadata step: upsert image metadata: %w", upsertErr)
			}
			enqueueImageAIClassifyIfNeeded(context, imgMeta.Classification, fileDto.Path)
		}
		return nil
	}

	// Audio metadata is owned by the music domain. Persist it directly via the
	// music audio-metadata repository so files never imports music.
	if audioMeta, ok := metadata.(musicdom.AudioMetadataModel); ok {
		audioMeta.FileId = fileDto.ID
		if context.AudioMetadataRepository != nil {
			dbCtx := context.AudioMetadataRepository.GetDbContext()
			upsertErr := dbCtx.ExecTx(func(tx *sql.Tx) error {
				_, err := context.AudioMetadataRepository.UpsertAudioMetadata(tx, audioMeta)
				return err
			})
			if upsertErr != nil {
				return fmt.Errorf("metadata step: upsert audio metadata: %w", upsertErr)
			}
			if enqueueErr := enqueueAudioMetadataReconcileJob(context); enqueueErr != nil {
				applog.Warn("audio album groupings reconcile enqueue failed", "error", enqueueErr.Error())
			}
		}
		return nil
	}

	// Video metadata is owned by the video domain. Persist it directly via the
	// video metadata repository so files never imports video.
	if videoMeta, ok := metadata.(videodom.VideoMetadataModel); ok {
		videoMeta.FileId = fileDto.ID
		videoMeta.ApplyClassification(fileDto.Name, fileDto.Path, fileDto.ParentPath)
		if context.VideoMetadataRepository != nil {
			dbCtx := context.VideoMetadataRepository.GetDbContext()
			upsertErr := dbCtx.ExecTx(func(tx *sql.Tx) error {
				_, err := context.VideoMetadataRepository.UpsertVideoMetadata(tx, videoMeta)
				return err
			})
			if upsertErr != nil {
				return fmt.Errorf("metadata step: upsert video metadata: %w", upsertErr)
			}
		}
		return nil
	}

	fileDto.Metadata = metadata
	updated, err := context.FilesService.UpdateFile(fileDto)
	if err != nil {
		return err
	}
	if !updated {
		return fmt.Errorf("metadata step did not update file id=%d", fileDto.ID)
	}

	return nil
}

func executeChecksumStep(context *WorkerContext, step jobs.StepModel) error {
	if context == nil || context.FilesService == nil {
		return fmt.Errorf("files service is required for checksum step")
	}

	payload, err := decodeStepPayload(step.Payload)
	if err != nil {
		return err
	}

	fileDto, err := resolveFileDtoForStep(context.FilesService, payload)
	if err != nil {
		return err
	}

	checksum, err := scan.GetCheckSum(fileDto, utils.GetFileChecksum, utils.GetDirectoryChecksum)
	if err != nil {
		return err
	}

	if fileDto.ID <= 0 {
		return nil
	}

	fileDto.CheckSum = checksum
	updated, err := context.FilesService.UpdateFile(fileDto)
	if err != nil {
		return err
	}
	if !updated {
		return fmt.Errorf("checksum step did not update file id=%d", fileDto.ID)
	}

	return nil
}

func executePersistStep(context *WorkerContext, step jobs.StepModel) error {
	if context == nil || context.FilesService == nil {
		return fmt.Errorf("files service is required for persist step")
	}

	payload, err := decodeStepPayload(step.Payload)
	if err != nil {
		return err
	}

	fileDto, err := resolveFileDtoForStep(context.FilesService, payload)
	if err != nil {
		return err
	}

	if fileDto.Name == "" || fileDto.Path == "" {
		return ErrStepSkipped
	}

	existingRecord, err := context.FilesService.GetFileByNameAndPath(fileDto.Name, fileDto.Path)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			_, createErr := scan.CreateFileRecord(context.FilesService, fileDto)
			if createErr != nil {
				return createErr
			}
			enqueueDocumentTextIndexIfDocument(context, fileDto)
			enqueueVideoPlaylistRebuildIfVideo(context, fileDto)
			return nil
		}
		return err
	}

	_, err = scan.UpdateFileRecord(context.FilesService, fileDto, existingRecord)
	if err != nil {
		return err
	}
	enqueueDocumentTextIndexIfDocument(context, fileDto)
	enqueueVideoPlaylistRebuildIfVideo(context, fileDto)
	return nil
}

func executeThumbnailStep(context *WorkerContext, step jobs.StepModel) error {
	if context == nil || context.FilesService == nil {
		return fmt.Errorf("files service is required for thumbnail step")
	}

	payload, err := decodeStepPayload(step.Payload)
	if err != nil {
		return err
	}

	fileDto, err := resolveFileDtoForStep(context.FilesService, payload)
	if err != nil {
		return err
	}
	if fileDto.ID <= 0 {
		return ErrStepSkipped
	}

	scan.CreateThumbnailWorker(context.FilesService, context.VideoService, fileDto.ID, context.Logger)
	return nil
}

func executePlaylistIndexStep(context *WorkerContext, step jobs.StepModel) error {
	_ = step

	if context == nil || context.VideoService == nil {
		return fmt.Errorf("video service is required for playlist index step")
	}

	scan.GenerateVideoPlaylistsWorker(context.VideoService, context.Logger)
	return nil
}

func executeScanFilesystemStep(context *WorkerContext, step jobs.StepModel) error {
	if context == nil {
		return fmt.Errorf("worker context is required for scan step")
	}

	payload, err := decodeStepPayload(step.Payload)
	if err != nil {
		return err
	}
	root := payload.Path
	if root == "" {
		return ErrStepSkipped
	}
	if !isRootAvailableForStep("scan_filesystem", root) {
		return ErrStepSkipped
	}

	info, err := os.Stat(root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrStepSkipped
		}
		return err
	}
	if !info.IsDir() {
		return ErrStepSkipped
	}

	return nil
}

func executeDiffAgainstDBStep(context *WorkerContext, step jobs.StepModel) error {
	if context == nil || context.FilesService == nil || context.JobOrchestrator == nil {
		return fmt.Errorf("files service and orchestrator are required for diff step")
	}

	payload, err := decodeStepPayload(step.Payload)
	if err != nil {
		return err
	}
	root := payload.Path
	if root == "" {
		return ErrStepSkipped
	}
	if !isRootAvailableForStep("diff_against_db", root) {
		return ErrStepSkipped
	}

	enqueued := 0
	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			log.Printf("[diff] skipping inaccessible path %q: %v\n", path, walkErr)
			return nil
		}
		if hiddensystem.IsHiddenSystemName(d.Name()) {
			return skipHiddenSystemEntry(d)
		}
		if d.IsDir() {
			if d.Name() == trash.DirName {
				return filepath.SkipDir
			}

			_, dirExists, dirStatErr := context.FilesService.GetFileStatByPath(path)
			if dirStatErr != nil {
				return fmt.Errorf("lookup directory stat for %q: %w", path, dirStatErr)
			}
			if dirExists {
				return nil
			}

			dirInfo, dirInfoErr := d.Info()
			if dirInfoErr != nil {
				return nil
			}
			if persistErr := persistDirectoryRow(context.FilesService, path, dirInfo); persistErr != nil {
				return fmt.Errorf("persist directory row for %q: %w", path, persistErr)
			}
			return nil
		}

		if files.IsUploadTemporaryFile(path) || storagevolume.IsMarkerFile(d.Name()) {
			return nil
		}

		info, infoErr := d.Info()
		if infoErr != nil {
			return nil
		}

		stat, exists, statErr := context.FilesService.GetFileStatByPath(path)
		if statErr != nil {
			return fmt.Errorf("lookup file stat for %q: %w", path, statErr)
		}

		if exists {
			sameSize := stat.Size == info.Size()
			sameModTime := !stat.UpdatedAt.IsZero() &&
				stat.UpdatedAt.Truncate(time.Second).Equal(info.ModTime().Truncate(time.Second))
			if sameSize && sameModTime {
				return nil
			}
		}

		fileDto := files.FileDto{
			Path:       path,
			ParentPath: filepath.Dir(path),
		}
		if parseErr := fileDto.ParseFileInfoToFileDto(info); parseErr != nil {
			return nil
		}

		plan, planErr := buildFileProcessingPlan(fileDto, job.JobTypeFSEvent, job.JobPriorityLow, currentIndexingPreferences(context))
		if planErr != nil {
			log.Printf("[diff] skipping file %q: %v\n", path, planErr)
			return nil
		}

		jobID, createErr := context.JobOrchestrator.CreateJob(plan)
		if createErr != nil {
			return createErr
		}
		if jobID > 0 {
			enqueued++
		}

		return nil
	})
	if walkErr != nil {
		return walkErr
	}

	if enqueued == 0 {
		return ErrStepSkipped
	}

	emitScreenNotification(
		context,
		notifications.NotificationScreenIndexing,
		"info",
		i18n.GetMessage("NOTIFICATION_FILE_SCAN_COMPLETED_TITLE"),
		i18n.Translate("NOTIFICATION_FILE_SCAN_COMPLETED_MESSAGE", enqueued),
		"",
	)

	return nil
}

func executeMarkDeletedStep(context *WorkerContext, step jobs.StepModel) error {
	if context == nil || context.FilesService == nil {
		return fmt.Errorf("files service is required for mark_deleted step")
	}

	payload, err := decodeStepPayload(step.Payload)
	if err != nil {
		return err
	}
	root := payload.Path
	if root == "" {
		return ErrStepSkipped
	}
	if !isRootAvailableForStep("mark_deleted", root) {
		return ErrStepSkipped
	}

	page := 1
	pageSize := 500
	updatedAny := false
	for {
		result, listErr := context.FilesService.GetFilesByPathPrefix(root, page, pageSize)
		if listErr != nil {
			return listErr
		}

		for _, file := range result.Items {
			if !isSameOrDescendantPath(root, file.Path) {
				continue
			}
			_, statErr := os.Stat(file.ResolveContentPath())
			missing := statErr != nil && errors.Is(statErr, os.ErrNotExist)
			if missing && isOnDisconnectedColdVolume(file) {
				continue
			}
			isOutOfIndex := missing || hiddensystem.HasHiddenSystemSegment(file.Path)

			if isOutOfIndex && !file.DeletedAt.HasValue {
				file.DeletedAt = utils.Optional[time.Time]{
					HasValue: true,
					Value:    time.Now(),
				}
				updated, updateErr := context.FilesService.UpdateFile(file)
				if updateErr != nil {
					return fmt.Errorf("mark missing file deleted id=%d: %w", file.ID, updateErr)
				}
				if !updated {
					return fmt.Errorf("mark missing file deleted id=%d: no rows updated", file.ID)
				}
				updatedAny = true
			}

			if !isOutOfIndex && file.DeletedAt.HasValue {
				file.DeletedAt = utils.Optional[time.Time]{HasValue: false}
				updated, updateErr := context.FilesService.UpdateFile(file)
				if updateErr != nil {
					return fmt.Errorf("restore file from deleted state id=%d: %w", file.ID, updateErr)
				}
				if !updated {
					return fmt.Errorf("restore file from deleted state id=%d: no rows updated", file.ID)
				}
				updatedAny = true
			}
		}

		if !result.Pagination.HasNext {
			break
		}
		page++
	}

	if !updatedAny {
		return ErrStepSkipped
	}

	return nil
}

func isOnDisconnectedColdVolume(file files.FileDto) bool {
	return file.PhysicalPath != "" && !storagevolume.IsInsidePresentVolume(file.PhysicalPath)
}

func buildFileProcessingPlan(
	fileDto files.FileDto,
	jobType job.JobType,
	priority job.JobPriority,
	preferences configuration.IndexingPreferences,
) (PlannedJob, error) {
	persistPayload, err := marshalPayload(StepFilePayload{
		Path: fileDto.Path,
		File: &fileDto,
	})
	if err != nil {
		return PlannedJob{}, fmt.Errorf("marshal persist payload: %w", err)
	}
	commonPayload, err := marshalPayload(StepFilePayload{
		Path: fileDto.Path,
	})
	if err != nil {
		return PlannedJob{}, fmt.Errorf("marshal common payload: %w", err)
	}

	steps := []PlannedStep{
		{
			Key:         "persist",
			Type:        job.StepTypePersist,
			MaxAttempts: 3,
			Payload:     persistPayload,
		},
		{
			Key:         "checksum",
			Type:        job.StepTypeChecksum,
			DependsOn:   []string{"persist"},
			MaxAttempts: 3,
			Payload:     commonPayload,
		},
	}

	if preferences.ExtractMetadata {
		steps = append(steps, PlannedStep{
			Key:         "metadata",
			Type:        job.StepTypeMetadata,
			DependsOn:   []string{"persist"},
			MaxAttempts: 3,
			Payload:     commonPayload,
		})
	}

	if preferences.GeneratePreviews && isThumbnailableFile(fileDto) {
		steps = append(steps, PlannedStep{
			Key:         "thumbnail",
			Type:        job.StepTypeThumbnail,
			DependsOn:   []string{"persist"},
			MaxAttempts: 3,
			Payload:     commonPayload,
		})
	}
	return PlannedJob{
		Type:     jobType,
		Priority: priority,
		Scope: job.JobScope{
			Path: fileDto.Path,
		},
		Steps: steps,
	}, nil
}

func isThumbnailableFile(fileDto files.FileDto) bool {
	formatType := utils.GetFormatTypeByExtension(fileDto.Format)
	return formatType.Type == utils.FormatTypeImage || formatType.Type == utils.FormatTypeVideo
}

func isVideoFile(fileDto files.FileDto) bool {
	return utils.GetFormatTypeByExtension(fileDto.Format).Type == utils.FormatTypeVideo
}

func buildMissingStagesPlan(fileDto files.FileDto, missingStages []job.StepType) (PlannedJob, error) {
	stagePayload, err := marshalPayload(StepFilePayload{
		FileID: fileDto.ID,
		Path:   fileDto.Path,
	})
	if err != nil {
		return PlannedJob{}, fmt.Errorf("marshal missing stage payload: %w", err)
	}

	steps := make([]PlannedStep, 0, len(missingStages))
	for _, missingStage := range missingStages {
		steps = append(steps, PlannedStep{
			Key:         string(missingStage),
			Type:        missingStage,
			MaxAttempts: 3,
			Payload:     stagePayload,
		})
	}
	return PlannedJob{
		Type:     job.JobTypeFSEvent,
		Priority: job.JobPriorityLow,
		Scope:    job.JobScope{Path: fileDto.Path},
		Steps:    steps,
	}, nil
}

func marshalPayload(v any) ([]byte, error) {
	payload, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("marshalPayload: %w", err)
	}
	return payload, nil
}

func isRootAvailableForStep(stepName string, path string) bool {
	if _, available := roots.AvailableOwnerOf(path); available {
		return true
	}
	applog.Warn("storage root unavailable, step skipped", "step", stepName, "path", path)
	return false
}

func skipHiddenSystemEntry(entry os.DirEntry) error {
	if entry.IsDir() {
		return filepath.SkipDir
	}
	return nil
}
