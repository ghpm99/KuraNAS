package video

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

	"github.com/gin-gonic/gin"
)

type playbackStateFailingServiceMock struct {
	videoHandlerServiceMock
	err error
}

func (m *playbackStateFailingServiceMock) GetPlaybackState(clientID string) (PlaybackSessionDto, error) {
	return PlaybackSessionDto{}, m.err
}

func getPlaybackStateCapturingLog(t *testing.T, serviceErr error) (*httptest.ResponseRecorder, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	var capturedLog bytes.Buffer
	applog.Setup(applog.Options{Writer: &capturedLog, Level: slog.LevelDebug})

	handler := NewHandler(&playbackStateFailingServiceMock{err: serviceErr}, &videoFilesServiceMock{}, &videoRecentServiceMock{}, &videoLoggerMock{})
	router := gin.New()
	router.GET("/video/playback/state", handler.GetPlaybackStateHandler)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/video/playback/state", nil))
	return recorder, capturedLog.String()
}

func TestGetPlaybackStateWithoutSavedStateIsNotLoggedAsError(t *testing.T) {
	for _, notFoundErr := range []error{fmt.Errorf("falha ao buscar estado de reproducao: %w", sql.ErrNoRows), ErrPlaybackStateNotFound} {
		recorder, capturedLog := getPlaybackStateCapturingLog(t, notFoundErr)

		if recorder.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", recorder.Code)
		}
		if strings.Contains(capturedLog, "level=ERROR") || strings.Contains(capturedLog, "stack") {
			t.Fatalf("expected refusal logged as error: %s", capturedLog)
		}
	}
}

func TestGetPlaybackStateDatabaseFailureIsLoggedAsError(t *testing.T) {
	recorder, capturedLog := getPlaybackStateCapturingLog(t, errors.New("connection refused"))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	if !strings.Contains(capturedLog, "level=ERROR") {
		t.Fatalf("real failure not logged as error: %q", capturedLog)
	}
}
