package email

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// FeatureStatusDto tells a client what the e-mail feature still needs from the
// operator. It answers even when the feature is off, so the settings screen can
// say what to configure instead of only showing an error.
type FeatureStatusDto struct {
	EncryptionKeyConfigured bool `json:"encryption_key_configured"`
	GoogleConfigured        bool `json:"google_configured"`
	MicrosoftConfigured     bool `json:"microsoft_configured"`
}

// FeatureStatusConfig is the server configuration the status is derived from.
type FeatureStatusConfig struct {
	IsEncryptionKeyUsable bool
	GoogleClientID        string
	GoogleClientSecret    string
	MicrosoftClientID     string
}

// ResolveFeatureStatus derives the status from the configuration; client
// secrets are only checked for presence and never leave this function.
func ResolveFeatureStatus(statusConfig FeatureStatusConfig) FeatureStatusDto {
	return FeatureStatusDto{
		EncryptionKeyConfigured: statusConfig.IsEncryptionKeyUsable,
		GoogleConfigured:        statusConfig.GoogleClientID != "" && statusConfig.GoogleClientSecret != "",
		MicrosoftConfigured:     statusConfig.MicrosoftClientID != "",
	}
}

// FeatureStatusHandler answers GET /email/status with a status fixed at boot
// (the configuration comes from the environment and only changes on restart).
func FeatureStatusHandler(featureStatus FeatureStatusDto) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, featureStatus)
	}
}
