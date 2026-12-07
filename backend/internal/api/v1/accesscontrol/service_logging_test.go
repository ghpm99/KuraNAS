package accesscontrol

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func captureFileLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	previous := slog.Default()
	t.Cleanup(func() { slog.SetDefault(previous) })
	var fileLog bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&fileLog, &slog.HandlerOptions{Level: slog.LevelDebug})))
	return &fileLog
}

type unreachableRepository struct {
	*fakeRepository
}

func (r *unreachableRepository) GetAll() ([]AllowedIPModel, error) {
	return nil, errors.New("database unreachable")
}

func TestNewServiceLogsFailedBootLoadWithStack(t *testing.T) {
	fileLog := captureFileLog(t)

	NewService(&unreachableRepository{fakeRepository: newFakeRepository()})

	logged := fileLog.String()
	if !strings.Contains(logged, "initial whitelist load failed") || !strings.Contains(logged, "database unreachable") || !strings.Contains(logged, "stack=") {
		t.Fatalf("expected boot load failure with stack in the file log, got %q", logged)
	}
}

func TestReloadLogsInvalidStoredCIDRWithStack(t *testing.T) {
	fileLog := captureFileLog(t)
	repository := newFakeRepository()
	repository.rows = []AllowedIPModel{{ID: 1, CIDR: "not-a-cidr", Enabled: true}}

	NewService(repository)

	logged := fileLog.String()
	if !strings.Contains(logged, "not-a-cidr") || !strings.Contains(logged, "stack=") {
		t.Fatalf("expected invalid stored cidr with stack in the file log, got %q", logged)
	}
}

func TestHandlerWithoutLogServiceStillLogsFailuresWithStack(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(NewService(&unreachableRepository{fakeRepository: newFakeRepository()}), nil)
	router := gin.New()
	router.GET("/access-control/ips", handler.GetAllowedIPsHandler)
	fileLog := captureFileLog(t)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/access-control/ips", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", recorder.Code)
	}
	logged := fileLog.String()
	if !strings.Contains(logged, "GetAllowedIPs") || !strings.Contains(logged, "database unreachable") || !strings.Contains(logged, "stack=") {
		t.Fatalf("expected list failure with stack in the file log, got %q", logged)
	}
}
