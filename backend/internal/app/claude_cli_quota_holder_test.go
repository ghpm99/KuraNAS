package app

import (
	"context"
	"github.com/gin-gonic/gin"
	"nas-go/api/internal/api/v1/aiproviders"
	"testing"
	"time"

	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/ai/providers/claudecli"
)

type quotaExecutor struct{ until time.Time }

func (executor quotaExecutor) Run(context.Context, claudecli.RunInput) (claudecli.RunOutput, error) {
	return claudecli.RunOutput{}, &claudecli.QuotaError{Until: executor.until}
}

func TestQuotaHolderFollowsChainProviderThroughWrappers(t *testing.T) {
	until := time.Now().Add(time.Hour)
	base := claudecli.New(claudecli.Config{AllowedFunctions: []string{ai.FunctionAssistantChat}}, claudecli.WithExecutor(quotaExecutor{until: until}))
	_, _ = base.Complete(context.Background(), ai.Request{Function: ai.FunctionAssistantChat, Prompt: "x"})
	wrapped := ai.WithUsageRecording(ai.WithRetry(base, 1, 0), nopRecorder{})
	holder := &claudeCLIQuotaHolder{}

	if _, isBlocked := holder.UnavailableUntil(); isBlocked {
		t.Fatal("empty holder must not be blocked")
	}
	holder.Set(findClaudeCLIProvider(wrapped))
	blockedUntil, isBlocked := holder.UnavailableUntil()
	if !isBlocked || !blockedUntil.Equal(until) {
		t.Fatalf("expected block until %v, got %v %v", until, blockedUntil, isBlocked)
	}

	holder.Set(findClaudeCLIProvider(nil))
	if _, isBlocked := holder.UnavailableUntil(); isBlocked {
		t.Fatal("rebuild without provider must clear the block")
	}
}

type nopRecorder struct{}

func (nopRecorder) RecordUsage(context.Context, ai.UsageRecord) error { return nil }

func TestRegisterAIProvidersRoutesRegistersClaudeCLIEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	appContext := &AppContext{AIProviders: &AIProvidersContext{Handler: aiproviders.NewHandler(nil)}}

	RegisterAIProvidersRoutes(router.Group("/api/v1"), appContext)

	registered := map[string]bool{}
	for _, route := range router.Routes() {
		registered[route.Method+" "+route.Path] = true
	}
	for _, expected := range []string{"POST /api/v1/ai/providers/claude_cli/test", "GET /api/v1/ai/providers/claude_cli/status"} {
		if !registered[expected] {
			t.Errorf("%s not registered", expected)
		}
	}
}
