package storagepaths

import (
	"errors"
	"net/http"

	"nas-go/api/internal/storagepath"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service ServiceInterface
}

func NewHandler(service ServiceInterface) *Handler {
	return &Handler{service: service}
}

// CheckPathHandler answers POST /storage-paths/check with 200 and the verdict,
// 400 for a malformed body or unknown kind, 500 when the configured areas
// cannot be read.
func (handler *Handler) CheckPathHandler(c *gin.Context) {
	var request CheckPathRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}

	err := handler.service.CheckPath(request.Path, request.Kind)
	if err == nil {
		c.JSON(http.StatusOK, CheckPathResultDto{IsUsable: true, Message: i18n.GetMessage("STORAGE_PATH_USABLE")})
		return
	}
	if errors.Is(err, ErrUnknownAreaKind) {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}
	if _, reasonMessage, isStoragePathError := storagepath.ResponseFor(err); isStoragePathError {
		c.JSON(http.StatusOK, CheckPathResultDto{IsUsable: false, Message: reasonMessage})
		return
	}
	applog.ErrorWithStack("storagepaths: check path failed", err, "ip", c.ClientIP())
	c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("STORAGE_PATH_CHECK_FAILED")})
}
