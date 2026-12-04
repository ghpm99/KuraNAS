package assistant

import (
	"testing"
	"time"

	"nas-go/api/internal/testutil"
)

func newPostgresConversation(t *testing.T) (*Repository, int) {
	t.Helper()
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_assistant_it"))
	conversation, err := repository.CreateConversation("pg")
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	t.Cleanup(func() { _ = repository.DeleteConversation(conversation.ID) })
	return repository, conversation.ID
}

func TestAddMessageStoresStatusAndDefaultsExistingRowsToOK_Postgres(t *testing.T) {
	repository, conversationID := newPostgresConversation(t)

	failedQuestion, err := repository.AddMessage(conversationID, RoleUser, "pergunta", MessageStatusFailed)
	if err != nil {
		t.Fatalf("add failed question: %v", err)
	}
	if failedQuestion.Status != MessageStatusFailed {
		t.Fatalf("expected failed, got %q", failedQuestion.Status)
	}

	var defaultStatus string
	err = repository.DbContext.GetDatabase().QueryRow(
		`INSERT INTO assistant_messages (conversation_id, role, content) VALUES ($1, 'user', 'x') RETURNING status`,
		conversationID,
	).Scan(&defaultStatus)
	if err != nil {
		t.Fatalf("insert without status: %v", err)
	}
	if defaultStatus != MessageStatusOK {
		t.Fatalf("column default must be ok, got %q", defaultStatus)
	}
}

func TestCompleteQuestionStoresAnswerAndMarksQuestionOK_Postgres(t *testing.T) {
	repository, conversationID := newPostgresConversation(t)
	question, err := repository.AddMessage(conversationID, RoleUser, "pergunta", MessageStatusFailed)
	if err != nil {
		t.Fatalf("add question: %v", err)
	}

	answer, err := repository.CompleteQuestion(conversationID, question.ID, "resposta")
	if err != nil {
		t.Fatalf("complete question: %v", err)
	}
	if answer.Role != RoleAssistant || answer.Status != MessageStatusOK {
		t.Fatalf("unexpected answer %+v", answer)
	}

	messages, err := repository.ListMessages(conversationID)
	if err != nil {
		t.Fatalf("list messages: %v", err)
	}
	if len(messages) != 2 || messages[0].Status != MessageStatusOK || messages[1].Content != "resposta" {
		t.Fatalf("unexpected messages %+v", messages)
	}
}

func TestGetMessageInConversationScopesByConversation_Postgres(t *testing.T) {
	repository, conversationID := newPostgresConversation(t)
	otherConversation, err := repository.CreateConversation("other")
	if err != nil {
		t.Fatalf("create other conversation: %v", err)
	}
	t.Cleanup(func() { _ = repository.DeleteConversation(otherConversation.ID) })
	question, err := repository.AddMessage(conversationID, RoleUser, "pergunta", MessageStatusFailed)
	if err != nil {
		t.Fatalf("add question: %v", err)
	}

	found, isFound, err := repository.GetMessageInConversation(conversationID, question.ID)
	if err != nil || !isFound || found.Content != "pergunta" || found.Status != MessageStatusFailed {
		t.Fatalf("expected the message, got %+v found=%v err=%v", found, isFound, err)
	}

	_, isFound, err = repository.GetMessageInConversation(otherConversation.ID, question.ID)
	if err != nil || isFound {
		t.Fatalf("message must not be visible from another conversation, found=%v err=%v", isFound, err)
	}
}

func TestStoredMessageCreatedAtDoesNotDriftFromServerWallClock_Postgres(t *testing.T) {
	repository, conversationID := newPostgresConversation(t)

	message, err := repository.AddMessage(conversationID, RoleUser, "hora", MessageStatusOK)
	if err != nil {
		t.Fatalf("add message: %v", err)
	}

	createdAt, err := time.Parse(time.RFC3339, toMessageDto(message).CreatedAt)
	if err != nil {
		t.Fatalf("parse created_at: %v", err)
	}
	drift := time.Since(createdAt)
	if drift < -time.Minute || drift > time.Minute {
		t.Fatalf("created_at %v drifts %v from now", createdAt, drift)
	}
}
