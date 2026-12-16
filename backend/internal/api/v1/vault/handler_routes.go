package vault

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts the vault endpoints on the given group (`/vault`).
func (h *Handler) RegisterRoutes(group *gin.RouterGroup) {
	group.POST("/setup", h.SetupHandler)
	group.POST("/setup/confirm", h.ConfirmSetupHandler)
}
