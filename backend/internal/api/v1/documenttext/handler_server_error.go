package documenttext

import (
	"errors"
	"net/http"

	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

var errDocumentServiceUnavailable = errors.New("documenttext service unavailable")

func respondDocumentServerError(c *gin.Context, logMessage string, err error, messageKey string, extraFields ...any) {
	requestFields := []any{
		"method", c.Request.Method,
		"path", c.FullPath(),
		"status", http.StatusInternalServerError,
		"ip", c.ClientIP(),
	}
	applog.ErrorWithStack(logMessage, err, append(requestFields, extraFields...)...)
	c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage(messageKey)})
}
