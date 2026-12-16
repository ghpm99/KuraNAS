package claudecli

import (
	"errors"
	"fmt"
	"time"

	"nas-go/api/pkg/ai"
)

var (
	ErrBinaryNotFound   = errors.New("claude cli executable not found")
	ErrRunFailed        = errors.New("claude cli run failed")
	ErrTaskNotSubmitted = errors.New("claude cli finished without submitting a result for the task")
	ErrImagesNeedMCP    = errors.New("claude cli accepts images only through mcp")
)

// QuotaError reports that the subscription usage limit was reached and the CLI
// stays unavailable until Until. It satisfies errors.Is(err, ai.ErrProviderRateLimit).
type QuotaError struct {
	Until time.Time
}

func (quotaError *QuotaError) Error() string {
	return fmt.Sprintf("claude cli usage limit reached until %s", quotaError.Until.Format(time.RFC3339))
}

func (quotaError *QuotaError) Is(target error) bool {
	return target == ai.ErrProviderRateLimit
}
