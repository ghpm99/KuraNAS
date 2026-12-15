package documenttext

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func performSearchCountRequest(handler *Handler, rawQuery string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/documents/search/count", handler.CountSearchDocumentsHandler)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/documents/search/count?"+rawQuery, nil))
	return recorder
}

func TestCountSearchDocumentsHandlerReturnsTotalAndPassesParamsToService(t *testing.T) {
	service := &stubService{documentCount: DocumentCountDto{Total: 7}}

	recorder := performSearchCountRequest(NewHandler(service), "q=%20contrato%20&format=pdf&folder_id=9&favorites_only=true&index_state=name_only&modified_from=2026-01-01&modified_to=2026-02-01")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d body %s", recorder.Code, recorder.Body.String())
	}
	var body DocumentCountDto
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.Total != 7 {
		t.Fatalf("unexpected body %s (%v)", recorder.Body.String(), err)
	}
	params := service.gotSearchCount
	if params.Query != "contrato" || params.Filter.Format != GroupPDF || params.FolderID != 9 || !params.Filter.FavoritesOnly || params.Filter.IndexState != StateNameOnly || params.Filter.ModifiedFrom == nil || params.Filter.ModifiedTo == nil {
		t.Fatalf("unexpected params %+v", params)
	}
}

func TestCountSearchDocumentsHandlerRejectsInvalidRequestsWithoutCallingService(t *testing.T) {
	for _, rawQuery := range []string{"q=a", "", "q=contrato&format=exe"} {
		service := &stubService{}
		recorder := performSearchCountRequest(NewHandler(service), rawQuery)
		if recorder.Code != http.StatusBadRequest || service.wasCalled {
			t.Fatalf("%q: status %d, serviceCalled %v", rawQuery, recorder.Code, service.wasCalled)
		}
	}
}

func TestCountSearchDocumentsHandlerUnknownFolderIsNotFound(t *testing.T) {
	recorder := performSearchCountRequest(NewHandler(&stubService{err: ErrFolderNotFound}), "q=contrato&folder_id=9")

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", recorder.Code)
	}
}

func TestCountSearchDocumentsHandlerServiceFailureIsSanitizedInternalError(t *testing.T) {
	recorder := performSearchCountRequest(NewHandler(&stubService{err: errors.New("boom")}), "q=contrato")

	if recorder.Code != http.StatusInternalServerError || strings.Contains(recorder.Body.String(), "boom") {
		t.Fatalf("expected sanitized 500, got %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestCountSearchDocumentsHandlerWithoutServiceIsInternalError(t *testing.T) {
	recorder := performSearchCountRequest(NewHandler(nil), "q=contrato")

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", recorder.Code)
	}
}

func TestCountSearchDocumentsWithoutTermsIsZeroWithoutRepositoryCall(t *testing.T) {
	repository := &recordingRepository{total: 5}

	count, err := NewService(repository).CountSearchDocuments(DocumentSearchCountParams{Query: "   "})

	if err != nil || count.Total != 0 || repository.countSearchCalled {
		t.Fatalf("expected 0 without repository call, got %+v err %v called %v", count, err, repository.countSearchCalled)
	}
}

func TestCountSearchDocumentsUnknownFolderIsNotFound(t *testing.T) {
	repository := &recordingRepository{}

	_, err := NewService(repository).CountSearchDocuments(DocumentSearchCountParams{Query: "termo", FolderID: 4})

	if !errors.Is(err, ErrFolderNotFound) || repository.countSearchCalled {
		t.Fatalf("expected ErrFolderNotFound without count, got %v", err)
	}
}

func TestCountSearchDocumentsMapsTotalAndResolvedFolder(t *testing.T) {
	repository := &recordingRepository{total: 12, folderPath: "/docs", isFolderFound: true}

	count, err := NewService(repository).CountSearchDocuments(DocumentSearchCountParams{Query: "termo", FolderID: 4})

	if err != nil || count.Total != 12 {
		t.Fatalf("unexpected count %+v err %v", count, err)
	}
	if repository.gotCountSearch.FolderPath != buildFolderPathPrefix("/docs") || repository.gotCountSearch.TermPatterns.DrivingPattern == "" {
		t.Fatalf("unexpected query %+v", repository.gotCountSearch)
	}
}

func TestCountSearchDocumentsRepositoryErrorPropagates(t *testing.T) {
	repository := &recordingRepository{err: errors.New("boom")}

	if _, err := NewService(repository).CountSearchDocuments(DocumentSearchCountParams{Query: "termo"}); err == nil {
		t.Fatal("expected repository error")
	}
}
