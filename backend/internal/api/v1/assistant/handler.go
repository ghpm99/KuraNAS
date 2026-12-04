package assistant

import (
	"encoding/json"
	"errors"
	"fmt"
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
	messageKeyConversationNotFound = "ERROR_ASSISTANT_CONVERSATION_NOT_FOUND"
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

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(http.StatusOK)
	flusher.Flush()

	onDelta := func(delta string) error {
		writeSSE(c.Writer, "delta", StreamDeltaDto{Content: delta})
		flusher.Flush()
		return nil
	}

	response, err := handler.service.ChatStream(req, onDelta)
	if err != nil {
		_, messageKey := resolveErrorResponse(err, operationChat)
		applog.ErrorWithStack("assistant: chat stream failed", err, "ip", c.ClientIP())
		writeSSE(c.Writer, "error", StreamErrorDto{Error: i18n.GetMessage(messageKey)})
		flusher.Flush()
		return
	}

	writeSSE(c.Writer, "done", response)
	flusher.Flush()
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
	c.JSON(status, gin.H{"error": i18n.GetMessage(messageKey)})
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
	case errors.Is(err, ErrConversationNotFound):
		return http.StatusNotFound, messageKeyConversationNotFound
	case errors.Is(err, ai.ErrServiceUnavailable):
		return http.StatusServiceUnavailable, messageKeyAIUnavailable
	case errors.Is(err, ai.ErrProviderTimeout):
		return http.StatusGatewayTimeout, messageKeyAITimeout
	case errors.Is(err, ai.ErrModelNotInstalled):
		return http.StatusConflict, messageKeyModelNotInstalled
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

func writeSSE(w http.ResponseWriter, event string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
}
