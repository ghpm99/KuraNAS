package files

import (
	"database/sql"
	"errors"
	"net/http"

	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) GetDownloadZipSummaryHandler(c *gin.Context) {
	fileIds, isValid := parseDownloadIds(c)
	if !isValid {
		return
	}

	summary, err := handler.service.GetDownloadZipSummary(fileIds)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_FILE_NOT_FOUND")})
		return
	}
	if err != nil {
		logTransferServerError(c, "files: download zip summary failed", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_INTERNAL")})
		return
	}

	c.JSON(http.StatusOK, summary)
}
