package mcpserver

import (
	"net"
	"net/http"
	"net/netip"

	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const implementationVersion = "1.0.0"

// Handler serves the MCP endpoint used by the Claude Code CLI. Every request
// is tied to one registered run through a header, never through the URL.
type Handler struct {
	registry  *Registry
	catalog   ToolsetCatalog
	isEnabled func() bool
}

func NewHandler(registry *Registry, catalog ToolsetCatalog, isEnabled func() bool) *Handler {
	return &Handler{registry: registry, catalog: catalog, isEnabled: isEnabled}
}

// RegisterRoutes mounts the endpoint on the fixed MCP route.
func (handler *Handler) RegisterRoutes(router gin.IRoutes) {
	for _, method := range []string{http.MethodPost, http.MethodGet, http.MethodDelete} {
		router.Handle(method, RoutePath, handler.Handle)
	}
}

func (handler *Handler) Handle(c *gin.Context) {
	if !isLoopbackConnection(c.Request.RemoteAddr) {
		refuse(c, http.StatusForbidden, "ERROR_MCP_FORBIDDEN_ORIGIN")
		return
	}
	if !handler.isEnabled() {
		refuse(c, http.StatusServiceUnavailable, "ERROR_MCP_PROVIDER_DISABLED")
		return
	}
	run, isActive := handler.registry.Lookup(c.GetHeader(RunHeaderName))
	if !isActive {
		refuse(c, http.StatusNotFound, "ERROR_MCP_RUN_NOT_FOUND")
		return
	}
	toolset, hasToolset := handler.catalog.For(run.ContextName())
	if !hasToolset {
		refuse(c, http.StatusNotFound, "ERROR_MCP_RUN_NOT_FOUND")
		return
	}
	serveToolset(c, toolset, run)
}

func serveToolset(c *gin.Context, toolset Toolset, run *Run) {
	server := mcp.NewServer(&mcp.Implementation{Name: ServerName, Version: implementationVersion}, nil)
	server.AddReceivingMiddleware(toolCallLogger(run.ContextName()))
	toolset.Register(server, run)

	streamableHandler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)
	streamableHandler.ServeHTTP(c.Writer, c.Request)
}

func refuse(c *gin.Context, status int, messageKey string) {
	c.AbortWithStatusJSON(status, gin.H{"error": i18n.GetMessage(messageKey)})
}

func isLoopbackConnection(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	address, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	return address.Unmap().IsLoopback()
}
