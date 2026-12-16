package vault

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts the vault endpoints on the given group (`/vault`).
func (h *Handler) RegisterRoutes(group *gin.RouterGroup) {
	group.GET("/status", h.StatusHandler)
	group.POST("/setup", h.SetupHandler)
	group.POST("/setup/confirm", h.ConfirmSetupHandler)
	group.POST("/unlock", h.UnlockHandler)

	protected := group.Group("", h.RequireSessionMiddleware())
	protected.POST("/lock", h.LockHandler)
	protected.POST("/recovery-codes", h.RegenerateRecoveryCodesHandler)
	protected.GET("/items", h.ListItemsHandler)
	protected.POST("/items", h.CreateItemHandler)
	protected.GET("/items/:id", h.GetItemHandler)
	protected.GET("/items/:id/password", h.RevealPasswordHandler)
	protected.PUT("/items/:id", h.UpdateItemHandler)
	protected.DELETE("/items/:id", h.DeleteItemHandler)
}
