package assistant

// Role identifies who authored a chat message.
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

// Message statuses. A user question is stored as failed until its answer is
// generated and persisted.
const (
	MessageStatusOK     = "ok"
	MessageStatusFailed = "failed"
)

// ChatMessageDto is a single turn returned in a chat reply.
type ChatMessageDto struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequestDto is the body of the chat endpoints. The client sends the new
// user message and, on a follow-up turn, the conversation it belongs to; the
// backend loads the prior history from storage. RetryMessageID, when set,
// re-answers that failed user message instead of storing a new one.
type ChatRequestDto struct {
	ConversationID int    `json:"conversation_id,omitempty"`
	Message        string `json:"message"`
	RetryMessageID int    `json:"retry_message_id,omitempty"`
}

// ChatResponseDto is the assistant's reply plus the conversation it was stored
// in and traceability of which model/provider produced it.
type ChatResponseDto struct {
	ConversationID int            `json:"conversation_id"`
	Message        ChatMessageDto `json:"message"`
	Model          string         `json:"model"`
	Provider       string         `json:"provider"`
}

// ConversationDto is a stored conversation in the transport shape.
type ConversationDto struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// MessageDto is a stored message in the transport shape.
type MessageDto struct {
	ID        int    `json:"id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

// StreamDeltaDto is the payload of a streaming `delta` event.
type StreamDeltaDto struct {
	Content string `json:"content"`
}

// ChatErrorDto is the error body of the chat endpoints and the payload of a
// streaming `error` event. ConversationID and MessageID are present only when
// the question was stored as failed and can be retried with retry_message_id.
type ChatErrorDto struct {
	Error          string `json:"error"`
	ConversationID int    `json:"conversation_id,omitempty"`
	MessageID      int    `json:"message_id,omitempty"`
}
