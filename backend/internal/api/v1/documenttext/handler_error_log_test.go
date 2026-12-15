package documenttext

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nas-go/api/pkg/applog"

	"github.com/gin-gonic/gin"
)

func captureDocumentForensicLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	forensicLog := &bytes.Buffer{}
	applog.Setup(applog.Options{Writer: forensicLog})
	t.Cleanup(func() { applog.Setup(applog.Options{}) })
	return forensicLog
}

func newDocumentErrorRouter(handler *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/documents", handler.ListDocumentsHandler)
	router.GET("/documents/search", handler.SearchDocumentsHandler)
	router.GET("/documents/search/count", handler.CountSearchDocumentsHandler)
	router.GET("/documents/:file_id/index-state", handler.GetIndexStateHandler)
	router.GET("/documents/:file_id/text", handler.GetDocumentTextHandler)
	router.POST("/documents/:file_id/reindex", handler.ReindexDocumentHandler)
	return router
}

func TestDocumentServerErrorsReachForensicLogWithRequestContext(t *testing.T) {
	failingRequests := []struct {
		method    string
		target    string
		routePath string
	}{
		{http.MethodGet, "/documents", "/documents"},
		{http.MethodGet, "/documents/search?q=contrato", "/documents/search"},
		{http.MethodGet, "/documents/search/count?q=contrato", "/documents/search/count"},
		{http.MethodGet, "/documents/7/index-state", "/documents/:file_id/index-state"},
		{http.MethodGet, "/documents/7/text", "/documents/:file_id/text"},
		{http.MethodPost, "/documents/7/reindex", "/documents/:file_id/reindex"},
	}
	for _, failingRequest := range failingRequests {
		forensicLog := captureDocumentForensicLog(t)
		router := newDocumentErrorRouter(NewHandler(&stubService{err: errors.New("database is down")}))

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(failingRequest.method, failingRequest.target, nil))

		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("%s %s: status = %d", failingRequest.method, failingRequest.target, recorder.Code)
		}
		if strings.Contains(recorder.Body.String(), "database is down") {
			t.Fatalf("%s %s: raw error leaked to client: %s", failingRequest.method, failingRequest.target, recorder.Body.String())
		}
		logged := forensicLog.String()
		for _, expectedFragment := range []string{"database is down", "goroutine", failingRequest.method, failingRequest.routePath, "500"} {
			if !strings.Contains(logged, expectedFragment) {
				t.Fatalf("%s %s: forensic log missing %q:\n%s", failingRequest.method, failingRequest.target, expectedFragment, logged)
			}
		}
	}
}

func TestUnavailableDocumentServiceIsLoggedWithRequestContext(t *testing.T) {
	forensicLog := captureDocumentForensicLog(t)
	router := newDocumentErrorRouter(NewHandler(nil))

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/documents/search?q=contrato", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", recorder.Code)
	}
	logged := forensicLog.String()
	if !strings.Contains(logged, "documenttext: service unavailable") || !strings.Contains(logged, "/documents/search") {
		t.Fatalf("forensic log missing unavailable service context:\n%s", logged)
	}
}
