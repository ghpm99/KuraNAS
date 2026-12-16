package aiproviders

import (
	"errors"
	"net/http"

	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service   ServiceInterface
	tester    ClaudeCLITestServiceInterface
	statusSvc ClaudeCLIStatusServiceInterface
}

func NewHandler(service ServiceInterface) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetProvidersHandler(c *gin.Context) {
	providers, err := h.service.GetProviders()
	if err != nil {
		applog.ErrorWithStack("aiproviders: load failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_AI_PROVIDERS_LOAD")})
		return
	}
	c.JSON(http.StatusOK, providers)
}

func (h *Handler) UpdateProviderHandler(c *gin.Context) {
	name := ProviderName(c.Param("name"))
	if !name.IsValid() {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_AI_PROVIDER_INVALID_NAME")})
		return
	}

	var request UpdateProviderDto
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}

	provider, err := h.service.UpdateProvider(name, request)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidProvider):
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_AI_PROVIDER_INVALID_NAME")})
		case errors.Is(err, ErrClaudeCLIInvalidBatchSize):
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_AI_CLAUDE_CLI_INVALID_BATCH_SIZE")})
		case errors.Is(err, ErrClaudeCLIInvalidTimeout):
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_AI_CLAUDE_CLI_INVALID_TIMEOUT")})
		case errors.Is(err, ErrClaudeCLIInvalidFunction):
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_AI_CLAUDE_CLI_INVALID_FUNCTION")})
		case errors.Is(err, ErrProviderNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_AI_PROVIDER_NOT_FOUND")})
		default:
			applog.ErrorWithStack("aiproviders: update failed", err, "provider", string(name), "ip", c.ClientIP())
			c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_AI_PROVIDER_UPDATE")})
		}
		return
	}

	c.JSON(http.StatusOK, provider)
}

// SetClaudeCLI wires the Claude CLI test and status services.
func (h *Handler) SetClaudeCLI(tester ClaudeCLITestServiceInterface, status ClaudeCLIStatusServiceInterface) {
	h.tester = tester
	h.statusSvc = status
}

func (h *Handler) TestClaudeCLIHandler(c *gin.Context) {
	result, err := h.tester.Test(c.Request.Context())
	if err != nil {
		applog.ErrorWithStack("aiproviders: claude_cli test failed to load configuration", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_AI_CLAUDE_CLI_TEST_LOAD")})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) GetClaudeCLIStatusHandler(c *gin.Context) {
	status, err := h.statusSvc.Status()
	if err != nil {
		applog.ErrorWithStack("aiproviders: claude_cli status failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_AI_CLAUDE_CLI_STATUS_LOAD")})
		return
	}
	c.JSON(http.StatusOK, status)
}
