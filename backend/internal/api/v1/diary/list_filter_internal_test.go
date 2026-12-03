package diary

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

type diaryListFilterCapturingMock struct {
	diaryHandlerServiceMock
	capturedFilter DiaryFilter
}

func (m *diaryListFilterCapturingMock) GetDiary(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryDto], error) {
	m.capturedFilter = filter
	return utils.PaginationResponse[DiaryDto]{Items: []DiaryDto{}}, nil
}

func requestDiaryList(t *testing.T, service ServiceInterface, query string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/diary", NewHandler(service, &diaryLoggerMock{}).GetDiaryHandler)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/diary?"+query, nil))
	return recorder
}

func TestDiaryListFilterCoversWholeDaysInTheServerTimeZone(t *testing.T) {
	originalLocation := time.Local
	time.Local = time.FixedZone("server", -3*60*60)
	defer func() { time.Local = originalLocation }()
	service := &diaryListFilterCapturingMock{}

	recorder := requestDiaryList(t, service, "date_from=2026-12-02&date_to=2026-12-03")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", recorder.Code, recorder.Body.String())
	}
	expectedFrom := time.Date(2026, 12, 2, 0, 0, 0, 0, time.Local)
	expectedBefore := time.Date(2026, 12, 4, 0, 0, 0, 0, time.Local)
	filter := service.capturedFilter
	if !filter.StartedFrom.HasValue || !filter.StartedFrom.Value.Equal(expectedFrom) {
		t.Fatalf("expected started from %v, got %+v", expectedFrom, filter.StartedFrom)
	}
	if !filter.StartedBefore.HasValue || !filter.StartedBefore.Value.Equal(expectedBefore) {
		t.Fatalf("expected started before %v, got %+v", expectedBefore, filter.StartedBefore)
	}
}

func TestDiaryListWithoutDatesHasNoDayFilter(t *testing.T) {
	service := &diaryListFilterCapturingMock{}

	recorder := requestDiaryList(t, service, "page=1")

	if recorder.Code != http.StatusOK || service.capturedFilter.StartedFrom.HasValue || service.capturedFilter.StartedBefore.HasValue {
		t.Fatalf("expected no day filter, got %d %+v", recorder.Code, service.capturedFilter)
	}
}

func TestDiaryListRejectsInvalidDates(t *testing.T) {
	loadDiaryTranslations(t)
	for _, query := range []string{"date_from=03/12/2026", "date_to=2026-13-01", "date_from=2026-12-04&date_to=2026-12-03"} {
		t.Run(query, func(t *testing.T) {
			recorder := requestDiaryList(t, &diaryListFilterCapturingMock{}, query)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d body=%s", recorder.Code, recorder.Body.String())
			}
			if strings.Contains(recorder.Body.String(), `"ERROR_`) {
				t.Fatalf("expected a translated message, got %s", recorder.Body.String())
			}
		})
	}
}
