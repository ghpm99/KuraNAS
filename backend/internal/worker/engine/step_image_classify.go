package engine

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	imagedom "nas-go/api/internal/api/v1/image"
	jobs "nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/worker/job"
	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
)

const (
	imageClassifyPageSize                = 100
	imageClassifyAIBatchSize             = 25
	imageClassifyMaxConsecutiveFailures  = 5
	imageClassifyBackfillNotificationKey = "image_classify_backfill"
)

var imageClassifyCallTimeout = 60 * time.Second

var errImageClassifyAborted = errors.New("image classify aborted after consecutive AI failures")

type imageClassifyOutcome struct {
	classified int
	failed     int
}

func executeImageClassifyBatchStep(workerContext *WorkerContext, step jobs.StepModel) error {
	if workerContext == nil || workerContext.ImageRepository == nil || workerContext.FilesService == nil {
		return fmt.Errorf("image repository and files service are required for image classify step")
	}

	aiService := aiServiceWhenImageClassificationEnabled(workerContext)
	if aiService == nil {
		emitNotification(
			workerContext,
			"info",
			i18n.GetMessage("NOTIFICATION_IMAGE_CLASSIFY_BACKFILL_DISABLED_TITLE"),
			i18n.GetMessage("NOTIFICATION_IMAGE_CLASSIFY_BACKFILL_DISABLED_MESSAGE"),
			imageClassifyBackfillNotificationKey,
		)
		return ErrStepSkipped
	}

	outcome, err := classifyPendingImages(workerContext, aiService)
	if err != nil {
		return err
	}

	if outcome.classified == 0 && outcome.failed == 0 {
		return ErrStepSkipped
	}

	emitNotification(
		workerContext,
		"info",
		i18n.GetMessage("NOTIFICATION_IMAGE_CLASSIFY_BACKFILL_DONE_TITLE"),
		i18n.Translate("NOTIFICATION_IMAGE_CLASSIFY_BACKFILL_DONE_MESSAGE", outcome.classified),
		imageClassifyBackfillNotificationKey,
	)
	return nil
}

type imageClassifyProgress struct {
	outcome             imageClassifyOutcome
	consecutiveFailures int
}

type imageClassifyEntry struct {
	pendingImage imagedom.PendingImageClassification
	request      ai.Request
	loadErr      error
}

func classifyPendingImages(workerContext *WorkerContext, aiService ai.ServiceInterface) (imageClassifyOutcome, error) {
	progress := &imageClassifyProgress{}
	partSize := imageClassifyPartSize(aiService)
	afterFileID := 0

	for {
		pendingImages, err := workerContext.ImageRepository.ListPendingAIClassification(
			imagedom.AIClassificationConfidenceThreshold,
			afterFileID,
			imageClassifyPageSize,
		)
		if err != nil {
			return progress.outcome, fmt.Errorf("image classify: list pending: %w", err)
		}
		if len(pendingImages) == 0 {
			return progress.outcome, nil
		}

		for start := 0; start < len(pendingImages); start += partSize {
			end := min(start+partSize, len(pendingImages))
			if err := classifyImagesPart(workerContext, aiService, pendingImages[start:end], progress); err != nil {
				return progress.outcome, err
			}
		}
		afterFileID = pendingImages[len(pendingImages)-1].FileID

		if len(pendingImages) < imageClassifyPageSize {
			return progress.outcome, nil
		}
	}
}

func imageClassifyPartSize(aiService ai.ServiceInterface) int {
	if _, supportsBatch := aiService.(ai.BatchServiceInterface); supportsBatch {
		return imageClassifyAIBatchSize
	}
	return 1
}

func classifyImagesPart(workerContext *WorkerContext, aiService ai.ServiceInterface, partImages []imagedom.PendingImageClassification, progress *imageClassifyProgress) error {
	entries := loadImageClassifyEntries(workerContext, partImages)
	requests := requestsOfImageClassifyEntries(entries)

	var results []ai.BatchResult
	if len(requests) > 0 {
		callContext, cancel := context.WithTimeout(context.Background(), imageClassifyCallTimeout*time.Duration(len(requests)))
		defer cancel()
		results = executeImageClassifyRequests(callContext, aiService, requests)
	}

	nextResult := 0
	for _, entry := range entries {
		classifyErr := entry.loadErr
		if classifyErr == nil {
			classifyErr = storeImageClassification(workerContext, entry.pendingImage, results[nextResult])
			nextResult++
		}
		if err := recordImageClassifyOutcome(progress, entry.pendingImage, classifyErr); err != nil {
			return err
		}
	}
	return nil
}

func loadImageClassifyEntries(workerContext *WorkerContext, partImages []imagedom.PendingImageClassification) []imageClassifyEntry {
	entries := make([]imageClassifyEntry, 0, len(partImages))
	for _, pendingImage := range partImages {
		request, err := loadImageClassifyRequest(workerContext, pendingImage)
		if errors.Is(err, ErrStepSkipped) {
			continue
		}
		entries = append(entries, imageClassifyEntry{pendingImage: pendingImage, request: request, loadErr: err})
	}
	return entries
}

func loadImageClassifyRequest(workerContext *WorkerContext, pendingImage imagedom.PendingImageClassification) (ai.Request, error) {
	fileDto, err := workerContext.FilesService.GetFileById(pendingImage.FileID)
	if errors.Is(err, sql.ErrNoRows) {
		return ai.Request{}, ErrStepSkipped
	}
	if err != nil {
		return ai.Request{}, fmt.Errorf("load file: %w", err)
	}

	metadata, err := workerContext.ImageRepository.GetImageMetadataByID(pendingImage.MetadataID)
	if err != nil {
		return ai.Request{}, fmt.Errorf("load image metadata: %w", err)
	}

	return imagedom.BuildImageClassificationRequest(fileDto, metadata), nil
}

func requestsOfImageClassifyEntries(entries []imageClassifyEntry) []ai.Request {
	requests := make([]ai.Request, 0, len(entries))
	for _, entry := range entries {
		if entry.loadErr == nil {
			requests = append(requests, entry.request)
		}
	}
	return requests
}

func executeImageClassifyRequests(callContext context.Context, aiService ai.ServiceInterface, requests []ai.Request) []ai.BatchResult {
	if batchService, supportsBatch := aiService.(ai.BatchServiceInterface); supportsBatch {
		return batchService.ExecuteBatch(callContext, requests)
	}
	results := make([]ai.BatchResult, len(requests))
	for position, request := range requests {
		results[position].Response, results[position].Err = aiService.Execute(callContext, request)
	}
	return results
}

func storeImageClassification(workerContext *WorkerContext, pendingImage imagedom.PendingImageClassification, batchResult ai.BatchResult) error {
	if batchResult.Err != nil {
		return batchResult.Err
	}

	classification, err := imagedom.ClassificationFromAIResponse(batchResult.Response.Content)
	if err != nil {
		return err
	}

	if err := workerContext.ImageRepository.UpdateAIClassification(pendingImage.FileID, classification); err != nil {
		return fmt.Errorf("store AI classification: %w", err)
	}
	return nil
}

func recordImageClassifyOutcome(progress *imageClassifyProgress, pendingImage imagedom.PendingImageClassification, classifyErr error) error {
	if classifyErr == nil {
		progress.outcome.classified++
		progress.consecutiveFailures = 0
		return nil
	}

	progress.outcome.failed++
	progress.consecutiveFailures++
	applog.Warn("image AI classification failed",
		"file_id", pendingImage.FileID, "path", pendingImage.Path, "error", classifyErr.Error())
	if progress.consecutiveFailures >= imageClassifyMaxConsecutiveFailures {
		return fmt.Errorf("%w: last error: %v", errImageClassifyAborted, classifyErr)
	}
	return nil
}

func buildImageAIClassifyPlan() PlannedJob {
	return PlannedJob{
		Type:     job.JobTypeImageClassifyBackfill,
		Priority: job.JobPriorityLow,
		Scope:    job.JobScope{Path: imagedom.AIClassificationJobScopePath},
		Steps: []PlannedStep{
			{
				Key:         "classify",
				Type:        job.StepTypeImageClassifyBatch,
				MaxAttempts: 1,
			},
		},
	}
}

func enqueueImageAIClassifyIfNeeded(workerContext *WorkerContext, classification imagedom.ClassificationModel, filePath string) {
	if workerContext == nil || workerContext.JobOrchestrator == nil {
		return
	}
	if classification.Confidence >= imagedom.AIClassificationConfidenceThreshold {
		return
	}
	if aiServiceWhenImageClassificationEnabled(workerContext) == nil {
		return
	}

	if _, err := workerContext.JobOrchestrator.CreateJob(buildImageAIClassifyPlan()); err != nil {
		applog.Warn("failed to enqueue image AI classification job", "path", filePath, "error", err.Error())
	}
}
