package configuration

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

func captureEnvForensicLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	forensicLog := &bytes.Buffer{}
	applog.Setup(applog.Options{Writer: forensicLog})
	t.Cleanup(func() { applog.Setup(applog.Options{}) })
	return forensicLog
}

func assertServerErrorLogged(t *testing.T, logged string, method string, route string, cause string) {
	t.Helper()
	expectedParts := []string{"configuration env: request failed", method, route, "status=500", cause, "goroutine"}
	for _, expectedPart := range expectedParts {
		if !strings.Contains(logged, expectedPart) {
			t.Fatalf("forensic log missing %q:\n%s", expectedPart, logged)
		}
	}
}

func TestEnvLoadFailureReachesForensicLogWithRequestContext(t *testing.T) {
	forensicLog := captureEnvForensicLog(t)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewHandler(&serviceMock{
		getEnvConfigFn: func() (EnvConfigDto, error) { return EnvConfigDto{}, errors.New("env file unreadable") },
	}, &loggerMock{})
	router.GET("/configuration/env", handler.GetEnvConfigHandler)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/configuration/env", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", recorder.Code)
	}
	assertServerErrorLogged(t, forensicLog.String(), "GET", "/configuration/env", "env file unreadable")
}

func TestEnvWriteFailureReachesForensicLogWithRequestContext(t *testing.T) {
	forensicLog := captureEnvForensicLog(t)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewHandler(&serviceMock{
		updateEnvConfigFn: func(UpdateEnvConfigRequest) (EnvConfigDto, error) {
			return EnvConfigDto{}, errors.New("disk full")
		},
	}, &loggerMock{})
	router.PUT("/configuration/env", handler.UpdateEnvConfigHandler)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPut, "/configuration/env", strings.NewReader(`{"changes":{"ENABLE_WORKERS":"true"}}`))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", recorder.Code)
	}
	assertServerErrorLogged(t, forensicLog.String(), "PUT", "/configuration/env", "disk full")
}
