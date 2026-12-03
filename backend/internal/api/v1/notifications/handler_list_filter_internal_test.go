package notifications

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

func TestListNotificationsHandlerRejectsInvalidFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(&handlerServiceMock{})
	router := gin.New()
	router.GET("/notifications", handler.ListNotificationsHandler)

	tests := []struct {
		path        string
		expectedKey string
	}{
		{"/notifications?is_read=maybe", "ERROR_INVALID_NOTIFICATION_IS_READ"},
		{"/notifications?type=bogus", "ERROR_INVALID_NOTIFICATION_TYPE"},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", recorder.Code)
			}
			var body map[string]string
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body["error"] == "" || body["error"] != i18n.GetMessage(tc.expectedKey) {
				t.Fatalf("unexpected error %q", body["error"])
			}
		})
	}
}

func TestListNotificationsHandlerAcceptsEveryValidType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(&handlerServiceMock{})
	router := gin.New()
	router.GET("/notifications", handler.ListNotificationsHandler)

	for _, notificationType := range []string{"info", "success", "warning", "error", "system"} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/notifications?type="+notificationType+"&is_read=false", nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("type %s: expected 200, got %d", notificationType, recorder.Code)
		}
	}
}
