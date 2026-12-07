package accesscontrol

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type WebDAVStatusDto struct {
	Enabled bool   `json:"enabled"`
	Path    string `json:"path"`
}

// WebDAVStatusHandler answers GET /access-control/webdav with whether the
// WebDAV tree is mounted and the path a client mounts it from. The flag comes
// from the environment at boot, so the answer never changes while running.
type WebDAVStatusHandler struct {
	status WebDAVStatusDto
}

// NewWebDAVStatusHandler builds the handler for a server whose WebDAV tree is
// enabled or not and served under mountPath (e.g. "/dav/").
func NewWebDAVStatusHandler(isEnabled bool, mountPath string) *WebDAVStatusHandler {
	return &WebDAVStatusHandler{status: WebDAVStatusDto{Enabled: isEnabled, Path: mountPath}}
}

func (handler *WebDAVStatusHandler) GetWebDAVStatusHandler(c *gin.Context) {
	c.JSON(http.StatusOK, handler.status)
}
