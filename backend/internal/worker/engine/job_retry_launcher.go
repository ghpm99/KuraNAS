package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/worker/job"
)

var (
	errRetryUnknownStepDeps = errors.New("failed job step depends on a step outside the job")
)

type jobRetryRepository interface {
	jobs.RepositoryInterface
	jobs.PendingJobFinder
}

// JobRetryLauncher repeats a failed job by cloning its type, priority, scope
// and step plan (type, payload, dependencies, max attempts) into a fresh queued
// job. Cloning is the single approach for every retryable job type, so the new
// job runs exactly the plan the original was created with.
type JobRetryLauncher struct {
	launchMutex  sync.Mutex
	orchestrator *JobOrchestrator
	repository   jobRetryRepository
}

func NewJobRetryLauncher(repository jobRetryRepository) *JobRetryLauncher {
	return &JobRetryLauncher{
		orchestrator: NewJobOrchestrator(repository, nil),
		repository:   repository,
	}
}

// LaunchRetry queues a copy of failedJob. When a queued or running job of the
// same type and scope exists it creates nothing and returns that job's id, so
// concurrent retries of one failed job yield a single new job.
func (launcher *JobRetryLauncher) LaunchRetry(failedJob jobs.JobModel, failedSteps []jobs.StepModel) (int, error) {
	launcher.launchMutex.Lock()
	defer launcher.launchMutex.Unlock()

	plan, err := buildRetryPlan(failedJob, failedSteps)
	if err != nil {
		return 0, err
	}

	pendingJobID, hasPendingJob, err := launcher.repository.FindPendingJobIDByTypeAndScope(string(plan.Type), plan.ScopeJSON)
	if err != nil {
		return 0, err
	}
	if hasPendingJob {
		return pendingJobID, nil
	}

	createdJobID, err := launcher.orchestrator.CreateJob(plan)
	if err != nil {
		return 0, err
	}
	if createdJobID <= 0 {
		return 0, fmt.Errorf("%w: a pending job already covers the same path", jobs.ErrJobNotRetryable)
	}
	return createdJobID, nil
}

func buildRetryPlan(failedJob jobs.JobModel, failedSteps []jobs.StepModel) (PlannedJob, error) {
	scope := job.JobScope{}
	if len(failedJob.Scope) > 0 {
		if err := json.Unmarshal(failedJob.Scope, &scope); err != nil {
			return PlannedJob{}, fmt.Errorf("decode failed job scope: %w", err)
		}
	}

	stepKeyByID := make(map[int]string, len(failedSteps))
	for _, failedStep := range failedSteps {
		stepKeyByID[failedStep.ID] = retryStepKey(failedStep.ID)
	}

	plannedSteps := make([]PlannedStep, 0, len(failedSteps))
	for _, failedStep := range failedSteps {
		dependencyKeys, err := retryDependencyKeys(failedStep, stepKeyByID)
		if err != nil {
			return PlannedJob{}, err
		}
		plannedSteps = append(plannedSteps, PlannedStep{
			Key:         stepKeyByID[failedStep.ID],
			Type:        job.StepType(failedStep.Type),
			DependsOn:   dependencyKeys,
			Payload:     failedStep.Payload,
			MaxAttempts: failedStep.MaxAttempts,
		})
	}

	return PlannedJob{
		Type:      job.JobType(failedJob.Type),
		Priority:  job.JobPriority(failedJob.Priority),
		Scope:     scope,
		ScopeJSON: failedJob.Scope,
		Steps:     plannedSteps,
	}, nil
}

func retryStepKey(stepID int) string {
	return fmt.Sprintf("step_%d", stepID)
}

func retryDependencyKeys(failedStep jobs.StepModel, stepKeyByID map[int]string) ([]string, error) {
	if len(failedStep.DependsOn) == 0 {
		return nil, nil
	}
	dependencyIDs := []int{}
	if err := json.Unmarshal(failedStep.DependsOn, &dependencyIDs); err != nil {
		return nil, fmt.Errorf("decode step dependencies: %w", err)
	}
	dependencyKeys := make([]string, 0, len(dependencyIDs))
	for _, dependencyID := range dependencyIDs {
		dependencyKey, isKnownStep := stepKeyByID[dependencyID]
		if !isKnownStep {
			return nil, fmt.Errorf("%w: step %d depends on %d", errRetryUnknownStepDeps, failedStep.ID, dependencyID)
		}
		dependencyKeys = append(dependencyKeys, dependencyKey)
	}
	return dependencyKeys, nil
}
