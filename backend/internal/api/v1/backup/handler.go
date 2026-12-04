package backup

import (
	"errors"
	"net/http"

	"nas-go/api/internal/settingrange"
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

func (h *Handler) GetSettingsHandler(c *gin.Context) {
	settings, err := h.service.GetSettings()
	if err != nil {
		applog.ErrorWithStack("backup: load settings failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_BACKUP_SETTINGS_LOAD")})
		return
	}
	c.JSON(http.StatusOK, settings)
}

func (h *Handler) UpdateSettingsHandler(c *gin.Context) {
	var request SettingsDto
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}

	settings, err := h.service.UpdateSettings(request)
	if err != nil {
		if status, body, isRangeError := settingrange.ResponseFor(err); isRangeError {
			c.JSON(status, body)
			return
		}
		if status, message, isStoragePathError := storagepath.ResponseFor(err); isStoragePathError {
			c.JSON(status, gin.H{"error": message})
			return
		}
		if errors.Is(err, ErrInvalidDestination) {
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("BACKUP_INVALID_DESTINATION")})
			return
		}
		if errors.Is(err, ErrDestinationUnavailable) {
			applog.Warn("backup: save settings refused, destination unavailable", "error", err, "ip", c.ClientIP())
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("BACKUP_DESTINATION_UNAVAILABLE")})
			return
		}
		applog.ErrorWithStack("backup: save settings failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_BACKUP_SETTINGS_SAVE")})
		return
	}

	c.JSON(http.StatusOK, settings)
}

func (h *Handler) GetStatusHandler(c *gin.Context) {
	status, err := h.service.Status()
	if err != nil {
		applog.ErrorWithStack("backup: load status failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_BACKUP_STATUS_LOAD")})
		return
	}
	c.JSON(http.StatusOK, status)
}

func (h *Handler) GetLastRunReportHandler(c *gin.Context) {
	report, err := h.service.LastRunReport()
	if err != nil {
		applog.ErrorWithStack("backup: load last run report failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_BACKUP_LAST_RUN_REPORT_LOAD")})
		return
	}
	c.JSON(http.StatusOK, report)
}

// RunNowHandler answers POST /backup/run: 202 with the queued job id, 409 when
// backup is off or a run is already queued or running.
func (h *Handler) RunNowHandler(c *gin.Context) {
	jobID, err := h.service.RunNow()
	if errors.Is(err, ErrBackupDisabled) {
		c.JSON(http.StatusConflict, gin.H{"error": i18n.GetMessage("BACKUP_RUN_DISABLED")})
		return
	}
	if errors.Is(err, ErrBackupInProgress) {
		c.JSON(http.StatusConflict, gin.H{"error": i18n.GetMessage("BACKUP_RUN_IN_PROGRESS")})
		return
	}
	if err != nil {
		applog.ErrorWithStack("backup: run now failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("BACKUP_RUN_FAILED_TO_START")})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"job_id": jobID})
}

func (h *Handler) GetPendingHandler(c *gin.Context) {
	pending, err := h.service.Pending()
	if err != nil {
		applog.ErrorWithStack("backup: load pending failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_BACKUP_STATUS_LOAD")})
		return
	}
	c.JSON(http.StatusOK, pending)
}
