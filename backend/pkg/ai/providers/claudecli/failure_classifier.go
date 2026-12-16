package claudecli

import (
	"fmt"
	"strings"
	"time"

	"nas-go/api/pkg/ai"
)

const defaultQuotaWait = 30 * time.Minute

var authenticationMarkers = []string{"not logged in", "login", "authentication", "invalid api key"}

func isQuotaText(text string) bool {
	lowered := strings.ToLower(text)
	if !strings.Contains(lowered, "limit") {
		return false
	}
	return strings.Contains(lowered, "reset") || unixResetPattern.MatchString(lowered)
}

func isAuthenticationText(text string) bool {
	lowered := strings.ToLower(text)
	for _, marker := range authenticationMarkers {
		if strings.Contains(lowered, marker) {
			return true
		}
	}
	return false
}

func classifyFailure(failureText string, subtype string, exitCode int, now time.Time) error {
	if isQuotaText(failureText) {
		return &QuotaError{Until: quotaResetTime(failureText, now)}
	}
	if isAuthenticationText(failureText) {
		return fmt.Errorf("%w: claude cli is not logged in", ai.ErrProviderAuth)
	}
	return fmt.Errorf("%w: subtype=%s exit_code=%d", ErrRunFailed, safeSubtype(subtype), exitCode)
}

func safeSubtype(subtype string) string {
	if subtype == "" || len(subtype) > 40 {
		return "unknown"
	}
	for _, character := range subtype {
		isAllowed := character == '_' || (character >= 'a' && character <= 'z')
		if !isAllowed {
			return "unknown"
		}
	}
	return subtype
}
