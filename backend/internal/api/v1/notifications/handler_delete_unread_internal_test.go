package notifications

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type deleteUnreadServiceStub struct {
	handlerServiceMock
	mutationErr       error
	deletedReadCount  int
	deletedNotifiedID int
	deleteReadCalled  bool
}

func (stub *deleteUnreadServiceStub) MarkAsUnread(id int) error { return stub.mutationErr }
func (stub *deleteUnreadServiceStub) DeleteNotification(id int) error {
	stub.deletedNotifiedID = id
	return stub.mutationErr
}
func (stub *deleteUnreadServiceStub) DeleteReadNotifications() (int, error) {
	stub.deleteReadCalled = true
	return stub.deletedReadCount, stub.mutationErr
}

func newDeleteUnreadRouter(stub *deleteUnreadServiceStub) *gin.Engine {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(stub)
	router := gin.New()
	router.PUT("/notifications/:id/read", handler.MarkAsReadHandler)
	router.PUT("/notifications/:id/unread", handler.MarkAsUnreadHandler)
	router.PUT("/notifications/read-all", handler.MarkAllAsReadHandler)
	router.DELETE("/notifications/read", handler.DeleteReadNotificationsHandler)
	router.DELETE("/notifications/:id", handler.DeleteNotificationHandler)
	return router
}

func performRequest(router *gin.Engine, method string, path string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
	return recorder
}

func TestDeleteNotificationHandlerReturnsNoContent(t *testing.T) {
	stub := &deleteUnreadServiceStub{}
	recorder := performRequest(newDeleteUnreadRouter(stub), http.MethodDelete, "/notifications/7")

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", recorder.Code)
	}
	if recorder.Body.Len() != 0 {
		t.Fatalf("expected empty body, got %s", recorder.Body.String())
	}
	if stub.deletedNotifiedID != 7 {
		t.Fatalf("expected id 7, got %d", stub.deletedNotifiedID)
	}
}

func TestDeleteReadRouteIsNotCapturedByIDRoute(t *testing.T) {
	stub := &deleteUnreadServiceStub{deletedReadCount: 14}
	recorder := performRequest(newDeleteUnreadRouter(stub), http.MethodDelete, "/notifications/read")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", recorder.Code, recorder.Body.String())
	}
	if !stub.deleteReadCalled {
		t.Fatal("expected DeleteReadNotifications to be called")
	}
	var body map[string]int
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if body["deleted"] != 14 {
		t.Fatalf("expected deleted=14, got %v", body)
	}
}

func TestMarkAsUnreadHandlerReturnsOk(t *testing.T) {
	recorder := performRequest(newDeleteUnreadRouter(&deleteUnreadServiceStub{}), http.MethodPut, "/notifications/3/unread")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if body["message"] != "ok" {
		t.Fatalf("unexpected body %v", body)
	}
}

func TestMutationHandlersMapErrors(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		err    error
		code   int
	}{
		{"delete not found", http.MethodDelete, "/notifications/1", ErrNotificationNotFound, http.StatusNotFound},
		{"unread not found", http.MethodPut, "/notifications/1/unread", ErrNotificationNotFound, http.StatusNotFound},
		{"delete invalid id from service", http.MethodDelete, "/notifications/0", ErrInvalidNotificationID, http.StatusBadRequest},
		{"unread invalid id from service", http.MethodPut, "/notifications/0/unread", ErrInvalidNotificationID, http.StatusBadRequest},
		{"delete internal", http.MethodDelete, "/notifications/1", errors.New("boom"), http.StatusInternalServerError},
		{"unread internal", http.MethodPut, "/notifications/1/unread", errors.New("boom"), http.StatusInternalServerError},
		{"delete read internal", http.MethodDelete, "/notifications/read", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := performRequest(newDeleteUnreadRouter(&deleteUnreadServiceStub{mutationErr: tc.err}), tc.method, tc.path)
			if recorder.Code != tc.code {
				t.Fatalf("expected %d, got %d, body=%s", tc.code, recorder.Code, recorder.Body.String())
			}
			if tc.code != http.StatusInternalServerError && recorder.Body.Len() == 0 {
				t.Fatal("expected error body")
			}
		})
	}
}

func TestInvalidIDWritesSingleResponse(t *testing.T) {
	paths := []struct{ method, path string }{
		{http.MethodDelete, "/notifications/abc"},
		{http.MethodPut, "/notifications/abc/unread"},
		{http.MethodPut, "/notifications/abc/read"},
	}

	for _, tc := range paths {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			recorder := performRequest(newDeleteUnreadRouter(&deleteUnreadServiceStub{}), tc.method, tc.path)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", recorder.Code)
			}
			var body map[string]string
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("body must be a single json object, got %q: %v", recorder.Body.String(), err)
			}
			if body["error"] == "" {
				t.Fatalf("expected error message, got %v", body)
			}
		})
	}
}
