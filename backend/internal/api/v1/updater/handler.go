package updater

import (
	"errors"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service    ServiceInterface
	logService logger.LoggerServiceInterface
}

func NewHandler(service ServiceInterface, loggerService logger.LoggerServiceInterface) *Handler {
	return &Handler{
		service:    service,
		logService: loggerService,
	}
}

func (handler *Handler) GetUpdateStatusHandler(c *gin.Context) {
	loggerModel, _ := handler.logService.CreateLog(logger.LoggerModel{
		Name:        "GetUpdateStatus",
		Description: "Checking for updates",
		Level:       logger.LogLevelInfo,
		Status:      logger.LogStatusPending,
		IPAddress:   c.ClientIP(),
	}, nil)

	status, err := handler.service.CheckForUpdate()
	if err != nil {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		respondServerError(c, err, statusFailureTranslationKey(err))
		return
	}

	handler.logService.CompleteWithSuccessLog(loggerModel)
	c.JSON(http.StatusOK, status)
}

func (handler *Handler) ApplyUpdateHandler(c *gin.Context) {
	loggerModel, _ := handler.logService.CreateLog(logger.LoggerModel{
		Name:        "ApplyUpdate",
		Description: "Downloading and applying update",
		Level:       logger.LogLevelInfo,
		Status:      logger.LogStatusPending,
		IPAddress:   c.ClientIP(),
	}, nil)

	if err := handler.service.DownloadAndApply(); err != nil {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		if translationKey, isRefusal := refusalTranslationKey(err); isRefusal {
			c.JSON(http.StatusConflict, gin.H{"error": i18n.GetMessage(translationKey)})
			return
		}
		if translationKey, hasSpecificReason := failureTranslationKey(err); hasSpecificReason {
			respondServerError(c, err, translationKey)
			return
		}
		respondServerError(c, err, "ERROR_UPDATE_APPLY")
		return
	}

	handler.logService.CompleteWithSuccessLog(loggerModel)
	restartsOnItsOwn := handler.service.RestartsAfterApply()
	messageKey := "UPDATE_APPLIED"
	if !restartsOnItsOwn {
		messageKey = "UPDATE_APPLIED_RESTART_REQUIRED"
	}
	c.JSON(http.StatusOK, gin.H{
		"message":          i18n.GetMessage(messageKey),
		"restart_required": !restartsOnItsOwn,
	})
}

func statusFailureTranslationKey(err error) string {
	if errors.Is(err, errGitHubRateLimited) {
		return "ERROR_UPDATE_RATE_LIMITED"
	}
	return "ERROR_UPDATE_STATUS"
}

func refusalTranslationKey(err error) (string, bool) {
	switch {
	case errors.Is(err, errChecksumMissing):
		return "ERROR_UPDATE_CHECKSUM_MISSING", true
	case errors.Is(err, errChecksumNoEntry):
		return "ERROR_UPDATE_CHECKSUM_NO_ENTRY", true
	case errors.Is(err, errChecksumMismatch):
		return "ERROR_UPDATE_CHECKSUM_MISMATCH", true
	case errors.Is(err, errPackageTooLarge):
		return "ERROR_UPDATE_PACKAGE_TOO_LARGE", true
	}
	return "", false
}

func respondServerError(c *gin.Context, err error, messageKey string) {
	applog.ErrorWithStack("updater: request failed", err,
		"method", c.Request.Method,
		"path", c.FullPath(),
		"status", http.StatusInternalServerError,
		"ip", c.ClientIP(),
		"messageKey", messageKey,
	)
	c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage(messageKey)})
}
