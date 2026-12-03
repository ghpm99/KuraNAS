package analytics

import (
	"errors"
	"io"
	"net/http"

	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) RetryFailedProcessingHandler(c *gin.Context) {
	var request ProcessingRetryRequestDto
	if err := c.ShouldBindJSON(&request); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_ANALYTICS_INVALID_RETRY_BODY")})
		return
	}
	stage, isStageValid := ParseProcessingStage(request.Stage)
	if !isStageValid {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_ANALYTICS_INVALID_PROCESSING_STAGE")})
		return
	}
	retry, err := handler.service.RetryFailedProcessing(stage)
	if err != nil {
		applog.ErrorWithStack("analytics: retry failed processing failed", err, "path", c.FullPath(), "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_ANALYTICS_RETRY_FAILED")})
		return
	}
	if retry.JobID == nil {
		c.JSON(http.StatusOK, retry)
		return
	}
	c.JSON(http.StatusAccepted, retry)
}
