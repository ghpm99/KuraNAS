package ai

import (
	"context"
	"errors"
	"fmt"
	"time"

	"nas-go/api/pkg/applog"
)

// Service orchestrates AI requests by resolving the appropriate provider chain
// via the Router and walking it (primary then fallbacks). Retry/timeout policy
// is owned per provider (see WithRetry), not by the Service.
type Service struct {
	router *Router
}

// NewService creates an AI service for the given router.
func NewService(router *Router) ServiceInterface {
	return &Service{router: router}
}

func (s *Service) Execute(ctx context.Context, req Request) (Response, error) {
	if req.Prompt == "" {
		return Response{}, ErrEmptyPrompt
	}

	route, err := s.router.Resolve(req.TaskType)
	if err != nil {
		return Response{}, err
	}

	providers := providersAccepting(route, functionOf(req))
	if len(providers) == 0 {
		return Response{}, ErrNoProviderForFunction
	}

	started := time.Now()
	primary := providers[0]
	resp, err := primary.Complete(ctx, req)
	if err == nil {
		applog.Info("ai request completed",
			"task", string(req.TaskType), "provider", primary.Name(),
			"model", resp.Model, "tokens", resp.TokensUsed.TotalTokens,
			"latency_ms", time.Since(started).Milliseconds())
		return resp, nil
	}
	applog.Warn("ai provider failed, trying fallbacks",
		"task", string(req.TaskType), "provider", primary.Name(),
		"latency_ms", time.Since(started).Milliseconds(), "error", err.Error())

	lastErr := err
	for _, fallback := range providers[1:] {
		resp, err = fallback.Complete(ctx, req)
		if err == nil {
			applog.Info("ai request completed via fallback",
				"task", string(req.TaskType), "provider", fallback.Name(),
				"model", resp.Model, "tokens", resp.TokensUsed.TotalTokens,
				"latency_ms", time.Since(started).Milliseconds())
			return resp, nil
		}
		applog.Warn("ai fallback provider failed",
			"task", string(req.TaskType), "provider", fallback.Name(), "error", err.Error())
		lastErr = fmt.Errorf("fallback provider %s failed: %w", fallback.Name(), err)
	}

	applog.Error("ai request failed on all providers",
		"task", string(req.TaskType), "error", lastErr.Error())
	return Response{}, lastErr
}

func providersAccepting(route Route, function string) []Provider {
	chain := append([]Provider{route.Primary}, route.Fallbacks...)
	accepting := make([]Provider, 0, len(chain))
	for _, provider := range chain {
		if providerAcceptsFunction(provider, function) {
			accepting = append(accepting, provider)
		}
	}
	return accepting
}

func providerAcceptsFunction(provider Provider, function string) bool {
	filter, isFilter := provider.(FunctionFilter)
	return !isFilter || filter.AcceptsFunction(function)
}

// ExecuteStream streams the primary provider's output through onChunk. When the
// provider cannot stream (or streaming fails before producing output), it falls
// back to a non-streaming Execute and delivers the whole answer as one chunk, so
// callers get a uniform streaming contract regardless of provider capability.
func (s *Service) ExecuteStream(ctx context.Context, req Request, onChunk StreamFunc) (Response, error) {
	if req.Prompt == "" {
		return Response{}, ErrEmptyPrompt
	}

	route, err := s.router.Resolve(req.TaskType)
	if err != nil {
		return Response{}, err
	}

	streamingCandidates := providersAccepting(route, functionOf(req))
	if len(streamingCandidates) == 0 {
		return Response{}, ErrNoProviderForFunction
	}

	if streamer, ok := streamingCandidates[0].(StreamingProvider); ok {
		resp, streamErr := streamer.CompleteStream(ctx, req, onChunk)
		if streamErr == nil {
			return resp, nil
		}
		if !errors.Is(streamErr, ErrStreamingUnsupported) {
			return Response{}, streamErr
		}
	}

	resp, err := s.Execute(ctx, req)
	if err != nil {
		return Response{}, err
	}
	if resp.Content != "" {
		if cbErr := onChunk(resp.Content); cbErr != nil {
			return Response{}, cbErr
		}
	}
	return resp, nil
}
