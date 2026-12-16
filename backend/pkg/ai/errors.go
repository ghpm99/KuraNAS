package ai

import (
	"context"
	"errors"
	"fmt"
	"net"
)

var (
	ErrNoProviderForTask     = errors.New("no provider configured for task type")
	ErrEmptyPrompt           = errors.New("prompt cannot be empty")
	ErrProviderTimeout       = errors.New("provider request timed out")
	ErrProviderRateLimit     = errors.New("provider rate limit exceeded")
	ErrProviderAuth          = errors.New("provider authentication failed")
	ErrAllAttemptsFailed     = errors.New("all retry attempts failed")
	ErrServiceUnavailable    = errors.New("ai service has no enabled providers")
	ErrModelNotInstalled     = errors.New("ai model is not installed on the provider")
	ErrNoProviderForFunction = errors.New("no provider accepts the requested function")
	ErrMixedBatch            = errors.New("batch requests must share the same task type and function")
	ErrBatchSizeMismatch     = errors.New("batch provider returned a different number of results")
	// ErrStreamingUnsupported means the active provider cannot stream; callers
	// should fall back to a non-streaming Execute.
	ErrStreamingUnsupported = errors.New("provider does not support streaming")
)

// ClassifyTransportError wraps err with ErrProviderTimeout when the request
// ended because the context expired or was cancelled, or the HTTP client timed
// out. The original error stays in the chain. Other errors are returned as is.
func ClassifyTransportError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	var netErr net.Error
	isClientTimeout := errors.As(err, &netErr) && netErr.Timeout()
	if ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) || isClientTimeout {
		return fmt.Errorf("%w: %w", ErrProviderTimeout, err)
	}
	return err
}
