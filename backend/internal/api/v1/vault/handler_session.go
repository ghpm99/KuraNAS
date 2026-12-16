package vault

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const SessionExpiresAtHeader = "X-KuraNAS-Vault-Session-Expires-At"

// RequireSessionMiddleware rejects requests without a valid session and renews
// the idle period of valid ones, reporting the new deadline in a header.
func (h *Handler) RequireSessionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		expiresAt, err := h.service.RenewSession(sessionTokenOf(c))
		if err != nil {
			respondWithError(c, err)
			c.Abort()
			return
		}
		c.Header(SessionExpiresAtHeader, expiresAt.Format(time.RFC3339))
		c.Next()
	}
}

func (h *Handler) StatusHandler(c *gin.Context) {
	status, err := h.service.GetStatus(sessionTokenOf(c))
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, status)
}

func (h *Handler) UnlockHandler(c *gin.Context) {
	var request UnlockRequest
	if !bindRequestBody(c, &request) {
		return
	}

	session, err := h.service.Unlock(request, c.ClientIP())
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, session)
}

func (h *Handler) LockHandler(c *gin.Context) {
	h.service.Lock(sessionTokenOf(c))
	c.Status(http.StatusNoContent)
}

func (h *Handler) RegenerateRecoveryCodesHandler(c *gin.Context) {
	recoveryCodes, err := h.service.RegenerateRecoveryCodes()
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, recoveryCodes)
}
