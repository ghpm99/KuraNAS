package claudecli

import (
	"context"
	"errors"
	"testing"
	"time"

	"nas-go/api/pkg/ai"
)

type fakeExecutor struct {
	calls  int
	output RunOutput
	err    error
}

func (executor *fakeExecutor) Run(_ context.Context, _ RunInput) (RunOutput, error) {
	executor.calls++
	return executor.output, executor.err
}

func newTestProvider(executor *fakeExecutor, clock *time.Time) *Provider {
	return New(
		Config{AllowedFunctions: []string{ai.FunctionAssistantChat, ai.FunctionEmailSummary}},
		WithExecutor(executor),
		WithClock(func() time.Time { return *clock }),
	)
}

func TestProviderCompleteMapsResponse(t *testing.T) {
	clock := time.Now()
	executor := &fakeExecutor{output: RunOutput{FinalText: "oi", Model: "m", InputTokens: 3, OutputTokens: 4}}
	provider := newTestProvider(executor, &clock)

	response, err := provider.Complete(context.Background(), ai.Request{Prompt: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if provider.Name() != "claude_cli" || response.Provider != "claude_cli" || response.Content != "oi" || response.Model != "m" {
		t.Errorf("unexpected response: %+v", response)
	}
	if response.TokensUsed.PromptTokens != 3 || response.TokensUsed.CompletionTokens != 4 || response.TokensUsed.TotalTokens != 7 {
		t.Errorf("unexpected tokens: %+v", response.TokensUsed)
	}
}

func TestProviderRejectsImagesWithoutRunning(t *testing.T) {
	clock := time.Now()
	executor := &fakeExecutor{}
	provider := newTestProvider(executor, &clock)

	_, err := provider.Complete(context.Background(), ai.Request{Prompt: "p", Images: []string{"abc"}})
	if !errors.Is(err, ErrImagesNeedMCP) || executor.calls != 0 {
		t.Fatalf("err=%v calls=%d", err, executor.calls)
	}
}

func TestProviderAcceptsFunction(t *testing.T) {
	clock := time.Now()
	provider := newTestProvider(&fakeExecutor{}, &clock)

	if !provider.AcceptsFunction(ai.FunctionAssistantChat) {
		t.Error("configured function must be accepted")
	}
	if provider.AcceptsFunction(ai.FunctionSearchExpansion) {
		t.Error("unconfigured function must be refused")
	}
	if provider.AcceptsFunction(ai.FunctionEmailSummary) || provider.AcceptsFunction(ai.FunctionEmailClassification) {
		t.Error("email functions must always be refused")
	}
}

func TestProviderQuotaBlocksUntilReset(t *testing.T) {
	clock := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	until := clock.Add(time.Hour)
	executor := &fakeExecutor{err: &QuotaError{Until: until}}
	provider := newTestProvider(executor, &clock)

	if _, err := provider.Complete(context.Background(), ai.Request{Prompt: "p"}); !errors.Is(err, ai.ErrProviderRateLimit) {
		t.Fatalf("expected rate limit, got %v", err)
	}
	if executor.calls != 1 {
		t.Fatalf("calls = %d", executor.calls)
	}

	clock = clock.Add(30 * time.Minute)
	_, err := provider.CompleteStream(context.Background(), ai.Request{Prompt: "p"}, func(string) error { return nil })
	var quotaError *QuotaError
	if !errors.As(err, &quotaError) || !quotaError.Until.Equal(until) || executor.calls != 1 {
		t.Fatalf("err=%v calls=%d", err, executor.calls)
	}
	if blockedUntil, isBlocked := provider.UnavailableUntil(); !isBlocked || !blockedUntil.Equal(until) {
		t.Errorf("UnavailableUntil = %v %v", blockedUntil, isBlocked)
	}

	clock = until.Add(time.Second)
	executor.err = nil
	if _, err := provider.Complete(context.Background(), ai.Request{Prompt: "p"}); err != nil {
		t.Fatal(err)
	}
	if executor.calls != 2 {
		t.Fatalf("calls = %d", executor.calls)
	}
	if _, isBlocked := provider.UnavailableUntil(); isBlocked {
		t.Error("must be available after reset")
	}
}
