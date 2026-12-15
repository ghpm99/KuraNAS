package files

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type zipSummaryServiceStub struct {
	ServiceInterface
	requestedIds []int
	summary      DownloadZipSummaryDto
	failure      error
}

func (stub *zipSummaryServiceStub) GetDownloadZipSummary(fileIds []int) (DownloadZipSummaryDto, error) {
	stub.requestedIds = fileIds
	return stub.summary, stub.failure
}

func requestZipSummary(service ServiceInterface, target string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(service, &filesRecentServiceMock{}, &filesLoggerMock{})
	router := gin.New()
	router.GET("/files/download-zip/summary", handler.GetDownloadZipSummaryHandler)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func TestDownloadZipSummaryDecodesIdsLikeTheZipAndAnswersTheTotals(t *testing.T) {
	service := &zipSummaryServiceStub{summary: DownloadZipSummaryDto{FileCount: 1200, TotalSizeBytes: 3 << 30}}

	recorder := requestZipSummary(service, "/files/download-zip/summary?ids=4,7&ids=4,9")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	if !slices.Equal(service.requestedIds, []int{4, 7, 9}) {
		t.Fatalf("expected deduplicated ids [4 7 9], got %v", service.requestedIds)
	}
	var body map[string]int64
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(body) != 2 || body["file_count"] != 1200 || body["total_size_bytes"] != 3<<30 {
		t.Fatalf("unexpected body %v", body)
	}
}

func TestDownloadZipSummaryRefusesInvalidSelectionsLikeTheZip(t *testing.T) {
	for _, target := range []string{
		"/files/download-zip/summary",
		"/files/download-zip/summary?ids=abc",
		"/files/download-zip/summary?ids=" + joinSequentialIds(maxZipDownloadIds+1),
	} {
		service := &zipSummaryServiceStub{}
		if recorder := requestZipSummary(service, target); recorder.Code != http.StatusBadRequest {
			t.Fatalf("%s: expected 400, got %d", target, recorder.Code)
		}
		if service.requestedIds != nil {
			t.Fatalf("%s: the service must not be called", target)
		}
	}
}

func TestDownloadZipSummaryAnswersNotFoundForMissingItems(t *testing.T) {
	recorder := requestZipSummary(&zipSummaryServiceStub{failure: sql.ErrNoRows}, "/files/download-zip/summary?ids=1")

	if recorder.Code != http.StatusNotFound || !strings.Contains(recorder.Body.String(), "ERROR_FILE_NOT_FOUND") {
		t.Fatalf("expected 404 with the translated message, got %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestDownloadZipSummaryServerErrorIsLoggedWithTheRoute(t *testing.T) {
	forensicLog := captureTransferForensicLog(t)

	recorder := requestZipSummary(&zipSummaryServiceStub{failure: errors.New(transferRawFailure)}, "/files/download-zip/summary?ids=1")

	if recorder.Code != http.StatusInternalServerError || strings.Contains(recorder.Body.String(), transferRawFailure) {
		t.Fatalf("expected a translated 500 without the raw error, got %d %s", recorder.Code, recorder.Body.String())
	}
	for _, expectedField := range []string{"path=/files/download-zip/summary", "status=500", transferRawFailure, "stack"} {
		if !strings.Contains(forensicLog.String(), expectedField) {
			t.Fatalf("expected %q in the forensic log, got %s", expectedField, forensicLog.String())
		}
	}
}

func TestDownloadZipSummaryServiceRefusesWhenAnItemIsMissing(t *testing.T) {
	service := &Service{Repository: &filesRepoMock{getDownloadSelectionSummaryFn: func([]int) (DownloadSelectionSummary, error) {
		return DownloadSelectionSummary{FoundItemCount: 1, FileCount: 4, TotalSizeBytes: 40}, nil
	}}}

	if _, err := service.GetDownloadZipSummary([]int{1, 2}); err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
	summary, err := service.GetDownloadZipSummary([]int{1})
	if err != nil || summary.FileCount != 4 || summary.TotalSizeBytes != 40 {
		t.Fatalf("expected the totals, got %+v %v", summary, err)
	}
}

func TestDownloadZipSummaryServiceWrapsRepositoryFailures(t *testing.T) {
	service := &Service{Repository: &filesRepoMock{getDownloadSelectionSummaryFn: func([]int) (DownloadSelectionSummary, error) {
		return DownloadSelectionSummary{}, errors.New("db down")
	}}}

	if _, err := service.GetDownloadZipSummary([]int{1}); err == nil || errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected a wrapped repository error, got %v", err)
	}
}
