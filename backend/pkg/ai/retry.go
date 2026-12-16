package ai

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// retryProvider decorates a Provider with per-provider retry behaviour. Retry
// configuration is owned by each provider (sourced from the ai_providers
// table) rather than being a single global policy, so a slow local provider
// and a fast cloud provider can be tuned independently.
type retryProvider struct {
	inner      Provider
	maxRetries int
	backoff    time.Duration
}

// WithRetry wraps a provider so failed, retryable calls are retried up to
// maxRetries times with a linear backoff. When maxRetries <= 0 the provider is
// returned unwrapped.
func WithRetry(inner Provider, maxRetries int, backoff time.Duration) Provider {
	if maxRetries <= 0 {
		return inner
	}
	return &retryProvider{inner: inner, maxRetries: maxRetries, backoff: backoff}
}

func (p *retryProvider) Name() string { return p.inner.Name() }

func (p *retryProvider) Complete(ctx context.Context, req Request) (Response, error) {
	var lastErr error

	for attempt := 0; attempt <= p.maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return Response{}, fmt.Errorf("%w: %w", ErrProviderTimeout, ctx.Err())
			case <-time.After(p.backoff * time.Duration(attempt)):
			}
		}

		resp, err := p.inner.Complete(ctx, req)
		if err == nil {
			return resp, nil
		}

		lastErr = err
		if !isRetryable(err) {
			return Response{}, err
		}
	}

	return Response{}, fmt.Errorf("%w: %w", ErrAllAttemptsFailed, lastErr)
}

func (p *retryProvider) AcceptsFunction(function string) bool {
	return providerAcceptsFunction(p.inner, function)
}

// CompleteBatch retries only the requests whose error is retryable, up to
// maxRetries times with the same linear backoff as Complete. When the wrapped
// provider cannot batch, each request goes through Complete (and its retries).
func (p *retryProvider) CompleteBatch(ctx context.Context, requests []Request) []BatchResult {
	batcher, ok := p.inner.(BatchProvider)
	if !ok {
		return completeOneByOne(ctx, p, requests)
	}

	results := make([]BatchResult, len(requests))
	pendingIndexes := make([]int, len(requests))
	for index := range requests {
		pendingIndexes[index] = index
	}

	for attempt := 0; attempt <= p.maxRetries && len(pendingIndexes) > 0; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return failedPending(results, pendingIndexes, fmt.Errorf("%w: %w", ErrProviderTimeout, ctx.Err()))
			case <-time.After(p.backoff * time.Duration(attempt)):
			}
		}

		pendingRequests := make([]Request, len(pendingIndexes))
		for slot, index := range pendingIndexes {
			pendingRequests[slot] = requests[index]
		}
		attemptResults := completeBatchChecked(ctx, batcher, pendingRequests)

		retryIndexes := make([]int, 0, len(pendingIndexes))
		for slot, index := range pendingIndexes {
			results[index] = attemptResults[slot]
			if isRetryable(attemptResults[slot].Err) {
				retryIndexes = append(retryIndexes, index)
			}
		}
		pendingIndexes = retryIndexes
	}

	for _, index := range pendingIndexes {
		results[index] = BatchResult{Err: fmt.Errorf("%w: %w", ErrAllAttemptsFailed, results[index].Err)}
	}
	return results
}

// CompleteStream forwards streaming to the wrapped provider when it supports it.
// Streaming is attempted once (no mid-stream retry), since partial output cannot
// be safely replayed; non-streaming calls keep their full retry behaviour.
func (p *retryProvider) CompleteStream(ctx context.Context, req Request, onChunk StreamFunc) (Response, error) {
	if streamer, ok := p.inner.(StreamingProvider); ok {
		return streamer.CompleteStream(ctx, req, onChunk)
	}
	return Response{}, ErrStreamingUnsupported
}

func isRetryable(err error) bool {
	return errors.Is(err, ErrProviderTimeout) || errors.Is(err, ErrProviderRateLimit)
}

// Unwrap returns the provider wrapped by the retry policy.
func (p *retryProvider) Unwrap() Provider { return p.inner }
