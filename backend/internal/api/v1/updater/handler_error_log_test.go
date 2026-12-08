package updater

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

func captureUpdaterForensicLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	forensicLog := &bytes.Buffer{}
	applog.Setup(applog.Options{Writer: forensicLog})
	t.Cleanup(func() { applog.Setup(applog.Options{}) })
	return forensicLog
}

func TestUpdaterServerErrorsReachForensicLogWithRequestContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	failingService := &updaterServiceMock{
		checkFn:    func() (UpdateStatusDto, error) { return UpdateStatusDto{}, errors.New("github unreachable") },
		downloadFn: func() error { return errors.New("rename failed") },
	}
	router := gin.New()
	handler := NewHandler(failingService, &updaterLoggerMock{})
	router.GET("/update/status", handler.GetUpdateStatusHandler)
	router.POST("/update/apply", handler.ApplyUpdateHandler)

	scenarios := []struct {
		method string
		route  string
		cause  string
	}{
		{method: http.MethodGet, route: "/update/status", cause: "github unreachable"},
		{method: http.MethodPost, route: "/update/apply", cause: "rename failed"},
	}
	for _, scenario := range scenarios {
		forensicLog := captureUpdaterForensicLog(t)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(scenario.method, scenario.route, nil))

		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("%s: status = %d", scenario.route, recorder.Code)
		}
		logged := forensicLog.String()
		for _, expectedPart := range []string{"updater: request failed", scenario.method, scenario.route, "status=500", scenario.cause, "goroutine"} {
			if !strings.Contains(logged, expectedPart) {
				t.Fatalf("%s: forensic log missing %q:\n%s", scenario.route, expectedPart, logged)
			}
		}
	}
}
