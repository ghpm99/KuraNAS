package jobs

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"nas-go/api/internal/worker/job"
	"nas-go/api/pkg/utils"
)

var (
	ErrInvalidJobID = errors.New("invalid job id")
	ErrJobNotFound  = errors.New("job not found")

	ErrJobNotRetryable = errors.New("job is not retryable")
)

type Service struct {
	Repository  RepositoryInterface
	FolderPaths FolderPathResolver

	ResultEntities ResultEntityResolver

	RetryLauncher JobRetryLauncher
}

func NewService(repository RepositoryInterface, folderPaths FolderPathResolver) ServiceInterface {
	return &Service{Repository: repository, FolderPaths: folderPaths}
}

func NewServiceWithRetryLauncher(repository RepositoryInterface, folderPaths FolderPathResolver, resultEntities ResultEntityResolver, retryLauncher JobRetryLauncher) ServiceInterface {
	return &Service{Repository: repository, FolderPaths: folderPaths, ResultEntities: resultEntities, RetryLauncher: retryLauncher}
}

func (s *Service) GetJobByID(id int) (JobDto, error) {
	if id <= 0 {
		return JobDto{}, ErrInvalidJobID
	}

	jobModel, err := s.Repository.GetJobByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return JobDto{}, ErrJobNotFound
		}
		return JobDto{}, err
	}

	stepModels, err := s.Repository.GetStepsByJobID(id)
	if err != nil {
		return JobDto{}, err
	}

	folderPaths := s.resolveReindexFolderPaths([]JobModel{jobModel})

	resultEntityIDs := s.resolveResultEntityIDs([]JobModel{jobModel})

	return toJobDto(jobModel, stepModels, folderPaths, resultEntityIDs)
}

func (s *Service) ListJobs(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobDto], error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	jobsPagination, err := s.Repository.ListJobs(filter, page, pageSize)
	if err != nil {
		return utils.PaginationResponse[JobDto]{}, err
	}

	response := utils.PaginationResponse[JobDto]{
		Items: make([]JobDto, 0, len(jobsPagination.Items)),
		Pagination: utils.Pagination{
			Page:     jobsPagination.Pagination.Page,
			PageSize: jobsPagination.Pagination.PageSize,
			HasNext:  jobsPagination.Pagination.HasNext,
			HasPrev:  jobsPagination.Pagination.HasPrev,
		},
	}

	folderPaths := s.resolveReindexFolderPaths(jobsPagination.Items)

	resultEntityIDs := s.resolveResultEntityIDs(jobsPagination.Items)

	stepsByJobID, stepErr := s.loadStepsForJobs(jobsPagination.Items)
	if stepErr != nil {
		return utils.PaginationResponse[JobDto]{}, stepErr
	}

	for _, model := range jobsPagination.Items {
		dto, mapErr := toJobDto(model, stepsByJobID[model.ID], folderPaths, resultEntityIDs)
		if mapErr != nil {
			return utils.PaginationResponse[JobDto]{}, mapErr
		}

		response.Items = append(response.Items, dto)
	}

	return response, nil
}

func (s *Service) loadStepsForJobs(jobModels []JobModel) (map[int][]StepModel, error) {
	if len(jobModels) == 0 {
		return map[int][]StepModel{}, nil
	}

	jobIDs := make([]int, 0, len(jobModels))
	for _, model := range jobModels {
		jobIDs = append(jobIDs, model.ID)
	}

	return s.Repository.GetStepsByJobIDs(jobIDs)
}

func (s *Service) GetStepsByJobID(jobID int) ([]StepDto, error) {
	if jobID <= 0 {
		return nil, ErrInvalidJobID
	}

	_, err := s.Repository.GetJobByID(jobID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrJobNotFound
		}
		return nil, err
	}

	stepModels, err := s.Repository.GetStepsByJobID(jobID)
	if err != nil {
		return nil, err
	}

	steps := make([]StepDto, 0, len(stepModels))
	for _, stepModel := range stepModels {
		stepDto, mapErr := toStepDto(stepModel)
		if mapErr != nil {
			return nil, mapErr
		}
		steps = append(steps, stepDto)
	}

	return steps, nil
}

func (s *Service) CancelJob(jobID int) error {
	if jobID <= 0 {
		return ErrInvalidJobID
	}

	jobModel, err := s.Repository.GetJobByID(jobID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrJobNotFound
		}
		return err
	}

	if job.JobStatus(jobModel.Status).IsTerminal() {
		return nil
	}

	_, err = s.Repository.CancelActiveJob(jobID)
	return err
}

func (s *Service) RetryJob(jobID int) (JobDto, error) {
	if jobID <= 0 {
		return JobDto{}, ErrInvalidJobID
	}

	failedJob, err := s.Repository.GetJobByID(jobID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return JobDto{}, ErrJobNotFound
		}
		return JobDto{}, err
	}

	if !isJobRetryable(failedJob.Type, failedJob.Status) {
		return JobDto{}, ErrJobNotRetryable
	}

	failedSteps, err := s.Repository.GetStepsByJobID(jobID)
	if err != nil {
		return JobDto{}, err
	}

	newJobID, err := s.RetryLauncher.LaunchRetry(failedJob, failedSteps)
	if err != nil {
		return JobDto{}, err
	}

	return s.GetJobByID(newJobID)
}

func toJobDto(jobModel JobModel, stepModels []StepModel, folderPaths map[int]string, entityIDs resultEntityIDs) (JobDto, error) {
	scope, err := decodeJSONMap(jobModel.Scope)
	if err != nil {
		return JobDto{}, fmt.Errorf("decode job scope: %w", err)
	}

	resultTarget := jobResultTarget(jobModel, scope, entityIDs)

	jobDto := JobDto{
		ID:              jobModel.ID,
		Type:            jobModel.Type,
		TypeLabel:       JobTypeLabel(jobModel.Type),
		Priority:        jobModel.Priority,
		Scope:           scope,
		TargetLabel:     jobTargetLabel(scope, folderPaths),
		Retryable:       isJobRetryable(jobModel.Type, jobModel.Status),
		Status:          jobModel.Status,
		Progress:        calculateProgress(stepModels),
		CreatedAt:       jobModel.CreatedAt,
		StartedAt:       jobModel.StartedAt,
		EndedAt:         jobModel.EndedAt,
		CancelRequested: jobModel.CancelRequested,
		LastError:       JobFailureReason(jobModel.LastError, stepModels),
	}
	if resultTarget != nil {
		resultTargetType := string(resultTarget.Type())
		resultTargetID := resultTarget.ID()
		jobDto.ResultTargetType = &resultTargetType
		jobDto.ResultTargetID = &resultTargetID
	}
	return jobDto, nil
}

func toStepDto(stepModel StepModel) (StepDto, error) {
	dependsOn := []int{}
	if len(stepModel.DependsOn) > 0 {
		if err := json.Unmarshal(stepModel.DependsOn, &dependsOn); err != nil {
			return StepDto{}, fmt.Errorf("decode step dependencies: %w", err)
		}
	}

	return StepDto{
		ID:          stepModel.ID,
		JobID:       stepModel.JobID,
		Type:        stepModel.Type,
		TypeLabel:   StepTypeLabel(stepModel.Type),
		Status:      stepModel.Status,
		DependsOn:   dependsOn,
		Attempts:    stepModel.Attempts,
		MaxAttempts: stepModel.MaxAttempts,
		LastError:   stepFailureReason(stepModel.Type, stepModel.LastError),
		Progress:    stepModel.Progress,
		Payload:     map[string]any{},
		CreatedAt:   stepModel.CreatedAt,
		StartedAt:   stepModel.StartedAt,
		EndedAt:     stepModel.EndedAt,
	}, nil
}

func calculateProgress(stepModels []StepModel) JobProgressDto {
	progress := JobProgressDto{TotalSteps: len(stepModels)}

	if len(stepModels) == 0 {
		progress.Progress = 0
		return progress
	}

	runningStepsPercent := 0
	for _, step := range stepModels {
		switch step.Status {
		case "completed":
			progress.CompletedSteps++
		case "running":
			progress.RunningSteps++
			runningStepsPercent += clampPercent(step.Progress)
		case "failed":
			progress.FailedSteps++
		case "skipped":
			progress.SkippedSteps++
		case "canceled":
			progress.CanceledSteps++
		}
	}

	completedLike := progress.CompletedSteps + progress.SkippedSteps + progress.CanceledSteps
	progress.Progress = clampPercent((completedLike*100 + runningStepsPercent) / progress.TotalSteps)

	return progress
}

func clampPercent(percent int) int {
	return min(max(percent, 0), 100)
}

func decodeJSONMap(payload []byte) (JobScopeDto, error) {
	if len(payload) == 0 {
		return JobScopeDto{}, nil
	}

	result := JobScopeDto{}
	if err := json.Unmarshal(payload, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// CountActiveJobs reports the jobs still in progress.
func (s *Service) CountActiveJobs() (ActiveJobsCountDto, error) {
	activeJobsCount, err := s.Repository.CountActiveJobs()
	if err != nil {
		return ActiveJobsCountDto{}, err
	}
	return ActiveJobsCountDto{
		Queued:  activeJobsCount.Queued,
		Running: activeJobsCount.Running,
		Total:   activeJobsCount.Queued + activeJobsCount.Running,
	}, nil
}
