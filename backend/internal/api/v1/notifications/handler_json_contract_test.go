package notifications

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

type populatedNotificationService struct {
	handlerServiceMock
}

func populatedNotificationDto(id int) NotificationDto {
	targetType := "job"
	targetID := "12"
	return NotificationDto{
		ID:         id,
		Type:       "info",
		Title:      "titulo",
		Message:    "mensagem",
		Metadata:   map[string]any{"job_id": 12},
		IsRead:     false,
		CreatedAt:  time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC),
		GroupKey:   "job:12",
		GroupCount: 2,
		IsGrouped:  true,
		TargetType: &targetType,
		TargetID:   &targetID,
	}
}

func (populatedNotificationService) GetNotificationByID(id int) (NotificationDto, error) {
	return populatedNotificationDto(id), nil
}

func (populatedNotificationService) ListNotifications(NotificationFilter, int, int) (utils.PaginationResponse[NotificationDto], error) {
	return utils.PaginationResponse[NotificationDto]{
		Items:      []NotificationDto{populatedNotificationDto(1)},
		Pagination: utils.Pagination{Page: 1, PageSize: 20},
	}, nil
}

func (populatedNotificationService) DeleteReadNotifications() (int, error) { return 4, nil }

var notificationItemShape = map[string]string{
	"id":          "number",
	"type":        "string",
	"title":       "string",
	"message":     "string",
	"metadata":    "object",
	"is_read":     "boolean",
	"created_at":  "string",
	"group_key":   "string",
	"group_count": "number",
	"is_grouped":  "boolean",
	"target_type": "string",
	"target_id":   "string",
}

var paginationShape = map[string]string{
	"page":      "number",
	"page_size": "number",
	"has_next":  "boolean",
	"has_prev":  "boolean",
}

func jsonTypeName(value any) string {
	switch value.(type) {
	case nil:
		return "null"
	case float64:
		return "number"
	case string:
		return "string"
	case bool:
		return "boolean"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return "unknown"
}

func decodeJSONObject(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var object map[string]any
	if err := json.Unmarshal(body, &object); err != nil {
		t.Fatalf("body is not a JSON object: %s (err %v)", body, err)
	}
	return object
}

func assertObjectShape(t *testing.T, label string, object map[string]any, expectedShape map[string]string) {
	t.Helper()
	actualShape := map[string]string{}
	for key, value := range object {
		actualShape[key] = jsonTypeName(value)
	}
	if !reflect.DeepEqual(actualShape, expectedShape) {
		t.Fatalf("%s shape mismatch:\n got  %v\n want %v", label, actualShape, expectedShape)
	}
}

func newContractRouter(service ServiceInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(service)
	router := gin.New()
	router.GET("/notifications", handler.ListNotificationsHandler)
	router.GET("/notifications/unread-count", handler.GetUnreadCountHandler)
	router.PUT("/notifications/read-all", handler.MarkAllAsReadHandler)
	router.DELETE("/notifications/read", handler.DeleteReadNotificationsHandler)
	router.GET("/notifications/:id", handler.GetNotificationByIDHandler)
	router.PUT("/notifications/:id/read", handler.MarkAsReadHandler)
	router.PUT("/notifications/:id/unread", handler.MarkAsUnreadHandler)
	router.DELETE("/notifications/:id", handler.DeleteNotificationHandler)
	return router
}

func requestContract(router *gin.Engine, method string, path string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
	return recorder
}

func TestNotificationsContractListEnvelopeAndItemKeys(t *testing.T) {
	router := newContractRouter(&populatedNotificationService{})

	recorder := requestContract(router, http.MethodGet, "/notifications")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	envelope := decodeJSONObject(t, recorder.Body.Bytes())
	assertObjectShape(t, "list envelope", envelope, map[string]string{"items": "array", "pagination": "object", "next_cursor": "null"})
	assertObjectShape(t, "pagination", envelope["pagination"].(map[string]any), paginationShape)
	items := envelope["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	assertObjectShape(t, "list item", items[0].(map[string]any), notificationItemShape)
}

type hasNextNotificationService struct {
	handlerServiceMock
}

func (hasNextNotificationService) ListNotifications(NotificationFilter, int, int) (utils.PaginationResponse[NotificationDto], error) {
	return utils.PaginationResponse[NotificationDto]{
		Items:      []NotificationDto{populatedNotificationDto(7)},
		Pagination: utils.Pagination{Page: 1, PageSize: 1, HasNext: true},
	}, nil
}

func TestNotificationsContractNextCursorKeysWhenHasNext(t *testing.T) {
	router := newContractRouter(&hasNextNotificationService{})

	envelope := decodeJSONObject(t, requestContract(router, http.MethodGet, "/notifications").Body.Bytes())

	assertObjectShape(t, "list envelope", envelope, map[string]string{"items": "array", "pagination": "object", "next_cursor": "object"})
	assertObjectShape(t, "next cursor", envelope["next_cursor"].(map[string]any), map[string]string{"created_at": "string", "id": "number"})
}

func TestNotificationsContractCursorModeKeepsEnvelopeAndIgnoresPage(t *testing.T) {
	router := newContractRouter(&handlerServiceMock{})

	recorder := requestContract(router, http.MethodGet, "/notifications?page=9&before_created_at=2026-12-03T10:00:00.123456Z&before_id=10")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	envelope := decodeJSONObject(t, recorder.Body.Bytes())
	assertObjectShape(t, "cursor list envelope", envelope, map[string]string{"items": "array", "pagination": "object", "next_cursor": "null"})
	if page := envelope["pagination"].(map[string]any)["page"]; page != float64(1) {
		t.Fatalf("cursor mode must ignore page, got %v", page)
	}
	if firstID := envelope["items"].([]any)[0].(map[string]any)["id"]; firstID != float64(9) {
		t.Fatalf("handler must pass the cursor to the service, got first id %v", firstID)
	}
}

func TestNotificationsListRejectsIncompleteOrMalformedCursor(t *testing.T) {
	router := newContractRouter(&handlerServiceMock{})
	invalidQueries := map[string]string{
		"only time":       "before_created_at=2026-12-03T10:00:00Z",
		"only id":         "before_id=10",
		"bad time format": "before_created_at=03/12/2026&before_id=10",
		"bad id":          "before_created_at=2026-12-03T10:00:00Z&before_id=abc",
		"non positive id": "before_created_at=2026-12-03T10:00:00Z&before_id=0",
	}

	for name, query := range invalidQueries {
		t.Run(name, func(t *testing.T) {
			recorder := requestContract(router, http.MethodGet, "/notifications?"+query)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", recorder.Code)
			}
			errorMessage := decodeJSONObject(t, recorder.Body.Bytes())["error"]
			if errorMessage == "" || errorMessage != i18n.GetMessage("ERROR_INVALID_NOTIFICATION_CURSOR") {
				t.Fatalf("expected the i18n cursor message, got %v", errorMessage)
			}
		})
	}
}

func TestNotificationsContractDetailMatchesListItemKeys(t *testing.T) {
	router := newContractRouter(&populatedNotificationService{})

	recorder := requestContract(router, http.MethodGet, "/notifications/1")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	assertObjectShape(t, "detail", decodeJSONObject(t, recorder.Body.Bytes()), notificationItemShape)
}

func TestNotificationsContractMinimalItemKeepsTargetKeysNullAndOmitsOptionalKeys(t *testing.T) {
	router := newContractRouter(&handlerServiceMock{})
	minimalShape := map[string]string{
		"id":          "number",
		"type":        "string",
		"title":       "string",
		"message":     "string",
		"is_read":     "boolean",
		"created_at":  "string",
		"group_count": "number",
		"is_grouped":  "boolean",
		"target_type": "null",
		"target_id":   "null",
	}

	detail := requestContract(router, http.MethodGet, "/notifications/1")
	assertObjectShape(t, "minimal detail", decodeJSONObject(t, detail.Body.Bytes()), minimalShape)

	list := requestContract(router, http.MethodGet, "/notifications")
	envelope := decodeJSONObject(t, list.Body.Bytes())
	assertObjectShape(t, "minimal list item", envelope["items"].([]any)[0].(map[string]any), minimalShape)
}

func TestNotificationsContractUnreadCountKeys(t *testing.T) {
	router := newContractRouter(&handlerServiceMock{})

	recorder := requestContract(router, http.MethodGet, "/notifications/unread-count")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	assertObjectShape(t, "unread count", decodeJSONObject(t, recorder.Body.Bytes()), map[string]string{"unread_count": "number"})
}

func TestNotificationsContractMutationsReturnMessageOk(t *testing.T) {
	router := newContractRouter(&handlerServiceMock{})
	mutations := map[string]string{
		"mark read":     "/notifications/1/read",
		"mark unread":   "/notifications/1/unread",
		"mark all read": "/notifications/read-all",
	}

	for name, path := range mutations {
		recorder := requestContract(router, http.MethodPut, path)

		if recorder.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d", name, recorder.Code)
		}
		body := decodeJSONObject(t, recorder.Body.Bytes())
		assertObjectShape(t, name, body, map[string]string{"message": "string"})
		if body["message"] != "ok" {
			t.Fatalf("%s: expected message ok, got %v", name, body["message"])
		}
	}
}

func TestNotificationsContractDeleteReturnsNoContentWithoutBody(t *testing.T) {
	router := newContractRouter(&handlerServiceMock{})

	recorder := requestContract(router, http.MethodDelete, "/notifications/1")

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", recorder.Code)
	}
	if recorder.Body.Len() != 0 {
		t.Fatalf("expected empty body, got %q", recorder.Body.String())
	}
}

func TestNotificationsContractDeleteReadReturnsDeletedCount(t *testing.T) {
	router := newContractRouter(&populatedNotificationService{})

	recorder := requestContract(router, http.MethodDelete, "/notifications/read")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	body := decodeJSONObject(t, recorder.Body.Bytes())
	assertObjectShape(t, "delete read", body, map[string]string{"deleted": "number"})
	if body["deleted"] != float64(4) {
		t.Fatalf("expected deleted 4, got %v", body["deleted"])
	}
}
