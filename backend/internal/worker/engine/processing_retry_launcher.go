package engine

import (
	"errors"
	"fmt"
	"sort"
	"sync"

	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/worker/job"
)

const (
	processingRetryMaxAttempts = 3
	processingRetryKeyPrefix   = "processing_retry:"
	aiRetryStage               = "ai"
)

var (
	errProcessingRetryJobNotCreated = errors.New("processing retry job was not created")
	errUnknownProcessingRetryStage  = errors.New("unknown processing retry stage")
)

var fileStepTypeByRetryStage = map[string]job.StepType{
	"checksum":      job.StepTypeChecksum,
	"metadata":      job.StepTypeMetadata,
	"thumbnail":     job.StepTypeThumbnail,
	"document_text": job.StepTypeDocumentTextIndex,
}

type ProcessingRetryLauncher struct {
	launchMutex  sync.Mutex
	orchestrator *JobOrchestrator
	repository   jobs.RepositoryInterface
}

func NewProcessingRetryLauncher(repository jobs.RepositoryInterface) *ProcessingRetryLauncher {
	return &ProcessingRetryLauncher{
		orchestrator: NewJobOrchestrator(repository, nil),
		repository:   repository,
	}
}

// LaunchProcessingRetry creates one job whose steps are exactly the failed
// stages of the given files. requestedStage is "" for every stage. A queued or
// running retry for the same requestedStage is returned instead of a new job.
func (launcher *ProcessingRetryLauncher) LaunchProcessingRetry(requestedStage string, fileIDsByStage map[string][]int) (int, error) {
	launcher.launchMutex.Lock()
	defer launcher.launchMutex.Unlock()

	retryDedupeKey := processingRetryKeyPrefix + requestedStage
	pendingJobID, hasPendingJob, err := launcher.repository.FindPendingReindexJobID(retryDedupeKey)
	if err != nil {
		return 0, err
	}
	if hasPendingJob {
		return pendingJobID, nil
	}

	plan, err := buildProcessingRetryPlan(retryDedupeKey, fileIDsByStage)
	if err != nil {
		return 0, err
	}
	createdJobID, err := launcher.orchestrator.CreateJob(plan)
	if err != nil {
		return 0, err
	}
	if createdJobID <= 0 {
		return 0, errProcessingRetryJobNotCreated
	}
	return createdJobID, nil
}

func buildProcessingRetryPlan(retryDedupeKey string, fileIDsByStage map[string][]int) (PlannedJob, error) {
	stageNames := make([]string, 0, len(fileIDsByStage))
	for stageName := range fileIDsByStage {
		stageNames = append(stageNames, stageName)
	}
	sort.Strings(stageNames)

	steps := []PlannedStep{}
	for _, stageName := range stageNames {
		stageSteps, err := buildProcessingRetryStageSteps(stageName, fileIDsByStage[stageName])
		if err != nil {
			return PlannedJob{}, err
		}
		steps = append(steps, stageSteps...)
	}
	return PlannedJob{
		Type:     job.JobTypeProcessingRetry,
		Priority: job.JobPriorityLow,
		Scope:    job.JobScope{ReindexKey: retryDedupeKey},
		Steps:    steps,
	}, nil
}

func buildProcessingRetryStageSteps(stageName string, fileIDs []int) ([]PlannedStep, error) {
	if stageName == aiRetryStage {
		return []PlannedStep{{Key: "classify", Type: job.StepTypeImageClassifyBatch, MaxAttempts: 1}}, nil
	}
	stepType, isKnownStage := fileStepTypeByRetryStage[stageName]
	if !isKnownStage {
		return nil, fmt.Errorf("%w: %q", errUnknownProcessingRetryStage, stageName)
	}
	steps := make([]PlannedStep, 0, len(fileIDs))
	for _, fileID := range fileIDs {
		payload, err := marshalPayload(StepFilePayload{FileID: fileID})
		if err != nil {
			return nil, fmt.Errorf("marshal processing retry payload: %w", err)
		}
		steps = append(steps, PlannedStep{
			Key:         fmt.Sprintf("%s_%d", stepType, fileID),
			Type:        stepType,
			MaxAttempts: processingRetryMaxAttempts,
			Payload:     payload,
		})
	}
	return steps, nil
}
