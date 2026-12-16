package aiproviders

import (
	"bytes"
	"errors"
	"net/http"
	"slices"
	"testing"

	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

func newClaudeCLIService(t *testing.T) (*Service, *fakeRepository) {
	t.Helper()
	repository := newFakeRepository()
	service := NewService(repository, ai.Config{})
	if err := service.EnsureDefaults(); err != nil {
		t.Fatalf("EnsureDefaults: %v", err)
	}
	return service, repository
}

func TestEnsureDefaultsCreatesDisabledClaudeCLI(t *testing.T) {
	_, repository := newClaudeCLIService(t)

	claudeCLI, err := repository.GetByName(ProviderClaudeCLI)
	if err != nil {
		t.Fatalf("claude_cli not seeded: %v", err)
	}
	if claudeCLI.Enabled || claudeCLI.Model != "" || claudeCLI.BaseURL != "" {
		t.Fatalf("claude_cli must start disabled with empty model/base_url: %+v", claudeCLI)
	}
	ollama, _ := repository.GetByName(ProviderOllama)
	if claudeCLI.Priority <= ollama.Priority {
		t.Fatalf("claude_cli priority %d must be after ollama %d", claudeCLI.Priority, ollama.Priority)
	}
	params := claudeCLI.Params
	wantFunctions := []string{ai.FunctionImageClassification, ai.FunctionMusicArtistClusters, ai.FunctionAssistantChat, ai.FunctionAssistantAgent}
	if params.TimeoutSeconds != 600 || params.MaxRetries != 0 || params.BinaryPath != "claude" || params.BatchSize != 25 || !slices.Equal(params.AllowedFunctions, wantFunctions) {
		t.Fatalf("unexpected default params: %+v", params)
	}
}

func TestClaudeCLINameIsValidAndNeedsNoAPIKey(t *testing.T) {
	if !ProviderClaudeCLI.IsValid() || ProviderClaudeCLI.RequiresAPIKey() {
		t.Fatal("claude_cli must be valid and require no API key")
	}
	if !slices.Contains(AllProviderNames, ProviderClaudeCLI) {
		t.Fatal("claude_cli missing from AllProviderNames")
	}
}

func TestUpdateClaudeCLIValidation(t *testing.T) {
	tests := []struct {
		name    string
		params  ProviderParams
		wantErr error
	}{
		{"batch above range", ProviderParams{BatchSize: 101}, ErrClaudeCLIInvalidBatchSize},
		{"batch negative", ProviderParams{BatchSize: -1}, ErrClaudeCLIInvalidBatchSize},
		{"timeout below range", ProviderParams{TimeoutSeconds: 29}, ErrClaudeCLIInvalidTimeout},
		{"timeout above range", ProviderParams{TimeoutSeconds: 3601}, ErrClaudeCLIInvalidTimeout},
		{"unknown function", ProviderParams{AllowedFunctions: []string{"nope"}}, ErrClaudeCLIInvalidFunction},
		{"email classification", ProviderParams{AllowedFunctions: []string{ai.FunctionEmailClassification}}, ErrClaudeCLIInvalidFunction},
		{"email summary", ProviderParams{AllowedFunctions: []string{ai.FunctionAssistantChat, ai.FunctionEmailSummary}}, ErrClaudeCLIInvalidFunction},
		{"valid", ProviderParams{BatchSize: 100, TimeoutSeconds: 3600, AllowedFunctions: []string{ai.FunctionAssistantChat}}, nil},
		{"defaults with zeros", ProviderParams{}, nil},
		{"lower bounds", ProviderParams{BatchSize: 1, TimeoutSeconds: 30}, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service, _ := newClaudeCLIService(t)
			_, err := service.UpdateProvider(ProviderClaudeCLI, UpdateProviderDto{Enabled: true, Params: test.params})
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("err = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestUpdateClaudeCLIRefusedDoesNotPersist(t *testing.T) {
	service, repository := newClaudeCLIService(t)

	_, _ = service.UpdateProvider(ProviderClaudeCLI, UpdateProviderDto{Enabled: true, Params: ProviderParams{BatchSize: 500}})

	stored, _ := repository.GetByName(ProviderClaudeCLI)
	if stored.Enabled {
		t.Fatal("invalid update must not be persisted")
	}
}

func TestOtherProvidersKeepUnvalidatedParams(t *testing.T) {
	service, _ := newClaudeCLIService(t)

	_, err := service.UpdateProvider(ProviderOllama, UpdateProviderDto{Params: ProviderParams{BatchSize: 500, TimeoutSeconds: 5, AllowedFunctions: []string{ai.FunctionEmailSummary}}})

	if err != nil {
		t.Fatalf("other providers must not get claude_cli validation: %v", err)
	}
}

func TestUpdateProviderHandlerClaudeCLIValidationIs400(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		message string
	}{
		{"batch", ErrClaudeCLIInvalidBatchSize, "ERROR_AI_CLAUDE_CLI_INVALID_BATCH_SIZE"},
		{"timeout", ErrClaudeCLIInvalidTimeout, "ERROR_AI_CLAUDE_CLI_INVALID_TIMEOUT"},
		{"function", ErrClaudeCLIInvalidFunction, "ERROR_AI_CLAUDE_CLI_INVALID_FUNCTION"},
	}
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("LoadTranslations: %v", err)
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := NewHandler(&serviceMock{
				updateFn: func(ProviderName, UpdateProviderDto) (ProviderDto, error) { return ProviderDto{}, test.err },
			})
			ctx, rec := newTestContext(http.MethodPut, "/ai/providers/claude_cli", bytes.NewBufferString(`{"params":{}}`))
			ctx.Params = gin.Params{{Key: "name", Value: "claude_cli"}}

			handler.UpdateProviderHandler(ctx)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
			if bytes.Contains(rec.Body.Bytes(), []byte(test.message)) {
				t.Fatalf("message not translated: %s", rec.Body.String())
			}
		})
	}
}

func TestUpdateProviderHandlerDecodesClaudeCLIParams(t *testing.T) {
	var captured UpdateProviderDto
	handler := NewHandler(&serviceMock{
		updateFn: func(_ ProviderName, dto UpdateProviderDto) (ProviderDto, error) {
			captured = dto
			return ProviderDto{}, nil
		},
	})
	body := bytes.NewBufferString(`{"enabled":true,"params":{"binary_path":"/usr/bin/claude","config_dir":"/cfg","batch_size":10,"allowed_functions":["assistant_chat"]}}`)
	ctx, rec := newTestContext(http.MethodPut, "/ai/providers/claude_cli", body)
	ctx.Params = gin.Params{{Key: "name", Value: "claude_cli"}}

	handler.UpdateProviderHandler(ctx)

	params := captured.Params
	if rec.Code != http.StatusOK || params.BinaryPath != "/usr/bin/claude" || params.ConfigDir != "/cfg" || params.BatchSize != 10 || !slices.Equal(params.AllowedFunctions, []string{"assistant_chat"}) {
		t.Fatalf("claude_cli params did not decode: %d %+v", rec.Code, params)
	}
}
