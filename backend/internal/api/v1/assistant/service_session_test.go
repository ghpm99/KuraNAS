package assistant

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"nas-go/api/pkg/ai"
)

func newSessionService(repo *fakeRepository, aiService *fakeAIService, agent AgentInterface) ServiceInterface {
	return NewService(aiService, repo, agent)
}

func TestChatStoresSessionReturnedByTheProvider(t *testing.T) {
	repo := newFakeRepository()
	aiService := &fakeAIService{resp: ai.Response{Content: "oi", Provider: "claude_cli", SessionID: "s-1"}}

	response, err := newSessionService(repo, aiService, nil).Chat(ChatRequestDto{Message: "olá"})
	if err != nil {
		t.Fatal(err)
	}

	stored := repo.sessions[response.ConversationID]
	if stored.SessionID != "s-1" || stored.Provider != "claude_cli" {
		t.Fatalf("stored = %+v", stored)
	}
}

func TestChatSendsStoredSessionAndLatestMessage(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(4)
	repo.sessions[4] = ProviderSessionModel{SessionID: "s-1", Provider: "claude_cli"}
	aiService := &fakeAIService{resp: ai.Response{Content: "oi", Provider: "claude_cli", SessionID: "s-1"}}

	if _, err := newSessionService(repo, aiService, nil).Chat(ChatRequestDto{ConversationID: 4, Message: "segunda"}); err != nil {
		t.Fatal(err)
	}

	if aiService.gotReq.SessionID != "s-1" || aiService.gotReq.LatestMessage != "segunda" {
		t.Fatalf("request = %+v", aiService.gotReq)
	}
}

func TestChatClearsSessionWhenAnotherProviderAnswers(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(4)
	repo.sessions[4] = ProviderSessionModel{SessionID: "s-1", Provider: "claude_cli"}
	aiService := &fakeAIService{resp: ai.Response{Content: "oi", Provider: "ollama"}}

	if _, err := newSessionService(repo, aiService, nil).Chat(ChatRequestDto{ConversationID: 4, Message: "x"}); err != nil {
		t.Fatal(err)
	}

	if stored := repo.sessions[4]; stored != (ProviderSessionModel{}) {
		t.Fatalf("session must be cleared, got %+v", stored)
	}
}

func TestChatDoesNotSendSessionOfAnotherProvider(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(4)
	repo.sessions[4] = ProviderSessionModel{SessionID: "s-9", Provider: "ollama"}
	aiService := &fakeAIService{resp: ai.Response{Content: "oi"}}

	if _, err := newSessionService(repo, aiService, nil).Chat(ChatRequestDto{ConversationID: 4, Message: "x"}); err != nil {
		t.Fatal(err)
	}

	if aiService.gotReq.SessionID != "" {
		t.Fatalf("session leaked: %+v", aiService.gotReq)
	}
}

func TestChatSurvivesSessionStorageFailure(t *testing.T) {
	repo := newFakeRepository()
	repo.setSessionErr = errors.New("db down")
	aiService := &fakeAIService{resp: ai.Response{Content: "oi", Provider: "claude_cli", SessionID: "s-1"}}

	response, err := newSessionService(repo, aiService, nil).Chat(ChatRequestDto{Message: "olá"})

	if err != nil || response.Message.Content != "oi" {
		t.Fatalf("response=%+v err=%v", response, err)
	}
}

func TestChatSurvivesSessionReadFailureUsingTranscript(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(4)
	repo.getSessionErr = errors.New("db down")
	aiService := &fakeAIService{resp: ai.Response{Content: "oi"}}

	if _, err := newSessionService(repo, aiService, nil).Chat(ChatRequestDto{ConversationID: 4, Message: "x"}); err != nil {
		t.Fatal(err)
	}

	if aiService.gotReq.SessionID != "" {
		t.Fatalf("request = %+v", aiService.gotReq)
	}
}

func TestRetryUsesStoredSession(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(7)
	repo.sessions[7] = ProviderSessionModel{SessionID: "s-1", Provider: "claude_cli"}
	repo.messages[7] = []MessageModel{{ID: 3, Role: RoleUser, Content: "falhou", Status: MessageStatusFailed}}
	repo.nextMsgID = 3
	aiService := &fakeAIService{resp: ai.Response{Content: "ok", Provider: "claude_cli", SessionID: "s-2"}}

	if _, err := newSessionService(repo, aiService, nil).Chat(ChatRequestDto{ConversationID: 7, RetryMessageID: 3}); err != nil {
		t.Fatal(err)
	}

	if aiService.gotReq.SessionID != "s-1" || aiService.gotReq.LatestMessage != "falhou" {
		t.Fatalf("request = %+v", aiService.gotReq)
	}
	if repo.sessions[7].SessionID != "s-2" {
		t.Fatalf("stored = %+v", repo.sessions[7])
	}
}

func TestAgentPathReceivesSessionAndStoresIt(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(4)
	repo.sessions[4] = ProviderSessionModel{SessionID: "s-1", Provider: "claude_cli"}
	agent := &fakeAgent{hasTools: true, resp: ai.Response{Content: "achei", Provider: "claude_cli", SessionID: "s-2"}}

	if _, err := newSessionService(repo, &fakeAIService{}, agent).Chat(ChatRequestDto{ConversationID: 4, Message: "busca foto"}); err != nil {
		t.Fatal(err)
	}

	if agent.gotRequest.SessionID != "s-1" || agent.gotRequest.LatestMessage != "busca foto" {
		t.Fatalf("request = %+v", agent.gotRequest)
	}
	if repo.sessions[4].SessionID != "s-2" {
		t.Fatalf("stored = %+v", repo.sessions[4])
	}
}

func TestConversationDtoDoesNotExposeSession(t *testing.T) {
	encoded, err := json.Marshal(toConversationDto(ConversationModel{ID: 1}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(encoded)), "session") {
		t.Fatalf("dto exposes the session: %s", encoded)
	}
}
