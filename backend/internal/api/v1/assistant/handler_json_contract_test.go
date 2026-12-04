package assistant

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"
)

var chatResponseKeys = []string{"conversation_id", "message", "model", "provider"}

var chatMessageKeys = []string{"content", "role"}

var conversationKeys = []string{"created_at", "id", "title", "updated_at"}

var messageKeys = []string{"content", "created_at", "id", "role", "status"}

var chatPaths = []string{"/assistant/chat", "/assistant/chat/stream"}

func sortedKeys(object map[string]any) []string {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func assertExactKeys(t *testing.T, object map[string]any, expectedKeys []string) {
	t.Helper()
	if actualKeys := sortedKeys(object); !reflect.DeepEqual(actualKeys, expectedKeys) {
		t.Fatalf("expected keys %v, got %v", expectedKeys, actualKeys)
	}
}

func decodeObject(t *testing.T, rawJSON string) map[string]any {
	t.Helper()
	var object map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &object); err != nil {
		t.Fatalf("invalid JSON object %q: %v", rawJSON, err)
	}
	return object
}

func decodeObjectList(t *testing.T, rec *httptest.ResponseRecorder) []map[string]any {
	t.Helper()
	var objects []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &objects); err != nil {
		t.Fatalf("invalid JSON list: %v", err)
	}
	return objects
}

func doneEventData(t *testing.T, streamBody string) string {
	t.Helper()
	const doneMarker = "event: done\ndata: "
	start := strings.Index(streamBody, doneMarker)
	if start < 0 {
		t.Fatalf("no done event in %q", streamBody)
	}
	payload := streamBody[start+len(doneMarker):]
	end := strings.Index(payload, "\n")
	if end < 0 {
		t.Fatalf("unterminated done event in %q", streamBody)
	}
	return payload[:end]
}

func completeChatResponse() ChatResponseDto {
	return ChatResponseDto{
		ConversationID: 4,
		Message:        ChatMessageDto{Role: RoleAssistant, Content: "Olá!"},
		Model:          "llama3.1",
		Provider:       "ollama",
	}
}

func TestChatHandlersDecodeRequestBodyFields(t *testing.T) {
	for _, path := range chatPaths {
		t.Run(path, func(t *testing.T) {
			service := &fakeService{}
			do(newRouter(NewHandler(service)), http.MethodPost, path, `{"conversation_id":4,"message":"oi","retry_message_id":9}`)

			expected := ChatRequestDto{ConversationID: 4, Message: "oi", RetryMessageID: 9}
			if service.lastInput != expected {
				t.Fatalf("expected %+v, got %+v", expected, service.lastInput)
			}
		})
	}
}

func TestChatHandlersDecodeMissingConversationIDAsZero(t *testing.T) {
	for _, path := range chatPaths {
		t.Run(path, func(t *testing.T) {
			service := &fakeService{lastInput: ChatRequestDto{ConversationID: 99}}
			do(newRouter(NewHandler(service)), http.MethodPost, path, `{"message":"oi"}`)

			expected := ChatRequestDto{Message: "oi"}
			if service.lastInput != expected {
				t.Fatalf("expected %+v, got %+v", expected, service.lastInput)
			}
		})
	}
}

func TestChatHandlerResponseJSONKeys(t *testing.T) {
	service := &fakeService{resp: completeChatResponse()}
	rec := do(newRouter(NewHandler(service)), http.MethodPost, "/assistant/chat", `{"message":"oi"}`)

	body := decodeObject(t, rec.Body.String())
	assertExactKeys(t, body, chatResponseKeys)
	assertExactKeys(t, body["message"].(map[string]any), chatMessageKeys)
}

func TestChatStreamDoneEventJSONKeys(t *testing.T) {
	service := &fakeService{resp: completeChatResponse(), deltas: []string{"Olá"}}
	rec := do(newRouter(NewHandler(service)), http.MethodPost, "/assistant/chat/stream", `{"message":"oi"}`)

	doneBody := decodeObject(t, doneEventData(t, rec.Body.String()))
	assertExactKeys(t, doneBody, chatResponseKeys)
	assertExactKeys(t, doneBody["message"].(map[string]any), chatMessageKeys)
}

func TestListConversationsHandlerJSONKeys(t *testing.T) {
	service := &fakeService{conversations: []ConversationDto{{ID: 1, Title: "Título", CreatedAt: "2026-12-03T09:00:00-03:00", UpdatedAt: "2026-12-03T09:05:00-03:00"}}}
	rec := do(newRouter(NewHandler(service)), http.MethodGet, "/assistant/conversations", "")

	conversations := decodeObjectList(t, rec)
	if len(conversations) != 1 {
		t.Fatalf("expected 1 conversation, got %d", len(conversations))
	}
	assertExactKeys(t, conversations[0], conversationKeys)
}

func TestGetMessagesHandlerJSONKeys(t *testing.T) {
	service := &fakeService{messages: []MessageDto{{ID: 1, Role: RoleUser, Content: "oi", Status: MessageStatusOK, CreatedAt: "2026-12-03T09:00:00-03:00"}}}
	rec := do(newRouter(NewHandler(service)), http.MethodGet, "/assistant/conversations/3/messages", "")

	messages := decodeObjectList(t, rec)
	if len(messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(messages))
	}
	assertExactKeys(t, messages[0], messageKeys)
}

func TestDeleteConversationHandlerJSONKeysAndValue(t *testing.T) {
	service := &fakeService{}
	rec := do(newRouter(NewHandler(service)), http.MethodDelete, "/assistant/conversations/7", "")

	body := decodeObject(t, rec.Body.String())
	assertExactKeys(t, body, []string{"id"})
	if body["id"] != float64(7) || service.deletedID != 7 {
		t.Fatalf("unexpected delete result: body=%v deletedID=%d", body, service.deletedID)
	}
}
