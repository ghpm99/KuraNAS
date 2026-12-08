package jobs

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	queries "nas-go/api/pkg/database/queries/jobs"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
)

type activeJobsCountServiceStub struct {
	ServiceInterface
	countActiveJobsFn func() (ActiveJobsCountDto, error)
}

func (stub activeJobsCountServiceStub) CountActiveJobs() (ActiveJobsCountDto, error) {
	return stub.countActiveJobsFn()
}

type activeJobsCountRepositoryStub struct {
	RepositoryInterface
	activeJobsCount ActiveJobsCountModel
	countErr        error
}

func (stub activeJobsCountRepositoryStub) CountActiveJobs() (ActiveJobsCountModel, error) {
	return stub.activeJobsCount, stub.countErr
}

func serveActiveJobsCount(t *testing.T, service ServiceInterface) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/jobs/active-count", NewHandler(service).GetActiveJobsCountHandler)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/jobs/active-count", nil))
	return recorder
}

func TestActiveJobsCountHandlerAnswersTheCounts(t *testing.T) {
	recorder := serveActiveJobsCount(t, activeJobsCountServiceStub{countActiveJobsFn: func() (ActiveJobsCountDto, error) {
		return ActiveJobsCountDto{Queued: 2, Running: 1, Total: 3}, nil
	}})

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	var decodedCount map[string]int
	if err := json.Unmarshal(recorder.Body.Bytes(), &decodedCount); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if decodedCount["queued"] != 2 || decodedCount["running"] != 1 || decodedCount["total"] != 3 {
		t.Fatalf("unexpected body %v", decodedCount)
	}
}

func TestActiveJobsCountHandlerAnswersTranslatedErrorOnFailure(t *testing.T) {
	recorder := serveActiveJobsCount(t, activeJobsCountServiceStub{countActiveJobsFn: func() (ActiveJobsCountDto, error) {
		return ActiveJobsCountDto{}, errors.New("db down")
	}})

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", recorder.Code)
	}
	if body := recorder.Body.String(); !regexp.MustCompile(`ERROR_COUNT_ACTIVE_JOBS`).MatchString(body) {
		t.Fatalf("expected the translated error key, got %s", body)
	}
}

func TestServiceCountActiveJobsSumsTheTotal(t *testing.T) {
	service := &Service{Repository: activeJobsCountRepositoryStub{activeJobsCount: ActiveJobsCountModel{Queued: 4, Running: 2}}}

	activeJobsCount, err := service.CountActiveJobs()
	if err != nil {
		t.Fatalf("CountActiveJobs: %v", err)
	}
	if activeJobsCount != (ActiveJobsCountDto{Queued: 4, Running: 2, Total: 6}) {
		t.Fatalf("unexpected count %+v", activeJobsCount)
	}
}

func TestServiceCountActiveJobsPropagatesTheError(t *testing.T) {
	service := &Service{Repository: activeJobsCountRepositoryStub{countErr: errors.New("db down")}}

	if _, err := service.CountActiveJobs(); err == nil {
		t.Fatal("expected the repository error")
	}
}

func TestRepositoryCountActiveJobsReadsBothCounts(t *testing.T) {
	repository, mock, db := newJobRepoWithMock(t)
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.CountActiveJobsQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"queued", "running"}).AddRow(3, 1))
	mock.ExpectCommit()

	activeJobsCount, err := repository.CountActiveJobs()
	if err != nil {
		t.Fatalf("CountActiveJobs: %v", err)
	}
	if activeJobsCount != (ActiveJobsCountModel{Queued: 3, Running: 1}) {
		t.Fatalf("unexpected count %+v", activeJobsCount)
	}
}
