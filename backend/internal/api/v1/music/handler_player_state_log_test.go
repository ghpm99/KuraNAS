package music

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/logger"

	"github.com/gin-gonic/gin"
)

type playerStateFailingServiceMock struct {
	musicHandlerServiceMock
	err error
}

func (m *playerStateFailingServiceMock) GetPlayerState(clientID string) (PlayerStateDto, error) {
	return PlayerStateDto{}, m.err
}

type applogWritingLoggerMock struct {
	musicLoggerMock
}

func (m *applogWritingLoggerMock) CompleteWithErrorLog(log logger.LoggerModel, err error) error {
	applog.Error("operation failed", "error", err.Error(), "stack", "trace")
	return nil
}

func getPlayerStateCapturingLog(t *testing.T, serviceErr error) (*httptest.ResponseRecorder, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	var capturedLog bytes.Buffer
	applog.Setup(applog.Options{Writer: &capturedLog, Level: slog.LevelDebug})

	handler := NewHandler(&playerStateFailingServiceMock{err: serviceErr}, nil, &musicRecentServiceMock{}, &applogWritingLoggerMock{})
	router := gin.New()
	router.GET("/music/player-state/", handler.GetPlayerStateHandler)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/music/player-state/", nil))
	return recorder, capturedLog.String()
}

func TestGetPlayerStateWithoutSavedStateIsNotLoggedAsError(t *testing.T) {
	recorder, capturedLog := getPlayerStateCapturingLog(t, fmt.Errorf("falha ao obter player state: %w", sql.ErrNoRows))

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", recorder.Code)
	}
	if strings.Contains(capturedLog, "level=ERROR") || strings.Contains(capturedLog, "stack") {
		t.Fatalf("expected refusal logged as error: %s", capturedLog)
	}
}

func TestGetPlayerStateDatabaseFailureIsLoggedAsError(t *testing.T) {
	recorder, capturedLog := getPlayerStateCapturingLog(t, errors.New("connection refused"))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	if !strings.Contains(capturedLog, "level=ERROR") {
		t.Fatalf("real failure not logged as error: %q", capturedLog)
	}
}
