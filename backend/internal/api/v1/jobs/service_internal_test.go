package jobs

import (
	"database/sql"
	"errors"
	"reflect"
	"testing"
	"time"

	"nas-go/api/pkg/database"
	"nas-go/api/pkg/utils"
)

type jobsServiceRepoMock struct {
	RepositoryInterface
	getJobByIDFn      func(id int) (JobModel, error)
	listJobsFn        func(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobModel], error)
	getStepsByJobFn   func(jobID int) ([]StepModel, error)
	getStepsBatchFn   func(jobIDs []int) (map[int][]StepModel, error)
	cancelActiveJobFn func(jobID int) (bool, error)
	updateJobExecFn   func(tx *sql.Tx, jobID int, status string, startedAt *time.Time, endedAt *time.Time, cancelRequested *bool, lastError *string) (bool, error)
}

func (m *jobsServiceRepoMock) GetJobByID(id int) (JobModel, error) {
	if m.getJobByIDFn != nil {
		return m.getJobByIDFn(id)
	}
	return JobModel{}, nil
}

func (m *jobsServiceRepoMock) ListJobs(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobModel], error) {
	if m.listJobsFn != nil {
		return m.listJobsFn(filter, page, pageSize)
	}
	return utils.PaginationResponse[JobModel]{}, nil
}

func (m *jobsServiceRepoMock) GetStepsByJobID(jobID int) ([]StepModel, error) {
	if m.getStepsByJobFn != nil {
		return m.getStepsByJobFn(jobID)
	}
	return nil, nil
}

func (m *jobsServiceRepoMock) GetStepsByJobIDs(jobIDs []int) (map[int][]StepModel, error) {
	if m.getStepsBatchFn != nil {
		return m.getStepsBatchFn(jobIDs)
	}
	stepsByJobID := map[int][]StepModel{}
	if m.getStepsByJobFn == nil {
		return stepsByJobID, nil
	}
	for _, jobID := range jobIDs {
		stepModels, err := m.getStepsByJobFn(jobID)
		if err != nil {
			return nil, err
		}
		stepsByJobID[jobID] = stepModels
	}
	return stepsByJobID, nil
}

func (m *jobsServiceRepoMock) CancelActiveJob(jobID int) (bool, error) {
	if m.cancelActiveJobFn != nil {
		return m.cancelActiveJobFn(jobID)
	}
	return true, nil
}

func (m *jobsServiceRepoMock) UpdateJobExecution(tx *sql.Tx, jobID int, status string, startedAt *time.Time, endedAt *time.Time, cancelRequested *bool, lastError *string) (bool, error) {
	if m.updateJobExecFn != nil {
		return m.updateJobExecFn(tx, jobID, status, startedAt, endedAt, cancelRequested, lastError)
	}
	return true, nil
}

func (m *jobsServiceRepoMock) GetDbContext() *database.DbContext { return nil }

func TestJobsServiceGetJobByID(t *testing.T) {
	now := time.Now()

	service := NewService(&jobsServiceRepoMock{
		getJobByIDFn: func(id int) (JobModel, error) {
			return JobModel{ID: id, Type: "startup_scan", Priority: "low", Scope: []byte(`{"root":"/data"}`), Status: "running", CreatedAt: now}, nil
		},
		getStepsByJobFn: func(jobID int) ([]StepModel, error) {
			return []StepModel{
				{ID: 1, JobID: jobID, Status: "completed"},
				{ID: 2, JobID: jobID, Status: "running"},
				{ID: 3, JobID: jobID, Status: "skipped"},
			}, nil
		},
	}, nil)

	job, err := service.GetJobByID(12)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if job.ID != 12 {
		t.Fatalf("expected id 12, got %d", job.ID)
	}
	if job.Progress.TotalSteps != 3 {
		t.Fatalf("expected total steps 3, got %d", job.Progress.TotalSteps)
	}
	if job.Progress.Progress != 66 {
		t.Fatalf("expected progress 66, got %d", job.Progress.Progress)
	}
}

func TestJobsServiceErrors(t *testing.T) {
	service := NewService(&jobsServiceRepoMock{}, nil)
	if _, err := service.GetJobByID(0); !errors.Is(err, ErrInvalidJobID) {
		t.Fatalf("expected ErrInvalidJobID, got %v", err)
	}

	service = NewService(&jobsServiceRepoMock{
		getJobByIDFn: func(id int) (JobModel, error) { return JobModel{}, sql.ErrNoRows },
	}, nil)
	if _, err := service.GetJobByID(1); !errors.Is(err, ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound, got %v", err)
	}
}

func TestJobsServiceListAndSteps(t *testing.T) {
	now := time.Now()

	service := NewService(&jobsServiceRepoMock{
		listJobsFn: func(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobModel], error) {
			return utils.PaginationResponse[JobModel]{
				Items:      []JobModel{{ID: 1, Type: "upload_process", Priority: "high", Scope: []byte(`{"path":"/x"}`), Status: "queued", CreatedAt: now}},
				Pagination: utils.Pagination{Page: 1, PageSize: 20},
			}, nil
		},
		getJobByIDFn: func(id int) (JobModel, error) {
			return JobModel{ID: id, Type: "upload_process", Priority: "high", Scope: []byte(`{"path":"/x"}`), Status: "queued", CreatedAt: now}, nil
		},
		getStepsByJobFn: func(jobID int) ([]StepModel, error) {
			return []StepModel{{ID: 1, JobID: jobID, Type: "checksum", Status: "queued", DependsOn: []byte(`[2]`), Payload: []byte(`{"file_id":5}`), CreatedAt: now}}, nil
		},
	}, nil)

	jobs, err := service.ListJobs(JobFilter{}, 1, 20)
	if err != nil {
		t.Fatalf("ListJobs returned error: %v", err)
	}
	if len(jobs.Items) != 1 {
		t.Fatalf("expected one job, got %d", len(jobs.Items))
	}

	steps, err := service.GetStepsByJobID(1)
	if err != nil {
		t.Fatalf("GetStepsByJobID returned error: %v", err)
	}
	if len(steps) != 1 {
		t.Fatalf("expected one step, got %d", len(steps))
	}
	if len(steps[0].DependsOn) != 1 || steps[0].DependsOn[0] != 2 {
		t.Fatalf("unexpected dependencies: %+v", steps[0].DependsOn)
	}
}

func TestJobsServiceCancelJob(t *testing.T) {
	called := false
	service := NewService(&jobsServiceRepoMock{
		getJobByIDFn: func(id int) (JobModel, error) {
			return JobModel{ID: id, Status: "running"}, nil
		},
		cancelActiveJobFn: func(jobID int) (bool, error) {
			called = true
			return true, nil
		},
	}, nil)

	if err := service.CancelJob(10); err != nil {
		t.Fatalf("unexpected cancel error: %v", err)
	}
	if !called {
		t.Fatalf("expected CancelActiveJob to be called")
	}
}

func TestJobsServiceAdditionalBranches(t *testing.T) {
	t.Run("GetJobByID returns repository error", func(t *testing.T) {
		expectedErr := errors.New("repo failed")
		service := NewService(&jobsServiceRepoMock{
			getJobByIDFn: func(id int) (JobModel, error) { return JobModel{}, expectedErr },
		}, nil)

		_, err := service.GetJobByID(1)
		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected repository error, got %v", err)
		}
	})

	t.Run("GetJobByID returns step error", func(t *testing.T) {
		expectedErr := errors.New("steps failed")
		service := NewService(&jobsServiceRepoMock{
			getJobByIDFn:    func(id int) (JobModel, error) { return JobModel{ID: id, Scope: []byte(`{}`)}, nil },
			getStepsByJobFn: func(jobID int) ([]StepModel, error) { return nil, expectedErr },
		}, nil)

		_, err := service.GetJobByID(1)
		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected step error, got %v", err)
		}
	})

	t.Run("GetJobByID returns mapping error", func(t *testing.T) {
		service := NewService(&jobsServiceRepoMock{
			getJobByIDFn:    func(id int) (JobModel, error) { return JobModel{ID: id, Scope: []byte(`{`)}, nil },
			getStepsByJobFn: func(jobID int) ([]StepModel, error) { return nil, nil },
		}, nil)

		if _, err := service.GetJobByID(1); err == nil {
			t.Fatalf("expected invalid scope mapping error")
		}
	})

	t.Run("ListJobs normalizes pagination and returns mapping error", func(t *testing.T) {
		calledPage := 0
		calledSize := 0
		service := NewService(&jobsServiceRepoMock{
			listJobsFn: func(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobModel], error) {
				calledPage = page
				calledSize = pageSize
				return utils.PaginationResponse[JobModel]{
					Items: []JobModel{{ID: 1, Scope: []byte(`{`), Status: "queued"}},
				}, nil
			},
			getStepsByJobFn: func(jobID int) ([]StepModel, error) { return nil, nil },
		}, nil)

		if _, err := service.ListJobs(JobFilter{}, 0, 0); err == nil {
			t.Fatalf("expected job mapping error")
		}
		if calledPage != 1 || calledSize != 20 {
			t.Fatalf("expected normalized pagination 1/20, got %d/%d", calledPage, calledSize)
		}
	})

	t.Run("GetStepsByJobID handles invalid and missing jobs", func(t *testing.T) {
		service := NewService(&jobsServiceRepoMock{}, nil)
		if _, err := service.GetStepsByJobID(0); !errors.Is(err, ErrInvalidJobID) {
			t.Fatalf("expected invalid id error, got %v", err)
		}

		service = NewService(&jobsServiceRepoMock{
			getJobByIDFn: func(id int) (JobModel, error) { return JobModel{}, sql.ErrNoRows },
		}, nil)
		if _, err := service.GetStepsByJobID(2); !errors.Is(err, ErrJobNotFound) {
			t.Fatalf("expected job not found error, got %v", err)
		}
	})

	t.Run("GetStepsByJobID returns repository and mapping errors", func(t *testing.T) {
		stepErr := errors.New("step lookup failed")
		service := NewService(&jobsServiceRepoMock{
			getJobByIDFn:    func(id int) (JobModel, error) { return JobModel{ID: id}, nil },
			getStepsByJobFn: func(jobID int) ([]StepModel, error) { return nil, stepErr },
		}, nil)
		if _, err := service.GetStepsByJobID(1); !errors.Is(err, stepErr) {
			t.Fatalf("expected step repository error, got %v", err)
		}

		service = NewService(&jobsServiceRepoMock{
			getJobByIDFn: func(id int) (JobModel, error) { return JobModel{ID: id}, nil },
			getStepsByJobFn: func(jobID int) ([]StepModel, error) {
				return []StepModel{{ID: 1, JobID: jobID, DependsOn: []byte(`[`)}}, nil
			},
		}, nil)
		if _, err := service.GetStepsByJobID(1); err == nil {
			t.Fatalf("expected step mapping error")
		}
	})

	t.Run("CancelJob handles terminal states, missing jobs and transaction path", func(t *testing.T) {
		service := NewService(&jobsServiceRepoMock{}, nil)
		if err := service.CancelJob(0); !errors.Is(err, ErrInvalidJobID) {
			t.Fatalf("expected invalid id error, got %v", err)
		}

		service = NewService(&jobsServiceRepoMock{
			getJobByIDFn: func(id int) (JobModel, error) { return JobModel{}, sql.ErrNoRows },
		}, nil)
		if err := service.CancelJob(1); !errors.Is(err, ErrJobNotFound) {
			t.Fatalf("expected not found error, got %v", err)
		}

		called := false
		service = NewService(&jobsServiceRepoMock{
			getJobByIDFn: func(id int) (JobModel, error) { return JobModel{ID: id, Status: "completed"}, nil },
			cancelActiveJobFn: func(jobID int) (bool, error) {
				called = true
				return true, nil
			},
		}, nil)
		if err := service.CancelJob(1); err != nil {
			t.Fatalf("expected terminal job cancel to succeed, got %v", err)
		}
		if called {
			t.Fatalf("expected terminal jobs to skip update")
		}

		service = NewService(&jobsServiceRepoMock{
			getJobByIDFn:      func(id int) (JobModel, error) { return JobModel{ID: id, Status: "running"}, nil },
			cancelActiveJobFn: func(jobID int) (bool, error) { return false, nil },
		}, nil)
		if err := service.CancelJob(9); err != nil {
			t.Fatalf("expected success when the job became terminal before the cancel, got %v", err)
		}

		cancelFailure := errors.New("cancel failed")
		service = NewService(&jobsServiceRepoMock{
			getJobByIDFn:      func(id int) (JobModel, error) { return JobModel{ID: id, Status: "queued"}, nil },
			cancelActiveJobFn: func(jobID int) (bool, error) { return false, cancelFailure },
		}, nil)
		if err := service.CancelJob(9); !errors.Is(err, cancelFailure) {
			t.Fatalf("expected repository error, got %v", err)
		}
	})

	t.Run("helpers decode and calculate progress branches", func(t *testing.T) {
		if scope, err := decodeJSONMap(nil); err != nil || len(scope) != 0 {
			t.Fatalf("expected empty scope without error, got %#v / %v", scope, err)
		}
		if _, err := decodeJSONMap([]byte(`{`)); err == nil {
			t.Fatalf("expected invalid scope json error")
		}

		progress := calculateProgress([]StepModel{
			{Status: "completed"},
			{Status: "running"},
			{Status: "failed"},
			{Status: "skipped"},
			{Status: "canceled"},
		})
		if progress.CompletedSteps != 1 || progress.RunningSteps != 1 || progress.FailedSteps != 1 || progress.SkippedSteps != 1 || progress.CanceledSteps != 1 {
			t.Fatalf("unexpected progress counters: %+v", progress)
		}
		if progress.Progress != 60 {
			t.Fatalf("expected progress 60, got %d", progress.Progress)
		}
	})
}

type jobsServiceRepoMockWithContext struct {
	jobsServiceRepoMock
	dbContext *database.DbContext
}

func (m *jobsServiceRepoMockWithContext) GetDbContext() *database.DbContext {
	return m.dbContext
}

func TestCalculateProgressIncludesRunningStepProgress(t *testing.T) {
	cases := []struct {
		name     string
		steps    []StepModel
		expected int
	}{
		{"no steps", nil, 0},
		{"single running step at 40", []StepModel{{Status: "running", Progress: 40}}, 40},
		{"one completed and one running at 50", []StepModel{{Status: "completed", Progress: 100}, {Status: "running", Progress: 50}}, 75},
		{"all completed", []StepModel{{Status: "completed"}, {Status: "completed"}}, 100},
		{"failed step contributes nothing", []StepModel{{Status: "failed", Progress: 80}, {Status: "completed"}}, 50},
		{"running progress above 100 is clamped", []StepModel{{Status: "running", Progress: 250}}, 100},
		{"rounds down", []StepModel{{Status: "running", Progress: 50}, {Status: "pending"}, {Status: "pending"}}, 16},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := calculateProgress(testCase.steps).Progress; got != testCase.expected {
				t.Fatalf("expected %d, got %d", testCase.expected, got)
			}
		})
	}
}

func TestJobsServiceCancelJobLeavesTerminalStatusesUntouched(t *testing.T) {
	for _, terminalStatus := range []string{"completed", "failed", "canceled", "partial_fail"} {
		t.Run(terminalStatus, func(t *testing.T) {
			wasUpdated := false
			service := NewService(&jobsServiceRepoMock{
				getJobByIDFn: func(id int) (JobModel, error) { return JobModel{ID: id, Status: terminalStatus}, nil },
				cancelActiveJobFn: func(jobID int) (bool, error) {
					wasUpdated = true
					return true, nil
				},
			}, nil)
			if err := service.CancelJob(1); err != nil {
				t.Fatalf("expected success cancelling %s job, got %v", terminalStatus, err)
			}
			if wasUpdated {
				t.Fatalf("expected %s job to be left untouched", terminalStatus)
			}
		})
	}
}

func TestJobsServiceListJobsLoadsStepsInSingleBatch(t *testing.T) {
	now := time.Now()
	jobModels := []JobModel{
		{ID: 1, Type: "upload_process", Priority: "high", Scope: []byte(`{"path":"/x"}`), Status: "running", CreatedAt: now},
		{ID: 2, Type: "startup_scan", Priority: "low", Scope: []byte(`{"root":"/data"}`), Status: "failed", CreatedAt: now},
		{ID: 3, Type: "upload_process", Priority: "low", Scope: []byte(`{"path":"/y"}`), Status: "queued", CreatedAt: now},
	}
	failureText := "boom"
	stepsByJobID := map[int][]StepModel{
		1: {
			{ID: 10, JobID: 1, Type: "checksum", Status: "completed", Progress: 100, CreatedAt: now},
			{ID: 11, JobID: 1, Type: "metadata", Status: "running", Progress: 40, CreatedAt: now},
		},
		2: {
			{ID: 20, JobID: 2, Type: "checksum", Status: "failed", LastError: failureText, CreatedAt: now},
		},
	}

	batchCalls := 0
	perJobCalls := 0
	var batchJobIDs []int
	repository := &jobsServiceRepoMock{
		listJobsFn: func(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobModel], error) {
			return utils.PaginationResponse[JobModel]{Items: jobModels}, nil
		},
		getJobByIDFn: func(id int) (JobModel, error) {
			for _, model := range jobModels {
				if model.ID == id {
					return model, nil
				}
			}
			return JobModel{}, sql.ErrNoRows
		},
		getStepsByJobFn: func(jobID int) ([]StepModel, error) {
			perJobCalls++
			return stepsByJobID[jobID], nil
		},
		getStepsBatchFn: func(jobIDs []int) (map[int][]StepModel, error) {
			batchCalls++
			batchJobIDs = jobIDs
			selected := map[int][]StepModel{}
			for _, jobID := range jobIDs {
				if stepModels, ok := stepsByJobID[jobID]; ok {
					selected[jobID] = stepModels
				}
			}
			return selected, nil
		},
	}
	service := NewService(repository, nil)

	page, err := service.ListJobs(JobFilter{}, 1, 20)
	if err != nil {
		t.Fatalf("ListJobs returned error: %v", err)
	}
	if batchCalls != 1 || perJobCalls != 0 {
		t.Fatalf("expected one batch call and no per-job calls, got %d and %d", batchCalls, perJobCalls)
	}
	if len(batchJobIDs) != 3 || batchJobIDs[0] != 1 || batchJobIDs[1] != 2 || batchJobIDs[2] != 3 {
		t.Fatalf("unexpected batch job ids %v", batchJobIDs)
	}

	for index, model := range jobModels {
		singleJob, singleErr := service.GetJobByID(model.ID)
		if singleErr != nil {
			t.Fatalf("GetJobByID(%d) returned error: %v", model.ID, singleErr)
		}
		if !reflect.DeepEqual(page.Items[index], singleJob) {
			t.Fatalf("job %d differs between list and single path:\nlist:   %+v\nsingle: %+v", model.ID, page.Items[index], singleJob)
		}
	}
}

func TestJobsServiceListJobsSkipsStepsQueryOnEmptyPage(t *testing.T) {
	batchCalls := 0
	service := NewService(&jobsServiceRepoMock{
		listJobsFn: func(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobModel], error) {
			return utils.PaginationResponse[JobModel]{}, nil
		},
		getStepsBatchFn: func(jobIDs []int) (map[int][]StepModel, error) {
			batchCalls++
			return nil, nil
		},
	}, nil)

	page, err := service.ListJobs(JobFilter{}, 1, 20)
	if err != nil {
		t.Fatalf("ListJobs returned error: %v", err)
	}
	if len(page.Items) != 0 || batchCalls != 0 {
		t.Fatalf("expected empty page without steps query, got %d items and %d calls", len(page.Items), batchCalls)
	}
}
