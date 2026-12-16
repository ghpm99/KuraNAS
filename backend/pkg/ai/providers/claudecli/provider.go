package claudecli

import (
	"context"
	"errors"
	"sync"
	"time"

	"nas-go/api/pkg/ai"
)

// Provider implements ai.Provider, ai.StreamingProvider and ai.FunctionFilter
// on top of the Claude Code CLI, using the owner's subscription.
type Provider struct {
	executor         Executor
	now              func() time.Time
	allowedFunctions map[string]bool
	taskRuns         TaskRunStarter
	batchSize        int
	timeout          time.Duration

	mutex            sync.Mutex
	unavailableUntil time.Time
}

// Option customizes a Provider, mainly for tests.
type Option func(*Provider)

// WithExecutor replaces the process runner.
func WithExecutor(executor Executor) Option {
	return func(provider *Provider) { provider.executor = executor }
}

// WithClock replaces the time source.
func WithClock(now func() time.Time) Option {
	return func(provider *Provider) { provider.now = now }
}

// WithTaskRunStarter enables batches and image requests through the MCP server.
func WithTaskRunStarter(taskRuns TaskRunStarter) Option {
	return func(provider *Provider) { provider.taskRuns = taskRuns }
}

// New builds the provider; BinaryPath and Timeout defaults are applied.
func New(config Config, options ...Option) *Provider {
	config = config.withDefaults()
	provider := &Provider{
		now:              time.Now,
		allowedFunctions: make(map[string]bool, len(config.AllowedFunctions)),
		batchSize:        config.BatchSize,
		timeout:          config.Timeout,
	}
	for _, function := range config.AllowedFunctions {
		provider.allowedFunctions[function] = true
	}
	for _, option := range options {
		option(provider)
	}
	if provider.executor == nil {
		provider.executor = NewRunner(config, provider.now)
	}
	return provider
}

func (provider *Provider) Name() string {
	return providerName
}

// AcceptsFunction refuses e-mail functions always and serves only the configured ones.
func (provider *Provider) AcceptsFunction(function string) bool {
	if function == ai.FunctionEmailClassification || function == ai.FunctionEmailSummary {
		return false
	}
	return provider.allowedFunctions[function]
}

// UnavailableUntil reports the quota block end while it is still in force.
func (provider *Provider) UnavailableUntil() (time.Time, bool) {
	provider.mutex.Lock()
	defer provider.mutex.Unlock()
	if !provider.now().Before(provider.unavailableUntil) {
		return time.Time{}, false
	}
	return provider.unavailableUntil, true
}

func (provider *Provider) Complete(ctx context.Context, req ai.Request) (ai.Response, error) {
	if len(req.Images) > 0 && provider.taskRuns != nil {
		return provider.completeAsBatchOfOne(ctx, req)
	}
	return provider.execute(ctx, req, nil)
}

func (provider *Provider) CompleteStream(ctx context.Context, req ai.Request, onChunk ai.StreamFunc) (ai.Response, error) {
	return provider.execute(ctx, req, onChunk)
}

func (provider *Provider) execute(ctx context.Context, req ai.Request, onChunk ai.StreamFunc) (ai.Response, error) {
	if len(req.Images) > 0 {
		return ai.Response{}, ErrImagesNeedMCP
	}
	if blockedUntil, isBlocked := provider.UnavailableUntil(); isBlocked {
		return ai.Response{}, &QuotaError{Until: blockedUntil}
	}
	startedAt := provider.now()
	output, err := provider.runRequest(ctx, req, onChunk)
	if err != nil {
		provider.rememberQuota(err)
		return ai.Response{}, err
	}
	return ai.Response{
		Content:  output.FinalText,
		Model:    output.Model,
		Provider: providerName,
		TokensUsed: ai.TokenUsage{
			PromptTokens:     output.InputTokens,
			CompletionTokens: output.OutputTokens,
			TotalTokens:      output.InputTokens + output.OutputTokens,
		},
		Duration:  provider.now().Sub(startedAt),
		SessionID: output.SessionID,
	}, nil
}

func (provider *Provider) runRequest(ctx context.Context, req ai.Request, onChunk ai.StreamFunc) (RunOutput, error) {
	if isAssistantFunction(req.Function) {
		return provider.runAssistant(ctx, req, onChunk)
	}
	output, err := provider.executor.Run(ctx, RunInput{
		Prompt:       req.Prompt,
		SystemPrompt: req.SystemPrompt,
		OnText:       onChunk,
	})
	output.SessionID = ""
	return output, err
}

func (provider *Provider) rememberQuota(err error) {
	var quotaError *QuotaError
	if !errors.As(err, &quotaError) {
		return
	}
	provider.mutex.Lock()
	defer provider.mutex.Unlock()
	provider.unavailableUntil = quotaError.Until
}
