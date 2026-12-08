package jobs

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type retryLauncherSpy struct {
	launchedJob   JobModel
	launchedSteps []StepModel
	launchCount   int
	newJobID      int
	launchErr     error
}

func (spy *retryLauncherSpy) LaunchRetry(failedJob JobModel, failedSteps []StepModel) (int, error) {
	spy.launchCount++
	spy.launchedJob = failedJob
	spy.launchedSteps = failedSteps
	return spy.newJobID, spy.launchErr
}

func newRetryServiceUnderTest(jobsByID map[int]JobModel, steps []StepModel, launcher JobRetryLauncher) ServiceInterface {
	return NewServiceWithRetryLauncher(&jobsServiceRepoMock{
		getJobByIDFn: func(id int) (JobModel, error) {
			jobModel, exists := jobsByID[id]
			if !exists {
				return JobModel{}, sql.ErrNoRows
			}
			return jobModel, nil
		},
		getStepsByJobFn: func(jobID int) ([]StepModel, error) { return steps, nil },
	}, nil, nil, launcher)
}

func TestServiceRetryJob(t *testing.T) {
	failedSteps := []StepModel{{ID: 1, Type: "backup_run", Status: "failed", MaxAttempts: 1}}

	t.Run("invalid id", func(t *testing.T) {
		service := newRetryServiceUnderTest(nil, nil, &retryLauncherSpy{})
		if _, err := service.RetryJob(0); !errors.Is(err, ErrInvalidJobID) {
			t.Fatalf("expected ErrInvalidJobID, got %v", err)
		}
	})

	t.Run("missing job", func(t *testing.T) {
		service := newRetryServiceUnderTest(map[int]JobModel{}, nil, &retryLauncherSpy{})
		if _, err := service.RetryJob(5); !errors.Is(err, ErrJobNotFound) {
			t.Fatalf("expected ErrJobNotFound, got %v", err)
		}
	})

	t.Run("job not failed", func(t *testing.T) {
		launcher := &retryLauncherSpy{}
		service := newRetryServiceUnderTest(map[int]JobModel{5: {ID: 5, Type: "backup_run", Status: "completed", Scope: []byte(`{}`)}}, failedSteps, launcher)
		if _, err := service.RetryJob(5); !errors.Is(err, ErrJobNotRetryable) {
			t.Fatalf("expected ErrJobNotRetryable, got %v", err)
		}
		if launcher.launchCount != 0 {
			t.Fatal("launcher must not run for a job that did not fail")
		}
	})

	t.Run("type not retryable", func(t *testing.T) {
		launcher := &retryLauncherSpy{}
		service := newRetryServiceUnderTest(map[int]JobModel{5: {ID: 5, Type: "takeout_import", Status: "failed", Scope: []byte(`{}`)}}, failedSteps, launcher)
		if _, err := service.RetryJob(5); !errors.Is(err, ErrJobNotRetryable) {
			t.Fatalf("expected ErrJobNotRetryable, got %v", err)
		}
		if launcher.launchCount != 0 {
			t.Fatal("launcher must not run for a non retryable type")
		}
	})

	t.Run("launcher error propagates", func(t *testing.T) {
		launcher := &retryLauncherSpy{launchErr: errors.New("boom")}
		service := newRetryServiceUnderTest(map[int]JobModel{5: {ID: 5, Type: "backup_run", Status: "failed", Scope: []byte(`{}`)}}, failedSteps, launcher)
		if _, err := service.RetryJob(5); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("failed retryable job returns the new job", func(t *testing.T) {
		launcher := &retryLauncherSpy{newJobID: 9}
		jobsByID := map[int]JobModel{
			5: {ID: 5, Type: "reindex_folder", Priority: "normal", Status: "failed", Scope: []byte(`{"reindex_key":"all"}`)},
			9: {ID: 9, Type: "reindex_folder", Priority: "normal", Status: "queued", Scope: []byte(`{"reindex_key":"all"}`)},
		}
		service := newRetryServiceUnderTest(jobsByID, failedSteps, launcher)

		newJob, err := service.RetryJob(5)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if newJob.ID != 9 || newJob.Type != "reindex_folder" || newJob.Status != "queued" {
			t.Fatalf("unexpected new job: %+v", newJob)
		}
		if launcher.launchedJob.ID != 5 || len(launcher.launchedSteps) != 1 {
			t.Fatalf("launcher received the wrong source: %+v", launcher.launchedJob)
		}
	})
}

func TestRetryJobHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	buildRouter := func(retryJobFn func(jobID int) (JobDto, error)) *gin.Engine {
		router := gin.New()
		router.POST("/jobs/:id/retry", NewHandler(&retryServiceStub{retryJobFn: retryJobFn}).RetryJobHandler)
		return router
	}
	post := func(router *gin.Engine, path string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, path, nil))
		return recorder
	}

	t.Run("created returns the new job dto", func(t *testing.T) {
		router := buildRouter(func(jobID int) (JobDto, error) {
			return JobDto{ID: 40, Type: "backup_run", Status: "queued", Retryable: false}, nil
		})
		recorder := post(router, "/jobs/3/retry")
		if recorder.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d", recorder.Code)
		}
		body := JobDto{}
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.ID != 40 || body.Type != "backup_run" || body.Status != "queued" {
			t.Fatalf("unexpected body: %+v", body)
		}
	})

	t.Run("status mapping", func(t *testing.T) {
		cases := []struct {
			name         string
			path         string
			serviceError error
			expectedCode int
		}{
			{"missing job", "/jobs/3/retry", ErrJobNotFound, http.StatusNotFound},
			{"not retryable", "/jobs/3/retry", ErrJobNotRetryable, http.StatusConflict},
			{"invalid id from service", "/jobs/3/retry", ErrInvalidJobID, http.StatusBadRequest},
			{"unparsable id", "/jobs/abc/retry", nil, http.StatusBadRequest},
			{"unexpected error", "/jobs/3/retry", errors.New("boom"), http.StatusInternalServerError},
		}
		for _, testCase := range cases {
			t.Run(testCase.name, func(t *testing.T) {
				router := buildRouter(func(jobID int) (JobDto, error) { return JobDto{}, testCase.serviceError })
				recorder := post(router, testCase.path)
				if recorder.Code != testCase.expectedCode {
					t.Fatalf("expected %d, got %d", testCase.expectedCode, recorder.Code)
				}
				errorBody := map[string]string{}
				if err := json.Unmarshal(recorder.Body.Bytes(), &errorBody); err != nil || errorBody["error"] == "" {
					t.Fatalf("expected error message body, got %s", recorder.Body.String())
				}
			})
		}
	})
}

type retryServiceStub struct {
	ServiceInterface
	retryJobFn func(jobID int) (JobDto, error)
}

func (stub *retryServiceStub) RetryJob(jobID int) (JobDto, error) { return stub.retryJobFn(jobID) }

func (stub *retryServiceStub) CountActiveJobs() (ActiveJobsCountDto, error) {
	return ActiveJobsCountDto{}, nil
}
