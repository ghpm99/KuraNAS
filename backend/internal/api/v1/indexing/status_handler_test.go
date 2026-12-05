package indexing

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func getPath(service ServiceInterface, path string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	newHandlerRouter(service).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder
}

func TestScanStatusHandlerReturnsNullsWhenNothingRanYet(t *testing.T) {
	recorder := getPath(&serviceFake{scanStatus: ScanStatusDto{State: ScanStateUpToDate, ScanIntervalHours: 24}}, "/indexing/scan-status")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	body := decodeBody(t, recorder)
	for _, nullField := range []string{"active_job_id", "last_full_scan_at", "last_full_scan_status", "next_scan_at"} {
		value, isPresent := body[nullField]
		if !isPresent || value != nil {
			t.Errorf("%s = %v (present=%v), want null", nullField, value, isPresent)
		}
	}
	if body["state"] != "up_to_date" || body["scan_interval_hours"] != float64(24) {
		t.Errorf("unexpected body: %v", body)
	}
}

func TestScanStatusHandlerReturnsFilledFields(t *testing.T) {
	jobID := 7
	finishedAt := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	nextAt := finishedAt.Add(24 * time.Hour)
	status := "partial_fail"
	recorder := getPath(&serviceFake{scanStatus: ScanStatusDto{
		State: ScanStateIndexing, ActiveJobID: &jobID, LastFullScanAt: &finishedAt,
		LastFullScanStatus: &status, NextScanAt: &nextAt, ScanIntervalHours: 24,
	}}, "/indexing/scan-status")

	body := decodeBody(t, recorder)
	if body["active_job_id"] != float64(7) || body["last_full_scan_at"] != "2026-12-04T10:00:00Z" ||
		body["next_scan_at"] != "2026-12-05T10:00:00Z" || body["last_full_scan_status"] != "partial_fail" {
		t.Errorf("unexpected body: %v", body)
	}
}

func TestScanStatusHandlerReturns500WithTranslatedMessage(t *testing.T) {
	recorder := getPath(&serviceFake{err: errors.New("db down")}, "/indexing/scan-status")

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	if body := decodeBody(t, recorder); body["error"] == "db down" || body["error"] == nil {
		t.Errorf("error leaked or missing: %v", body)
	}
}

func TestPendingStagesHandlerReturnsCounts(t *testing.T) {
	recorder := getPath(&serviceFake{pendingStages: PendingStagesDto{Checksum: 1, Metadata: 2, Thumbnail: 3, DocumentText: 4}}, "/indexing/pending-stages")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	body := decodeBody(t, recorder)
	if body["checksum"] != float64(1) || body["metadata"] != float64(2) || body["thumbnail"] != float64(3) || body["document_text"] != float64(4) {
		t.Errorf("unexpected body: %v", body)
	}
}

func TestPendingStagesHandlerReturns500WithTranslatedMessage(t *testing.T) {
	recorder := getPath(&serviceFake{err: errors.New("db down")}, "/indexing/pending-stages")

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	if body := decodeBody(t, recorder); body["error"] == "db down" || body["error"] == nil {
		t.Errorf("error leaked or missing: %v", body)
	}
}
