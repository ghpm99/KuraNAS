package assistant

import (
	"errors"
	"fmt"
	"nas-go/api/internal/config"
	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/i18n"
	"net/http"
	"strings"
	"testing"
)

func loadEnglishTranslations(t *testing.T) {
	t.Helper()
	originalLanguage := config.AppConfig.Lang
	t.Cleanup(func() { config.AppConfig.Lang = originalLanguage })
	config.AppConfig.Lang = "en-US"
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("LoadTranslations failed: %v", err)
	}
}

func assertErrorResponse(t *testing.T, recorderBody string, code, wantCode int, wantKey string) {
	t.Helper()
	if code != wantCode {
		t.Fatalf("expected status %d, got %d (%s)", wantCode, code, recorderBody)
	}
	wantMessage := i18n.GetMessage(wantKey)
	if wantMessage == wantKey {
		t.Fatalf("key %s is missing from the translation catalog", wantKey)
	}
	if !strings.Contains(recorderBody, wantMessage) {
		t.Fatalf("expected message %q in %s", wantMessage, recorderBody)
	}
	if strings.Contains(recorderBody, i18n.GetMessage("ERROR_CONFIGURATION_LOAD_FAILED")) {
		t.Fatalf("response must not use the configuration error: %s", recorderBody)
	}
}

func TestChatHandlerMapsErrorsToStatusAndMessage(t *testing.T) {
	loadEnglishTranslations(t)
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantKey    string
	}{
		{"ai unavailable", ai.ErrServiceUnavailable, http.StatusServiceUnavailable, "ERROR_ASSISTANT_AI_UNAVAILABLE"},
		{"timeout", ai.ErrProviderTimeout, http.StatusGatewayTimeout, "ERROR_ASSISTANT_AI_TIMEOUT"},
		{"model not installed", ai.ErrModelNotInstalled, http.StatusConflict, "ERROR_ASSISTANT_MODEL_NOT_INSTALLED"},
		{"conversation not found", ErrConversationNotFound, http.StatusNotFound, "ERROR_ASSISTANT_CONVERSATION_NOT_FOUND"},
		{"invalid conversation", ErrInvalidConversation, http.StatusBadRequest, "ERROR_INVALID_REQUEST"},
		{"generic", errors.New("boom"), http.StatusInternalServerError, "ERROR_ASSISTANT_REPLY_FAILED"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			wrapped := fmt.Errorf("chat: %w", testCase.err)
			rec := do(newRouter(NewHandler(&fakeService{err: wrapped})), http.MethodPost, "/assistant/chat", `{"message":"oi"}`)
			assertErrorResponse(t, rec.Body.String(), rec.Code, testCase.wantStatus, testCase.wantKey)
		})
	}
}

func TestChatStreamErrorBeforeFirstDeltaUsesStatusAndJSON(t *testing.T) {
	loadEnglishTranslations(t)
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantKey    string
	}{
		{"ai unavailable", ai.ErrServiceUnavailable, http.StatusServiceUnavailable, "ERROR_ASSISTANT_AI_UNAVAILABLE"},
		{"timeout", ai.ErrProviderTimeout, http.StatusGatewayTimeout, "ERROR_ASSISTANT_AI_TIMEOUT"},
		{"model not installed", ai.ErrModelNotInstalled, http.StatusConflict, "ERROR_ASSISTANT_MODEL_NOT_INSTALLED"},
		{"conversation not found", ErrConversationNotFound, http.StatusNotFound, "ERROR_ASSISTANT_CONVERSATION_NOT_FOUND"},
		{"invalid conversation", ErrInvalidConversation, http.StatusBadRequest, "ERROR_INVALID_REQUEST"},
		{"generic", errors.New("boom"), http.StatusInternalServerError, "ERROR_ASSISTANT_REPLY_FAILED"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			wrapped := fmt.Errorf("stream: %w", testCase.err)
			rec := do(newRouter(NewHandler(&fakeService{err: wrapped})), http.MethodPost, "/assistant/chat/stream", `{"message":"oi"}`)
			assertErrorResponse(t, rec.Body.String(), rec.Code, testCase.wantStatus, testCase.wantKey)
			if contentType := rec.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
				t.Fatalf("expected JSON content type, got %q", contentType)
			}
			if strings.Contains(rec.Body.String(), "event:") {
				t.Fatalf("expected no SSE framing, got %q", rec.Body.String())
			}
		})
	}
}

func TestChatStreamErrorAfterFirstDeltaIsErrorEvent(t *testing.T) {
	loadEnglishTranslations(t)
	wrapped := fmt.Errorf("stream: %w", ai.ErrProviderTimeout)
	svc := &fakeService{deltas: []string{"Olá"}, err: wrapped}
	rec := do(newRouter(NewHandler(svc)), http.MethodPost, "/assistant/chat/stream", `{"message":"oi"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if contentType := rec.Header().Get("Content-Type"); contentType != "text/event-stream" {
		t.Fatalf("expected event-stream, got %q", contentType)
	}
	body := rec.Body.String()
	deltaIndex := strings.Index(body, "event: delta")
	errorIndex := strings.Index(body, "event: error")
	if deltaIndex < 0 || errorIndex < deltaIndex {
		t.Fatalf("expected delta then error, got %q", body)
	}
	if !strings.Contains(body, i18n.GetMessage("ERROR_ASSISTANT_AI_TIMEOUT")) {
		t.Fatalf("expected timeout message, got %q", body)
	}
}

func TestConversationNotFoundOnMessagesAndDelete(t *testing.T) {
	loadEnglishTranslations(t)
	router := newRouter(NewHandler(&fakeService{messagesErr: ErrConversationNotFound, deleteErr: ErrConversationNotFound}))

	messages := do(router, http.MethodGet, "/assistant/conversations/3/messages", "")
	assertErrorResponse(t, messages.Body.String(), messages.Code, http.StatusNotFound, "ERROR_ASSISTANT_CONVERSATION_NOT_FOUND")

	deletion := do(router, http.MethodDelete, "/assistant/conversations/3", "")
	assertErrorResponse(t, deletion.Body.String(), deletion.Code, http.StatusNotFound, "ERROR_ASSISTANT_CONVERSATION_NOT_FOUND")
}

func TestGenericErrorsUseOperationSpecificMessages(t *testing.T) {
	loadEnglishTranslations(t)
	genericError := errors.New("boom")
	router := newRouter(NewHandler(&fakeService{listErr: genericError, messagesErr: genericError, deleteErr: genericError}))

	list := do(router, http.MethodGet, "/assistant/conversations", "")
	assertErrorResponse(t, list.Body.String(), list.Code, http.StatusInternalServerError, "ERROR_ASSISTANT_CONVERSATIONS_LOAD")

	messages := do(router, http.MethodGet, "/assistant/conversations/3/messages", "")
	assertErrorResponse(t, messages.Body.String(), messages.Code, http.StatusInternalServerError, "ERROR_ASSISTANT_CONVERSATIONS_LOAD")

	deletion := do(router, http.MethodDelete, "/assistant/conversations/3", "")
	assertErrorResponse(t, deletion.Body.String(), deletion.Code, http.StatusInternalServerError, "ERROR_ASSISTANT_CONVERSATION_DELETE")
}

func TestNilServiceAnswersAIUnavailable(t *testing.T) {
	loadEnglishTranslations(t)
	rec := do(newRouter(NewHandler(nil)), http.MethodGet, "/assistant/conversations", "")
	assertErrorResponse(t, rec.Body.String(), rec.Code, http.StatusServiceUnavailable, "ERROR_ASSISTANT_AI_UNAVAILABLE")
}

func failedQuestionService() *fakeService {
	return &fakeService{err: &FailedQuestionError{ConversationID: 5, MessageID: 9, Cause: fmt.Errorf("chat: %w", ai.ErrServiceUnavailable)}}
}

func assertFailedQuestionBody(t *testing.T, rawBody string) {
	t.Helper()
	body := decodeObject(t, rawBody)
	assertExactKeys(t, body, []string{"conversation_id", "error", "message_id"})
	if body["conversation_id"] != float64(5) || body["message_id"] != float64(9) {
		t.Fatalf("unexpected ids in %s", rawBody)
	}
}

func TestChatFailedQuestionErrorBodyCarriesIDs(t *testing.T) {
	loadEnglishTranslations(t)
	rec := do(newRouter(NewHandler(failedQuestionService())), http.MethodPost, "/assistant/chat", `{"message":"oi"}`)

	assertErrorResponse(t, rec.Body.String(), rec.Code, http.StatusServiceUnavailable, "ERROR_ASSISTANT_AI_UNAVAILABLE")
	assertFailedQuestionBody(t, rec.Body.String())
}

func TestChatStreamFailedQuestionBeforeFirstDeltaCarriesIDs(t *testing.T) {
	loadEnglishTranslations(t)
	rec := do(newRouter(NewHandler(failedQuestionService())), http.MethodPost, "/assistant/chat/stream", `{"message":"oi"}`)

	assertErrorResponse(t, rec.Body.String(), rec.Code, http.StatusServiceUnavailable, "ERROR_ASSISTANT_AI_UNAVAILABLE")
	assertFailedQuestionBody(t, rec.Body.String())
}

func TestChatStreamFailedQuestionAfterDeltaErrorEventCarriesIDs(t *testing.T) {
	loadEnglishTranslations(t)
	service := failedQuestionService()
	service.deltas = []string{"Olá"}
	rec := do(newRouter(NewHandler(service)), http.MethodPost, "/assistant/chat/stream", `{"message":"oi"}`)

	body := rec.Body.String()
	errorIndex := strings.Index(body, "event: error")
	if errorIndex < 0 {
		t.Fatalf("expected error event, got %q", body)
	}
	dataLine := strings.SplitN(strings.TrimPrefix(body[errorIndex:], "event: error\ndata: "), "\n", 2)[0]
	assertFailedQuestionBody(t, dataLine)
}

func TestChatValidationErrorBodyHasOnlyError(t *testing.T) {
	loadEnglishTranslations(t)
	rec := do(newRouter(NewHandler(&fakeService{err: ErrInvalidConversation})), http.MethodPost, "/assistant/chat", `{"message":"oi"}`)

	assertExactKeys(t, decodeObject(t, rec.Body.String()), []string{"error"})
}
