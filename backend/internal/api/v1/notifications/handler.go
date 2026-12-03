package notifications

import (
	"errors"
	"net/http"
	"strconv"

	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service ServiceInterface
}

func NewHandler(service ServiceInterface) *Handler {
	return &Handler{service: service}
}

func (handler *Handler) ListNotificationsHandler(c *gin.Context) {
	page, pageSize, isPaginationValid := utils.ParsePagination(c, 20)
	if !isPaginationValid {
		return
	}

	filter := NotificationFilter{}

	if notificationType := c.Query("type"); notificationType != "" {
		if !isValidNotificationType(notificationType) {
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_NOTIFICATION_TYPE")})
			return
		}
		filter.Type.Set(notificationType)
	}
	if isReadQuery := c.Query("is_read"); isReadQuery != "" {
		isRead, parseErr := strconv.ParseBool(isReadQuery)
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_NOTIFICATION_IS_READ")})
			return
		}
		filter.IsRead.Set(isRead)
	}

	notifications, err := handler.service.ListNotifications(filter, page, pageSize)
	if err != nil {
		applog.ErrorWithStack("notifications: list failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_LIST_NOTIFICATIONS")})
		return
	}

	c.JSON(http.StatusOK, notifications)
}

func (handler *Handler) GetNotificationByIDHandler(c *gin.Context) {
	id, isIDValid := parseNotificationID(c)
	if !isIDValid {
		return
	}

	notification, err := handler.service.GetNotificationByID(id)
	if err != nil {
		if errors.Is(err, ErrInvalidNotificationID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
			return
		}
		if errors.Is(err, ErrNotificationNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_NOTIFICATION_NOT_FOUND")})
			return
		}

		applog.ErrorWithStack("notifications: get by id failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_GET_NOTIFICATION")})
		return
	}

	c.JSON(http.StatusOK, notification)
}

func (handler *Handler) GetUnreadCountHandler(c *gin.Context) {
	count, err := handler.service.GetUnreadCount()
	if err != nil {
		applog.ErrorWithStack("notifications: unread count failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_GET_UNREAD_COUNT")})
		return
	}

	c.JSON(http.StatusOK, count)
}

func (handler *Handler) MarkAsReadHandler(c *gin.Context) {
	id, isIDValid := parseNotificationID(c)
	if !isIDValid {
		return
	}

	err := handler.service.MarkAsRead(id)
	if err != nil {
		if errors.Is(err, ErrInvalidNotificationID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
			return
		}
		if errors.Is(err, ErrNotificationNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_NOTIFICATION_NOT_FOUND")})
			return
		}

		applog.ErrorWithStack("notifications: mark as read failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_MARK_NOTIFICATION_READ")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (handler *Handler) MarkAllAsReadHandler(c *gin.Context) {
	err := handler.service.MarkAllAsRead()
	if err != nil {
		applog.ErrorWithStack("notifications: mark all as read failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_MARK_ALL_NOTIFICATIONS_READ")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (handler *Handler) MarkAsUnreadHandler(c *gin.Context) {
	id, isIDValid := parseNotificationID(c)
	if !isIDValid {
		return
	}

	if err := handler.service.MarkAsUnread(id); err != nil {
		respondNotificationMutationError(c, err, "notifications: mark as unread failed", "ERROR_MARK_NOTIFICATION_UNREAD")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (handler *Handler) DeleteNotificationHandler(c *gin.Context) {
	id, isIDValid := parseNotificationID(c)
	if !isIDValid {
		return
	}

	if err := handler.service.DeleteNotification(id); err != nil {
		respondNotificationMutationError(c, err, "notifications: delete failed", "ERROR_DELETE_NOTIFICATION")
		return
	}

	c.Status(http.StatusNoContent)
}

func (handler *Handler) DeleteReadNotificationsHandler(c *gin.Context) {
	deletedCount, err := handler.service.DeleteReadNotifications()
	if err != nil {
		applog.ErrorWithStack("notifications: delete read failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_DELETE_READ_NOTIFICATIONS")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"deleted": deletedCount})
}

func parseNotificationID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return 0, false
	}
	return id, true
}

func respondNotificationMutationError(c *gin.Context, err error, logMessage string, internalErrorKey string) {
	if errors.Is(err, ErrInvalidNotificationID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}
	if errors.Is(err, ErrNotificationNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_NOTIFICATION_NOT_FOUND")})
		return
	}

	applog.ErrorWithStack(logMessage, err, "ip", c.ClientIP())
	c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage(internalErrorKey)})
}
