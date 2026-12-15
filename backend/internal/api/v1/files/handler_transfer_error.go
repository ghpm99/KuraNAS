package files

import (
	"errors"
	"net/http"

	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/logger"

	"github.com/gin-gonic/gin"
)

var errTransferRequestInvalid = errors.New("transfer request is invalid")

func transferRequestFields(c *gin.Context, status int) []any {
	return []any{
		"method", c.Request.Method,
		"path", c.FullPath(),
		"status", status,
		"ip", c.ClientIP(),
	}
}

func logTransferServerError(c *gin.Context, logMessage string, err error, extraFields ...any) {
	applog.ErrorWithStack(logMessage, err, append(transferRequestFields(c, http.StatusInternalServerError), extraFields...)...)
}

func logTransferRefusal(c *gin.Context, operation string, status int, err error) {
	fields := append(transferRequestFields(c, status), "operation", operation, "error", err.Error())
	applog.Warn("transfer request refused", fields...)
}

func (handler *Handler) refuseTransferRequest(c *gin.Context, loggerModel logger.LoggerModel, status int, cause error, responseBody gin.H) {
	if cause == nil {
		cause = errTransferRequestInvalid
	}
	logTransferRefusal(c, loggerModel.Name, status, cause)
	handler.Logger.UpdateLog(logger.FailedLog(loggerModel, cause))
	c.JSON(status, responseBody)
}

func respondTransferServiceError(c *gin.Context, operation string, err error, fallbackKey string) {
	var operationErr *FileOperationError
	if !errors.As(err, &operationErr) {
		logTransferServerError(c, "transfer operation failed", err, "operation", operation)
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage(fallbackKey)})
		return
	}

	logTransferOperationOutcome(c, operation, operationErr)
	c.JSON(operationErr.StatusCode, gin.H{"error": i18n.GetMessage(operationErr.MessageKey)})
}

func logTransferOperationOutcome(c *gin.Context, operation string, operationErr *FileOperationError) {
	if operationErr.StatusCode < http.StatusInternalServerError {
		logTransferRefusal(c, operation, operationErr.StatusCode, operationErr)
		return
	}
	logTransferServerError(c, "transfer operation failed", operationErr, "operation", operation)
}

func (handler *Handler) respondTransferOperationError(c *gin.Context, loggerModel logger.LoggerModel, err error, fallbackKey string) {
	respondTransferServiceError(c, loggerModel.Name, err, fallbackKey)
	handler.Logger.UpdateLog(logger.FailedLog(loggerModel, err))
}
