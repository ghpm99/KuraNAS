package engine

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	jobdomain "nas-go/api/internal/worker/job"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	jobsapi "nas-go/api/internal/api/v1/jobs"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/utils"
)

// TestCreateJobSkipsDuplicatePendingPath verifies idempotency: a second job for
// a file that already has a pending job is skipped, so ~30k files cannot explode
// into millions of duplicate jobs.
func TestCreateJobSkipsDuplicatePendingPath(t *testing.T) {
	repo := newFakeJobsRepository()
	orchestrator := NewJobOrchestrator(repo, nil)

	plan := PlannedJob{
		Type:     jobdomain.JobTypeFSEvent,
		Priority: jobdomain.JobPriorityLow,
		Scope:    jobdomain.JobScope{Path: "/data/a.jpg"},
		Steps: []PlannedStep{
			{Key: "persist", Type: jobdomain.StepTypePersist, MaxAttempts: 1},
		},
	}

	id1, err := orchestrator.CreateJob(plan)
	if err != nil {
		t.Fatalf("first CreateJob error: %v", err)
	}
	if id1 == 0 {
		t.Fatalf("expected first job to be created")
	}

	id2, err := orchestrator.CreateJob(plan)
	if err != nil {
		t.Fatalf("second CreateJob error: %v", err)
	}
	if id2 != 0 {
		t.Fatalf("expected duplicate to be skipped, got id %d", id2)
	}

	if len(repo.jobs) != 1 {
		t.Fatalf("expected exactly 1 job, got %d", len(repo.jobs))
	}

	// A different path is not deduped.
	other := plan
	other.Scope = jobdomain.JobScope{Path: "/data/b.jpg"}
	id3, err := orchestrator.CreateJob(other)
	if err != nil {
		t.Fatalf("CreateJob for other path error: %v", err)
	}
	if id3 == 0 {
		t.Fatalf("expected job for a different path to be created")
	}
}

// TestRecoverInterruptedWork verifies that jobs/steps stranded in 'running' are
// reset to 'queued' on recovery so the scheduler can reprocess them.
func TestRecoverInterruptedWork(t *testing.T) {
	repo := newFakeJobsRepository()
	scheduler := NewJobScheduler(repo, map[jobdomain.StepType]StepExecutor{})

	repo.jobs[1] = jobsapi.JobModel{ID: 1, Status: string(jobdomain.JobStatusRunning)}
	repo.jobs[2] = jobsapi.JobModel{ID: 2, Status: string(jobdomain.JobStatusCompleted)}
	repo.steps[10] = jobsapi.StepModel{ID: 10, JobID: 1, Status: string(jobdomain.StepStatusRunning)}
	repo.steps[11] = jobsapi.StepModel{ID: 11, JobID: 1, Status: string(jobdomain.StepStatusCompleted)}

	jobsReset, stepsReset, err := scheduler.RecoverInterruptedWork()
	if err != nil {
		t.Fatalf("RecoverInterruptedWork returned error: %v", err)
	}
	if jobsReset != 1 {
		t.Fatalf("expected 1 job reset, got %d", jobsReset)
	}
	if stepsReset != 1 {
		t.Fatalf("expected 1 step reset, got %d", stepsReset)
	}

	if repo.jobs[1].Status != string(jobdomain.JobStatusQueued) {
		t.Fatalf("expected running job requeued, got %s", repo.jobs[1].Status)
	}
	if repo.jobs[2].Status != string(jobdomain.JobStatusCompleted) {
		t.Fatalf("completed job must be untouched, got %s", repo.jobs[2].Status)
	}
	if repo.steps[10].Status != string(jobdomain.StepStatusQueued) {
		t.Fatalf("expected running step requeued, got %s", repo.steps[10].Status)
	}
	if repo.steps[11].Status != string(jobdomain.StepStatusCompleted) {
		t.Fatalf("completed step must be untouched, got %s", repo.steps[11].Status)
	}
}

// TestProcessJobDefersOnTimeout verifies that a step timing out does not fail
// the job: the step returns to the queue with timeout_count bumped and the job
// is sent to the back of the line (queued + next_attempt_at set), never failed.
func TestProcessJobDefersOnTimeout(t *testing.T) {
	repo := newFakeJobsRepository()
	scheduler := NewJobScheduler(repo, map[jobdomain.StepType]StepExecutor{
		jobdomain.StepTypeScanFilesystem: func(step jobsapi.StepModel) error {
			return context.DeadlineExceeded
		},
	})

	orchestrator := NewJobOrchestrator(repo, scheduler)
	jobID, err := orchestrator.CreateJob(PlannedJob{
		Type:     jobdomain.JobTypeStartupScan,
		Priority: jobdomain.JobPriorityLow,
		Scope:    jobdomain.JobScope{Root: "/data"},
		Steps: []PlannedStep{
			{Key: "scan", Type: jobdomain.StepTypeScanFilesystem, MaxAttempts: 1},
		},
	})
	if err != nil {
		t.Fatalf("unexpected create job error: %v", err)
	}

	if err := scheduler.processJob(jobID); err != nil {
		t.Fatalf("processJob returned error: %v", err)
	}

	job, err := repo.GetJobByID(jobID)
	if err != nil {
		t.Fatalf("GetJobByID returned error: %v", err)
	}
	if job.Status != string(jobdomain.JobStatusQueued) {
		t.Fatalf("expected job requeued, got %s", job.Status)
	}
	if job.NextAttemptAt == nil {
		t.Fatalf("expected next_attempt_at set to send job to back of queue")
	}

	steps, err := repo.GetStepsByJobID(jobID)
	if err != nil {
		t.Fatalf("GetStepsByJobID returned error: %v", err)
	}
	if len(steps) != 1 {
		t.Fatalf("expected 1 step, got %d", len(steps))
	}
	if steps[0].Status != string(jobdomain.StepStatusQueued) {
		t.Fatalf("expected step requeued, got %s", steps[0].Status)
	}
	if steps[0].TimeoutCount != 1 {
		t.Fatalf("expected timeout_count=1, got %d", steps[0].TimeoutCount)
	}
}

type fakeJobsRepository struct {
	jobsapi.RepositoryInterface

	mu         sync.Mutex
	jobs       map[int]jobsapi.JobModel
	steps      map[int]jobsapi.StepModel
	nextJobID  int
	nextStepID int
}

func newFakeJobsRepository() *fakeJobsRepository {
	return &fakeJobsRepository{
		jobs:       map[int]jobsapi.JobModel{},
		steps:      map[int]jobsapi.StepModel{},
		nextJobID:  1,
		nextStepID: 1,
	}
}

func (r *fakeJobsRepository) GetDbContext() *database.DbContext {
	return nil
}

func (r *fakeJobsRepository) CreateJob(tx *sql.Tx, job jobsapi.JobModel) (jobsapi.JobModel, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	job.ID = r.nextJobID
	r.nextJobID++
	if job.CreatedAt.IsZero() {
		job.CreatedAt = time.Now()
	}

	r.jobs[job.ID] = job
	return job, nil
}

func (r *fakeJobsRepository) CreateStep(tx *sql.Tx, step jobsapi.StepModel) (jobsapi.StepModel, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	step.ID = r.nextStepID
	r.nextStepID++
	if step.CreatedAt.IsZero() {
		step.CreatedAt = time.Now()
	}

	r.steps[step.ID] = step
	return step, nil
}

func (r *fakeJobsRepository) GetJobByID(id int) (jobsapi.JobModel, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	job, exists := r.jobs[id]
	if !exists {
		return jobsapi.JobModel{}, sql.ErrNoRows
	}

	return job, nil
}

func (r *fakeJobsRepository) ListJobs(filter jobsapi.JobFilter, page int, pageSize int) (utils.PaginationResponse[jobsapi.JobModel], error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	out := utils.PaginationResponse[jobsapi.JobModel]{
		Items: []jobsapi.JobModel{},
		Pagination: utils.Pagination{
			Page: page, PageSize: pageSize,
		},
	}

	for _, job := range r.jobs {
		out.Items = append(out.Items, job)
	}
	sort.Slice(out.Items, func(i, j int) bool { return out.Items[i].ID < out.Items[j].ID })
	out.UpdatePagination()

	return out, nil
}

func (r *fakeJobsRepository) GetStepsByJobID(jobID int) ([]jobsapi.StepModel, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	steps := []jobsapi.StepModel{}
	for _, step := range r.steps {
		if step.JobID == jobID {
			steps = append(steps, step)
		}
	}

	sort.Slice(steps, func(i, j int) bool { return steps[i].ID < steps[j].ID })
	return steps, nil
}

func (r *fakeJobsRepository) CancelActiveJob(jobID int) (bool, error) { return true, nil }

func (r *fakeJobsRepository) UpdateJobExecution(tx *sql.Tx, jobID int, status string, startedAt *time.Time, endedAt *time.Time, cancelRequested *bool, lastError *string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	job, exists := r.jobs[jobID]
	if !exists {
		return false, nil
	}

	job.Status = status
	if startedAt != nil {
		value := *startedAt
		job.StartedAt = &value
	}
	if endedAt != nil {
		value := *endedAt
		job.EndedAt = &value
	}
	if cancelRequested != nil {
		job.CancelRequested = *cancelRequested
	}
	if lastError != nil {
		job.LastError = *lastError
	}

	r.jobs[jobID] = job
	return true, nil
}

func (r *fakeJobsRepository) UpdateStepExecution(tx *sql.Tx, stepID int, status string, progress int, attempts int, startedAt *time.Time, endedAt *time.Time, lastError *string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	step, exists := r.steps[stepID]
	if !exists {
		return false, nil
	}

	step.Status = status
	step.Progress = progress
	step.Attempts = attempts
	if startedAt != nil {
		value := *startedAt
		step.StartedAt = &value
	}
	if endedAt != nil {
		value := *endedAt
		step.EndedAt = &value
	}
	if lastError != nil {
		step.LastError = *lastError
	}

	r.steps[stepID] = step
	return true, nil
}

func (r *fakeJobsRepository) ClaimJob(tx *sql.Tx, jobID int, expectedStatus string, startedAt time.Time) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	storedJob, exists := r.jobs[jobID]
	if !exists || storedJob.Status != expectedStatus {
		return false, nil
	}

	storedJob.Status = string(jobdomain.JobStatusRunning)
	storedJob.StartedAt = &startedAt
	r.jobs[jobID] = storedJob
	return true, nil
}

func (r *fakeJobsRepository) ClaimStep(tx *sql.Tx, stepID int, expectedStatus string, attempts int, startedAt time.Time) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	storedStep, exists := r.steps[stepID]
	if !exists || storedStep.Status != expectedStatus {
		return false, nil
	}

	storedStep.Status = string(jobdomain.StepStatusRunning)
	storedStep.Attempts = attempts
	storedStep.StartedAt = &startedAt
	r.steps[stepID] = storedStep
	return true, nil
}

func (r *fakeJobsRepository) DeferStepForTimeout(tx *sql.Tx, stepID int, attempts int, lastError string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	step, exists := r.steps[stepID]
	if !exists {
		return false, nil
	}

	step.Status = string(jobdomain.StepStatusQueued)
	step.Attempts = attempts
	step.TimeoutCount++
	step.StartedAt = nil
	step.LastError = lastError

	r.steps[stepID] = step
	return true, nil
}

func (r *fakeJobsRepository) FindPendingReindexJobID(reindexKey string) (int, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for jobID, storedJob := range r.jobs {
		isPending := storedJob.Status == string(jobdomain.JobStatusQueued) || storedJob.Status == string(jobdomain.JobStatusRunning)
		if !isPending {
			continue
		}
		var storedScope jobdomain.JobScope
		if err := json.Unmarshal(storedJob.Scope, &storedScope); err == nil && storedScope.ReindexKey == reindexKey {
			return jobID, true, nil
		}
	}
	return 0, false, nil
}

func (r *fakeJobsRepository) HasPendingJobForPath(path string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if path == "" {
		return false, nil
	}
	for _, job := range r.jobs {
		if job.Status != string(jobdomain.JobStatusQueued) && job.Status != string(jobdomain.JobStatusRunning) {
			continue
		}
		var scope jobdomain.JobScope
		if len(job.Scope) > 0 {
			_ = json.Unmarshal(job.Scope, &scope)
		}
		if scope.Path == path {
			return true, nil
		}
	}
	return false, nil
}

func (r *fakeJobsRepository) RecoverInterruptedWork(tx *sql.Tx) (int64, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var jobsReset, stepsReset int64
	for id, step := range r.steps {
		if step.Status == string(jobdomain.StepStatusRunning) {
			step.Status = string(jobdomain.StepStatusQueued)
			step.StartedAt = nil
			r.steps[id] = step
			stepsReset++
		}
	}
	for id, job := range r.jobs {
		if job.Status == string(jobdomain.JobStatusRunning) {
			job.Status = string(jobdomain.JobStatusQueued)
			job.StartedAt = nil
			r.jobs[id] = job
			jobsReset++
		}
	}
	return jobsReset, stepsReset, nil
}

func (r *fakeJobsRepository) RequeueJob(tx *sql.Tx, jobID int) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	job, exists := r.jobs[jobID]
	if !exists {
		return false, nil
	}

	job.Status = string(jobdomain.JobStatusQueued)
	job.StartedAt = nil
	job.EndedAt = nil
	now := time.Now()
	job.NextAttemptAt = &now

	r.jobs[jobID] = job
	return true, nil
}

func TestJobOrchestratorCreateAndSchedule(t *testing.T) {
	fakeRepository := newFakeJobsRepository()

	var executed []jobdomain.StepType
	scheduler := NewJobScheduler(fakeRepository, map[jobdomain.StepType]StepExecutor{
		jobdomain.StepTypeScanFilesystem: func(step jobsapi.StepModel) error {
			executed = append(executed, jobdomain.StepType(step.Type))
			return nil
		},
		jobdomain.StepTypeChecksum: func(step jobsapi.StepModel) error {
			executed = append(executed, jobdomain.StepType(step.Type))
			return nil
		},
	})

	orchestrator := NewJobOrchestrator(fakeRepository, scheduler)
	jobID, err := orchestrator.CreateJob(PlannedJob{
		Type:     jobdomain.JobTypeStartupScan,
		Priority: jobdomain.JobPriorityLow,
		Scope:    jobdomain.JobScope{Root: "/data"},
		Steps: []PlannedStep{
			{
				Key:  "scan",
				Type: jobdomain.StepTypeScanFilesystem,
			},
			{
				Key:       "checksum",
				Type:      jobdomain.StepTypeChecksum,
				DependsOn: []string{"scan"},
			},
		},
	})
	if err != nil {
		t.Fatalf("unexpected create job error: %v", err)
	}

	if err := scheduler.processJob(jobID); err != nil {
		t.Fatalf("processJob returned error: %v", err)
	}

	job, err := fakeRepository.GetJobByID(jobID)
	if err != nil {
		t.Fatalf("GetJobByID returned error: %v", err)
	}
	if job.Status != string(jobdomain.JobStatusCompleted) {
		t.Fatalf("expected completed job, got %s", job.Status)
	}

	steps, err := fakeRepository.GetStepsByJobID(jobID)
	if err != nil {
		t.Fatalf("GetStepsByJobID returned error: %v", err)
	}
	if len(steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(steps))
	}

	expectedOrder := []jobdomain.StepType{jobdomain.StepTypeScanFilesystem, jobdomain.StepTypeChecksum}
	if len(executed) != len(expectedOrder) {
		t.Fatalf("unexpected execution count. expected=%d got=%d", len(expectedOrder), len(executed))
	}
	for index := range expectedOrder {
		if executed[index] != expectedOrder[index] {
			t.Fatalf("unexpected execution order at index %d: expected=%s got=%s", index, expectedOrder[index], executed[index])
		}
	}

	dependencies := []int{}
	if err := json.Unmarshal(steps[1].DependsOn, &dependencies); err != nil {
		t.Fatalf("invalid dependency json: %v", err)
	}
	if len(dependencies) != 1 || dependencies[0] != steps[0].ID {
		t.Fatalf("unexpected dependency relation: %+v", dependencies)
	}
}

func TestJobOrchestratorValidatesInvalidDependencies(t *testing.T) {
	fakeRepository := newFakeJobsRepository()
	orchestrator := NewJobOrchestrator(fakeRepository, NewJobScheduler(fakeRepository, nil))

	_, err := orchestrator.CreateJob(PlannedJob{
		Type:     jobdomain.JobTypeStartupScan,
		Priority: jobdomain.JobPriorityLow,
		Steps: []PlannedStep{
			{
				Key:       "checksum",
				Type:      jobdomain.StepTypeChecksum,
				DependsOn: []string{"scan"},
			},
		},
	})
	if err == nil {
		t.Fatalf("expected invalid dependency error")
	}
}

func TestJobSchedulerMarksPartialFailure(t *testing.T) {
	fakeRepository := newFakeJobsRepository()

	scheduler := NewJobScheduler(fakeRepository, map[jobdomain.StepType]StepExecutor{
		jobdomain.StepTypeScanFilesystem: func(step jobsapi.StepModel) error {
			return nil
		},
		jobdomain.StepTypeChecksum: func(step jobsapi.StepModel) error {
			return errors.New("checksum failed")
		},
	})

	orchestrator := NewJobOrchestrator(fakeRepository, scheduler)
	jobID, err := orchestrator.CreateJob(PlannedJob{
		Type:     jobdomain.JobTypeStartupScan,
		Priority: jobdomain.JobPriorityLow,
		Steps: []PlannedStep{
			{
				Key:  "scan",
				Type: jobdomain.StepTypeScanFilesystem,
			},
			{
				Key:       "checksum",
				Type:      jobdomain.StepTypeChecksum,
				DependsOn: []string{"scan"},
			},
		},
	})
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}

	if err := scheduler.processJob(jobID); err != nil {
		t.Fatalf("unexpected processJob error: %v", err)
	}

	job, err := fakeRepository.GetJobByID(jobID)
	if err != nil {
		t.Fatalf("GetJobByID returned error: %v", err)
	}
	if job.Status != string(jobdomain.JobStatusPartialFail) {
		t.Fatalf("expected partial_fail status, got %s", job.Status)
	}
}

func TestJobSchedulerFailsStepWhenExecutorMissing(t *testing.T) {
	fakeRepository := newFakeJobsRepository()
	scheduler := NewJobScheduler(fakeRepository, map[jobdomain.StepType]StepExecutor{})
	orchestrator := NewJobOrchestrator(fakeRepository, scheduler)

	jobID, err := orchestrator.CreateJob(PlannedJob{
		Type:     jobdomain.JobTypeFSEvent,
		Priority: jobdomain.JobPriorityNormal,
		Steps: []PlannedStep{
			{
				Key:  "checksum",
				Type: jobdomain.StepTypeChecksum,
			},
		},
	})
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}

	if err := scheduler.processJob(jobID); err != nil {
		t.Fatalf("unexpected processJob error: %v", err)
	}

	job, err := fakeRepository.GetJobByID(jobID)
	if err != nil {
		t.Fatalf("GetJobByID returned error: %v", err)
	}
	if job.Status != string(jobdomain.JobStatusFailed) {
		t.Fatalf("expected failed job, got %s", job.Status)
	}

	steps, err := fakeRepository.GetStepsByJobID(jobID)
	if err != nil {
		t.Fatalf("GetStepsByJobID returned error: %v", err)
	}
	if len(steps) != 1 {
		t.Fatalf("expected one step, got %d", len(steps))
	}
	if steps[0].Status != string(jobdomain.StepStatusFailed) {
		t.Fatalf("expected failed step, got %s", steps[0].Status)
	}
	if !strings.Contains(steps[0].LastError, "not configured") {
		t.Fatalf("expected missing executor error in step, got %q", steps[0].LastError)
	}
}

func TestJobSchedulerKeepsCanceledStatusWhenCancellationIsRequestedDuringExecution(t *testing.T) {
	fakeRepository := newFakeJobsRepository()
	jobID := 0

	scheduler := NewJobScheduler(fakeRepository, map[jobdomain.StepType]StepExecutor{
		jobdomain.StepTypeScanFilesystem: func(step jobsapi.StepModel) error {
			fakeRepository.mu.Lock()
			job := fakeRepository.jobs[jobID]
			job.CancelRequested = true
			fakeRepository.jobs[jobID] = job
			fakeRepository.mu.Unlock()
			return nil
		},
		jobdomain.StepTypeChecksum: func(step jobsapi.StepModel) error {
			return nil
		},
	})

	orchestrator := NewJobOrchestrator(fakeRepository, scheduler)
	createdJobID, err := orchestrator.CreateJob(PlannedJob{
		Type:     jobdomain.JobTypeStartupScan,
		Priority: jobdomain.JobPriorityLow,
		Steps: []PlannedStep{
			{
				Key:  "scan",
				Type: jobdomain.StepTypeScanFilesystem,
			},
			{
				Key:       "checksum",
				Type:      jobdomain.StepTypeChecksum,
				DependsOn: []string{"scan"},
			},
		},
	})
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}
	jobID = createdJobID

	if err := scheduler.processJob(jobID); err != nil {
		t.Fatalf("unexpected processJob error: %v", err)
	}

	job, err := fakeRepository.GetJobByID(jobID)
	if err != nil {
		t.Fatalf("GetJobByID returned error: %v", err)
	}
	if job.Status != string(jobdomain.JobStatusCanceled) {
		t.Fatalf("expected canceled job, got %s", job.Status)
	}

	steps, err := fakeRepository.GetStepsByJobID(jobID)
	if err != nil {
		t.Fatalf("GetStepsByJobID returned error: %v", err)
	}
	if len(steps) != 2 {
		t.Fatalf("expected two steps, got %d", len(steps))
	}
	if steps[0].Status != string(jobdomain.StepStatusCompleted) {
		t.Fatalf("expected first step completed, got %s", steps[0].Status)
	}
	if steps[1].Status != string(jobdomain.StepStatusCanceled) {
		t.Fatalf("expected queued dependent step canceled, got %s", steps[1].Status)
	}
}

func (r *fakeJobsRepository) DeleteExpiredFinishedJobs() (int64, error) { return 0, nil }

func newSingleStepJob(t *testing.T, repo *fakeJobsRepository, scheduler *JobScheduler) int {
	t.Helper()
	orchestrator := NewJobOrchestrator(repo, scheduler)
	jobID, err := orchestrator.CreateJob(PlannedJob{
		Type:     jobdomain.JobTypeStartupScan,
		Priority: jobdomain.JobPriorityLow,
		Scope:    jobdomain.JobScope{Root: "/data"},
		Steps: []PlannedStep{
			{Key: "scan", Type: jobdomain.StepTypeScanFilesystem, MaxAttempts: 1},
		},
	})
	if err != nil {
		t.Fatalf("unexpected create job error: %v", err)
	}
	return jobID
}

func TestProcessJobConcurrentCallsRunStepExactlyOnce(t *testing.T) {
	repo := newFakeJobsRepository()
	var executorRuns int64
	var finishedCallbacks int64
	scheduler := NewJobScheduler(repo, map[jobdomain.StepType]StepExecutor{
		jobdomain.StepTypeScanFilesystem: func(step jobsapi.StepModel) error {
			atomic.AddInt64(&executorRuns, 1)
			time.Sleep(50 * time.Millisecond)
			return nil
		},
	})
	scheduler.SetOnJobFinished(func(jobID int, jobType string, status jobdomain.JobStatus) {
		atomic.AddInt64(&finishedCallbacks, 1)
	})
	jobID := newSingleStepJob(t, repo, scheduler)

	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := scheduler.processJob(jobID); err != nil {
				t.Errorf("processJob returned error: %v", err)
			}
		}()
	}
	wg.Wait()

	if runs := atomic.LoadInt64(&executorRuns); runs != 1 {
		t.Fatalf("expected the step executor to run once, ran %d times", runs)
	}
	if finished := atomic.LoadInt64(&finishedCallbacks); finished != 1 {
		t.Fatalf("expected one job finished callback, got %d", finished)
	}
	if atomic.LoadInt64(&scheduler.finishedJobs) != 1 {
		t.Fatalf("expected one finished job counted")
	}
}

func TestProcessJobSkipsJobNotQueued(t *testing.T) {
	repo := newFakeJobsRepository()
	var executorRuns int64
	scheduler := NewJobScheduler(repo, map[jobdomain.StepType]StepExecutor{
		jobdomain.StepTypeScanFilesystem: func(step jobsapi.StepModel) error {
			atomic.AddInt64(&executorRuns, 1)
			return nil
		},
	})
	jobID := newSingleStepJob(t, repo, scheduler)
	repo.mu.Lock()
	runningJob := repo.jobs[jobID]
	runningJob.Status = string(jobdomain.JobStatusRunning)
	repo.jobs[jobID] = runningJob
	repo.mu.Unlock()

	if err := scheduler.processJob(jobID); err != nil {
		t.Fatalf("processJob returned error: %v", err)
	}
	if runs := atomic.LoadInt64(&executorRuns); runs != 0 {
		t.Fatalf("executor must not run for an already claimed job, ran %d times", runs)
	}
}

func TestExecuteStepSkipsExecutorWhenClaimFails(t *testing.T) {
	repo := newFakeJobsRepository()
	var executorRuns int64
	scheduler := NewJobScheduler(repo, map[jobdomain.StepType]StepExecutor{
		jobdomain.StepTypeScanFilesystem: func(step jobsapi.StepModel) error {
			atomic.AddInt64(&executorRuns, 1)
			return nil
		},
	})
	jobID := newSingleStepJob(t, repo, scheduler)
	steps, err := repo.GetStepsByJobID(jobID)
	if err != nil || len(steps) != 1 {
		t.Fatalf("expected one step, got %d (%v)", len(steps), err)
	}
	staleStep := steps[0]
	repo.mu.Lock()
	claimedStep := repo.steps[staleStep.ID]
	claimedStep.Status = string(jobdomain.StepStatusRunning)
	repo.steps[staleStep.ID] = claimedStep
	repo.mu.Unlock()

	if err := scheduler.executeStep(staleStep); err != nil {
		t.Fatalf("executeStep returned error: %v", err)
	}
	if runs := atomic.LoadInt64(&executorRuns); runs != 0 {
		t.Fatalf("executor must not run when the claim fails, ran %d times", runs)
	}
	for stepType, semaphore := range scheduler.stepSem {
		if len(semaphore) != 0 {
			t.Fatalf("semaphore for %s must be released, holds %d", stepType, len(semaphore))
		}
	}
}

func (r *fakeJobsRepository) CountActiveJobs() (jobsapi.ActiveJobsCountModel, error) {
	return jobsapi.ActiveJobsCountModel{}, nil
}
