package vault

import (
	"errors"
	"net/http"

	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

const SessionHeader = "X-KuraNAS-Vault-Session"

type Handler struct {
	service ServiceInterface
}

func NewHandler(service ServiceInterface) *Handler {
	return &Handler{service: service}
}

func sessionTokenOf(c *gin.Context) string {
	return c.GetHeader(SessionHeader)
}

func bindRequestBody(c *gin.Context, destination any) bool {
	if err := c.ShouldBindJSON(destination); err != nil {
		respondWithError(c, ErrInvalidRequest)
		return false
	}
	return true
}

func respondWithError(c *gin.Context, err error) {
	var invalidCode *InvalidCodeError
	var lockedOut *LockedOutError

	switch {
	case errors.As(err, &invalidCode):
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":              i18n.GetMessage("VAULT_INVALID_CODE"),
			"remaining_attempts": invalidCode.RemainingAttempts,
		})
	case errors.As(err, &lockedOut):
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error":        i18n.GetMessage("VAULT_LOCKED_OUT"),
			"locked_until": lockedOut.LockedUntil,
		})
	case errors.Is(err, ErrInvalidRequest):
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("VAULT_INVALID_REQUEST")})
	case errors.Is(err, ErrItemTitleRequired):
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("VAULT_ITEM_TITLE_REQUIRED")})
	case errors.Is(err, ErrSessionLocked):
		c.JSON(http.StatusUnauthorized, gin.H{"error": i18n.GetMessage("VAULT_SESSION_LOCKED"), "reason": "locked"})
	case errors.Is(err, ErrItemNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("VAULT_ITEM_NOT_FOUND")})
	case errors.Is(err, ErrAlreadyConfigured):
		c.JSON(http.StatusConflict, gin.H{"error": i18n.GetMessage("VAULT_ALREADY_CONFIGURED")})
	case errors.Is(err, ErrNotConfigured):
		c.JSON(http.StatusConflict, gin.H{"error": i18n.GetMessage("VAULT_NOT_CONFIGURED")})
	case errors.Is(err, ErrNoPendingSetup):
		c.JSON(http.StatusConflict, gin.H{"error": i18n.GetMessage("VAULT_SETUP_NOT_PENDING")})
	default:
		applog.ErrorWithStack("vault: request failed", err, "route", c.FullPath())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("VAULT_OPERATION_FAILED")})
	}
}
