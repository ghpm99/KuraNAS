package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nas-go/api/internal/api/v1/aiproviders"
	"nas-go/api/internal/mcpserver"
	"nas-go/api/pkg/ai"

	"github.com/gin-gonic/gin"
)

func claudeCLIModel(isEnabled bool) aiproviders.ProviderModel {
	return aiproviders.ProviderModel{
		Name:    aiproviders.ProviderClaudeCLI,
		Enabled: isEnabled,
		Params: aiproviders.ProviderParams{
			TimeoutSeconds:   600,
			BinaryPath:       "claude",
			AllowedFunctions: []string{ai.FunctionAssistantChat},
		},
	}
}

func TestBuildProvidersFromModelsIncludesEnabledClaudeCLI(t *testing.T) {
	providers, named := buildProvidersFromModels([]aiproviders.ProviderModel{claudeCLIModel(true)}, ai.Config{}, nil)

	if len(providers) != 1 || named[string(aiproviders.ProviderClaudeCLI)] == nil {
		t.Fatalf("claude_cli must be in the chain and named map: %d providers", len(providers))
	}
	provider := named[string(aiproviders.ProviderClaudeCLI)]
	if provider.Name() != "claude_cli" {
		t.Fatalf("name = %q", provider.Name())
	}
	filter, isFilter := provider.(ai.FunctionFilter)
	if !isFilter {
		t.Fatal("claude_cli must implement ai.FunctionFilter through the wrappers")
	}
	if !filter.AcceptsFunction(ai.FunctionAssistantChat) {
		t.Fatal("allowed function must be accepted")
	}
	for _, function := range []string{ai.FunctionEmailClassification, ai.FunctionEmailSummary} {
		if filter.AcceptsFunction(function) {
			t.Fatalf("e-mail function %s must be refused", function)
		}
	}
}

func TestBuildProvidersFromModelsSkipsDisabledClaudeCLI(t *testing.T) {
	providers, named := buildProvidersFromModels([]aiproviders.ProviderModel{claudeCLIModel(false)}, ai.Config{}, nil)

	if len(providers) != 0 || len(named) != 0 {
		t.Fatalf("disabled claude_cli must be excluded: %d / %d", len(providers), len(named))
	}
}

func TestMCPRouteFollowsClaudeCLIProviderSwap(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := ai.NewManager(nil)
	context := &AppContext{AI: manager, MCPRuns: mcpserver.NewRegistry(func() time.Time { return time.Now() })}
	router := gin.New()
	registerMCPRoutesBeforeGzip(router, context)

	statusOf := func() int {
		request := httptest.NewRequest(http.MethodPost, mcpserver.RoutePath, nil)
		request.RemoteAddr = "127.0.0.1:5555"
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		return recorder.Code
	}

	if status := statusOf(); status != http.StatusServiceUnavailable {
		t.Fatalf("provider disabled: status = %d, want 503", status)
	}

	providers, named := buildProvidersFromModels([]aiproviders.ProviderModel{claudeCLIModel(true)}, ai.Config{}, nil)
	manager.Swap(buildServiceFromProviders(providers))
	manager.SwapNamed(named)
	if status := statusOf(); status == http.StatusServiceUnavailable {
		t.Fatal("provider enabled: must stop answering 503")
	}

	manager.SwapNamed(nil)
	if status := statusOf(); status != http.StatusServiceUnavailable {
		t.Fatalf("provider disabled again: status = %d, want 503", status)
	}
}
