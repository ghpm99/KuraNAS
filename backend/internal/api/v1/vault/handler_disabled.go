package vault

import (
	"net/http"

	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

// DisabledHandler answers every vault route when VAULT_KEY is missing or
// invalid: the feature refuses to turn on and nothing is ever stored.
func DisabledHandler(c *gin.Context) {
	c.JSON(http.StatusServiceUnavailable, gin.H{"error": i18n.GetMessage("VAULT_FEATURE_DISABLED_NO_KEY")})
}
