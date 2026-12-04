package assistant

import "errors"

var (
	// ErrInvalidConversation means the message list is empty or does not end
	// with a user turn.
	ErrInvalidConversation = errors.New("assistant: invalid conversation")
	// ErrEmptyResponse means the model returned no usable content.
	ErrEmptyResponse = errors.New("assistant: empty response from model")
	// ErrConversationNotFound means the referenced conversation does not exist.
	ErrConversationNotFound = errors.New("assistant: conversation not found")
	// ErrInvalidRetry means the message to retry is not the conversation's last
	// message, is not a failed user message, or the request lacks a conversation.
	ErrInvalidRetry = errors.New("assistant: invalid retry")
)

// FailedQuestionError wraps a failure that happened after the user question was
// stored as failed, carrying the ids the client needs to retry it. Unwrap
// exposes the underlying cause to errors.Is and errors.As.
type FailedQuestionError struct {
	ConversationID int
	MessageID      int
	Cause          error
}

func (failure *FailedQuestionError) Error() string {
	return failure.Cause.Error()
}

func (failure *FailedQuestionError) Unwrap() error {
	return failure.Cause
}

func newFailedQuestionError(turn pendingTurn, cause error) error {
	return &FailedQuestionError{ConversationID: turn.conversationID, MessageID: turn.questionID, Cause: cause}
}
