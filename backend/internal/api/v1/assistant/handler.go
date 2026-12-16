package assistant

import (
	"errors"
	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type assistantOperation int

const (
	operationChat assistantOperation = iota
	operationLoadConversations
	operationDeleteConversation
)

const (
	messageKeyAIUnavailable        = "ERROR_ASSISTANT_AI_UNAVAILABLE"
	messageKeyAITimeout            = "ERROR_ASSISTANT_AI_TIMEOUT"
	messageKeyModelNotInstalled    = "ERROR_ASSISTANT_MODEL_NOT_INSTALLED"
	messageKeyAIQuotaReached       = "ERROR_ASSISTANT_AI_QUOTA_REACHED"
	messageKeyAINotLoggedIn        = "ERROR_ASSISTANT_AI_NOT_LOGGED_IN"
	messageKeyConversationNotFound = "ERROR_ASSISTANT_CONVERSATION_NOT_FOUND"
	messageKeyInvalidRetry         = "ERROR_ASSISTANT_RETRY_INVALID"
	messageKeyReplyFailed          = "ERROR_ASSISTANT_REPLY_FAILED"
	messageKeyConversationsLoad    = "ERROR_ASSISTANT_CONVERSATIONS_LOAD"
	messageKeyConversationDelete   = "ERROR_ASSISTANT_CONVERSATION_DELETE"
)

type Handler struct {
	service ServiceInterface
}

func NewHandler(service ServiceInterface) *Handler {
	return &Handler{service: service}
}

func (handler *Handler) ChatHandler(c *gin.Context) {
	if handler.service == nil {
		handler.serviceUnavailable(c)
		return
	}

	var req ChatRequestDto
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}

	response, err := handler.service.Chat(req)
	if err != nil {
		writeServiceError(c, err, operationChat)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (handler *Handler) ChatStreamHandler(c *gin.Context) {
	if handler.service == nil {
		handler.serviceUnavailable(c)
		return
	}

	var req ChatRequestDto
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		applog.Error("assistant: response writer is not a flusher", "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage(messageKeyReplyFailed)})
		return
	}

	stream := newSSEStream(c.Writer, flusher)
	onDelta := func(delta string) error {
		stream.send("delta", StreamDeltaDto{Content: delta})
		return nil
	}

	response, err := handler.service.ChatStream(req, onDelta)
	if err != nil {
		handler.failChatStream(c, stream, err)
		return
	}

	stream.send("done", response)
}

func (handler *Handler) failChatStream(c *gin.Context, stream *sseStream, err error) {
	if !stream.isOpen {
		writeServiceError(c, err, operationChat)
		return
	}
	_, messageKey := resolveErrorResponse(err, operationChat)
	applog.ErrorWithStack("assistant: chat stream failed", err, "ip", c.ClientIP())
	stream.send("error", buildErrorBody(err, messageKey))
}

func (handler *Handler) ListConversationsHandler(c *gin.Context) {
	if handler.service == nil {
		handler.serviceUnavailable(c)
		return
	}

	conversations, err := handler.service.ListConversations()
	if err != nil {
		writeServiceError(c, err, operationLoadConversations)
		return
	}

	c.JSON(http.StatusOK, conversations)
}

func (handler *Handler) GetMessagesHandler(c *gin.Context) {
	if handler.service == nil {
		handler.serviceUnavailable(c)
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}

	messages, err := handler.service.GetMessages(id)
	if err != nil {
		writeServiceError(c, err, operationLoadConversations)
		return
	}

	c.JSON(http.StatusOK, messages)
}

func (handler *Handler) DeleteConversationHandler(c *gin.Context) {
	if handler.service == nil {
		handler.serviceUnavailable(c)
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}

	if err := handler.service.DeleteConversation(id); err != nil {
		writeServiceError(c, err, operationDeleteConversation)
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

func (handler *Handler) serviceUnavailable(c *gin.Context) {
	applog.Error("assistant: service unavailable (AI not configured)", "path", c.FullPath(), "ip", c.ClientIP())
	c.JSON(http.StatusServiceUnavailable, gin.H{"error": i18n.GetMessage(messageKeyAIUnavailable)})
}

func writeServiceError(c *gin.Context, err error, operation assistantOperation) {
	status, messageKey := resolveErrorResponse(err, operation)
	logServerError(c, err, status)
	c.JSON(status, buildErrorBody(err, messageKey))
}

func buildErrorBody(err error, messageKey string) ChatErrorDto {
	body := ChatErrorDto{Error: i18n.GetMessage(messageKey)}
	var failedQuestion *FailedQuestionError
	if errors.As(err, &failedQuestion) {
		body.ConversationID = failedQuestion.ConversationID
		body.MessageID = failedQuestion.MessageID
	}
	return body
}

func logServerError(c *gin.Context, err error, status int) {
	if status < http.StatusInternalServerError {
		return
	}
	applog.ErrorWithStack("assistant: service error", err, "path", c.FullPath(), "ip", c.ClientIP())
}

func resolveErrorResponse(err error, operation assistantOperation) (int, string) {
	switch {
	case errors.Is(err, ErrInvalidConversation):
		return http.StatusBadRequest, "ERROR_INVALID_REQUEST"
	case errors.Is(err, ErrInvalidRetry):
		return http.StatusBadRequest, messageKeyInvalidRetry
	case errors.Is(err, ErrConversationNotFound):
		return http.StatusNotFound, messageKeyConversationNotFound
	case errors.Is(err, ai.ErrServiceUnavailable):
		return http.StatusServiceUnavailable, messageKeyAIUnavailable
	case errors.Is(err, ai.ErrProviderTimeout):
		return http.StatusGatewayTimeout, messageKeyAITimeout
	case errors.Is(err, ai.ErrModelNotInstalled):
		return http.StatusConflict, messageKeyModelNotInstalled
	case errors.Is(err, ai.ErrProviderRateLimit):
		return http.StatusTooManyRequests, messageKeyAIQuotaReached
	case errors.Is(err, ai.ErrProviderAuth):
		return http.StatusServiceUnavailable, messageKeyAINotLoggedIn
	}
	return http.StatusInternalServerError, internalErrorMessageKey(operation)
}

func internalErrorMessageKey(operation assistantOperation) string {
	switch operation {
	case operationLoadConversations:
		return messageKeyConversationsLoad
	case operationDeleteConversation:
		return messageKeyConversationDelete
	}
	return messageKeyReplyFailed
}
