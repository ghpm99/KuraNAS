package jobs

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

type jobsHandlerServiceStub struct {
	ServiceInterface
	getJobByIDFn    func(id int) (JobDto, error)
	listJobsFn      func(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobDto], error)
	getJobStepsByFn func(jobID int) ([]StepDto, error)
	cancelJobFn     func(jobID int) error
}

func (s *jobsHandlerServiceStub) GetJobByID(id int) (JobDto, error) {
	if s.getJobByIDFn != nil {
		return s.getJobByIDFn(id)
	}
	return JobDto{}, nil
}

func (s *jobsHandlerServiceStub) ListJobs(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobDto], error) {
	if s.listJobsFn != nil {
		return s.listJobsFn(filter, page, pageSize)
	}
	return utils.PaginationResponse[JobDto]{}, nil
}

func (s *jobsHandlerServiceStub) GetStepsByJobID(jobID int) ([]StepDto, error) {
	if s.getJobStepsByFn != nil {
		return s.getJobStepsByFn(jobID)
	}
	return []StepDto{}, nil
}

func (s *jobsHandlerServiceStub) CancelJob(jobID int) error {
	if s.cancelJobFn != nil {
		return s.cancelJobFn(jobID)
	}
	return nil
}

func TestJobsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("get job success", func(t *testing.T) {
		handler := NewHandler(&jobsHandlerServiceStub{getJobByIDFn: func(id int) (JobDto, error) {
			return JobDto{ID: id, Status: "running"}, nil
		}})

		router := gin.New()
		router.GET("/jobs/:id", handler.GetJobByIDHandler)

		req := httptest.NewRequest(http.MethodGet, "/jobs/10", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})

	t.Run("get job not found", func(t *testing.T) {
		handler := NewHandler(&jobsHandlerServiceStub{getJobByIDFn: func(id int) (JobDto, error) {
			return JobDto{}, ErrJobNotFound
		}})

		router := gin.New()
		router.GET("/jobs/:id", handler.GetJobByIDHandler)

		req := httptest.NewRequest(http.MethodGet, "/jobs/10", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", w.Code)
		}
	})

	t.Run("list jobs", func(t *testing.T) {
		called := false
		handler := NewHandler(&jobsHandlerServiceStub{listJobsFn: func(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobDto], error) {
			called = true
			return utils.PaginationResponse[JobDto]{Items: []JobDto{{ID: 1}}, Pagination: utils.Pagination{Page: page, PageSize: pageSize}}, nil
		}})

		router := gin.New()
		router.GET("/jobs", handler.ListJobsHandler)

		req := httptest.NewRequest(http.MethodGet, "/jobs?page=1&page_size=10&status=running", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		if !called {
			t.Fatalf("expected list jobs to be called")
		}
	})

	t.Run("get steps internal error", func(t *testing.T) {
		handler := NewHandler(&jobsHandlerServiceStub{getJobStepsByFn: func(jobID int) ([]StepDto, error) {
			return nil, errors.New("db")
		}})

		router := gin.New()
		router.GET("/jobs/:id/steps", handler.GetStepsByJobIDHandler)

		req := httptest.NewRequest(http.MethodGet, "/jobs/7/steps", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", w.Code)
		}
	})

	t.Run("cancel job success", func(t *testing.T) {
		handler := NewHandler(&jobsHandlerServiceStub{cancelJobFn: func(jobID int) error {
			return nil
		}})

		router := gin.New()
		router.POST("/jobs/:id/cancel", handler.CancelJobHandler)

		req := httptest.NewRequest(http.MethodPost, "/jobs/7/cancel", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})

	t.Run("invalid params and service branches", func(t *testing.T) {
		router := gin.New()

		invalidHandler := NewHandler(&jobsHandlerServiceStub{})
		router.GET("/jobs/:id", invalidHandler.GetJobByIDHandler)
		router.GET("/jobs/:id/steps", invalidHandler.GetStepsByJobIDHandler)
		router.POST("/jobs/:id/cancel", invalidHandler.CancelJobHandler)
		router.GET("/jobs", invalidHandler.ListJobsHandler)

		req := httptest.NewRequest(http.MethodGet, "/jobs/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid job id, got %d", w.Code)
		}

		req = httptest.NewRequest(http.MethodGet, "/jobs/abc/steps", nil)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid steps job id, got %d", w.Code)
		}

		req = httptest.NewRequest(http.MethodPost, "/jobs/abc/cancel", nil)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid cancel job id, got %d", w.Code)
		}

		req = httptest.NewRequest(http.MethodGet, "/jobs?page=bad", nil)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid page, got %d", w.Code)
		}

		req = httptest.NewRequest(http.MethodGet, "/jobs?page=1&page_size=bad", nil)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid page size, got %d", w.Code)
		}
	})

	t.Run("service error mappings", func(t *testing.T) {
		router := gin.New()
		handler := NewHandler(&jobsHandlerServiceStub{
			getJobByIDFn: func(id int) (JobDto, error) { return JobDto{}, errors.New("boom") },
			listJobsFn: func(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobDto], error) {
				return utils.PaginationResponse[JobDto]{}, errors.New("boom")
			},
			getJobStepsByFn: func(jobID int) ([]StepDto, error) { return nil, ErrJobNotFound },
			cancelJobFn:     func(jobID int) error { return ErrJobNotFound },
		})
		router.GET("/jobs/:id", handler.GetJobByIDHandler)
		router.GET("/jobs", handler.ListJobsHandler)
		router.GET("/jobs/:id/steps", handler.GetStepsByJobIDHandler)
		router.POST("/jobs/:id/cancel", handler.CancelJobHandler)

		req := httptest.NewRequest(http.MethodGet, "/jobs/9", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500 for get job error, got %d", w.Code)
		}

		req = httptest.NewRequest(http.MethodGet, "/jobs?page=1&page_size=10&type=startup_scan&priority=high", nil)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500 for list jobs error, got %d", w.Code)
		}

		req = httptest.NewRequest(http.MethodGet, "/jobs/9/steps", nil)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for missing steps job, got %d", w.Code)
		}

		req = httptest.NewRequest(http.MethodPost, "/jobs/9/cancel", nil)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for missing cancel job, got %d", w.Code)
		}
	})
}

func TestListJobsHandlerRejectsInvalidParams(t *testing.T) {
	gin.SetMode(gin.TestMode)
	invalidQueries := map[string]string{
		"status":   "status=bogus",
		"type":     "type=bogus",
		"priority": "priority=bogus",
		"sort":     "sort=name",
		"order":    "sort=created_at&order=sideways",
	}

	for name, rawQuery := range invalidQueries {
		t.Run(name, func(t *testing.T) {
			isServiceCalled := false
			handler := NewHandler(&jobsHandlerServiceStub{listJobsFn: func(JobFilter, int, int) (utils.PaginationResponse[JobDto], error) {
				isServiceCalled = true
				return utils.PaginationResponse[JobDto]{}, nil
			}})
			router := gin.New()
			router.GET("/jobs", handler.ListJobsHandler)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/jobs?"+rawQuery, nil))

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", recorder.Code)
			}
			expectedMessageKey := "ERROR_JOB_INVALID_" + strings.ToUpper(name)
			if !strings.Contains(recorder.Body.String(), i18n.GetMessage(expectedMessageKey)) {
				t.Fatalf("expected message for %s, got %s", expectedMessageKey, recorder.Body.String())
			}
			if isServiceCalled {
				t.Fatalf("service must not be called on invalid params")
			}
		})
	}
}

func TestListJobsHandlerPassesSortToFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var receivedFilter JobFilter
	handler := NewHandler(&jobsHandlerServiceStub{listJobsFn: func(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobDto], error) {
		receivedFilter = filter
		return utils.PaginationResponse[JobDto]{}, nil
	}})
	router := gin.New()
	router.GET("/jobs", handler.ListJobsHandler)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/jobs?sort=created_at&order=asc", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	if !receivedFilter.IsChronological || !receivedFilter.IsAscending {
		t.Fatalf("expected chronological ascending filter, got %+v", receivedFilter)
	}
}

func TestJobsHandlerExposesPresentationKeysInListAndDetail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	presentedJob := JobDto{ID: 3, Type: "backup_run", TypeLabel: "Backup", TargetLabel: "/fotos", Retryable: true}
	handler := NewHandler(&jobsHandlerServiceStub{
		getJobByIDFn: func(int) (JobDto, error) { return presentedJob, nil },
		listJobsFn: func(JobFilter, int, int) (utils.PaginationResponse[JobDto], error) {
			return utils.PaginationResponse[JobDto]{Items: []JobDto{presentedJob}}, nil
		},
	})
	router := gin.New()
	router.GET("/jobs", handler.ListJobsHandler)
	router.GET("/jobs/:id", handler.GetJobByIDHandler)

	detail := httptest.NewRecorder()
	router.ServeHTTP(detail, httptest.NewRequest(http.MethodGet, "/jobs/3", nil))
	list := httptest.NewRecorder()
	router.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/jobs", nil))

	for name, body := range map[string]string{"detail": detail.Body.String(), "list": list.Body.String()} {
		for _, expected := range []string{`"type_label":"Backup"`, `"target_label":"/fotos"`, `"retryable":true`} {
			if !strings.Contains(body, expected) {
				t.Fatalf("%s response missing %s: %s", name, expected, body)
			}
		}
	}
}
