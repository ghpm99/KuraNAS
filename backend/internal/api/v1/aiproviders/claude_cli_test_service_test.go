package aiproviders

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/ai/providers/claudecli"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
)

const secretConfigDir = "/home/owner/.secret-claude-config"

type fakeProbe struct {
	version     string
	versionErr  error
	output      claudecli.RunOutput
	runErr      error
	runInput    claudecli.RunInput
	runDeadline time.Duration
}

func (probe *fakeProbe) Version(context.Context) (string, error) {
	return probe.version, probe.versionErr
}

func (probe *fakeProbe) Run(ctx context.Context, input claudecli.RunInput) (claudecli.RunOutput, error) {
	probe.runInput = input
	if deadline, hasDeadline := ctx.Deadline(); hasDeadline {
		probe.runDeadline = time.Until(deadline)
	}
	return probe.output, probe.runErr
}

func newClaudeCLITestServiceFor(t *testing.T, probe *fakeProbe, model ProviderModel) (*ClaudeCLITestService, *claudecli.Config) {
	t.Helper()
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("LoadTranslations: %v", err)
	}
	repository := newFakeRepository()
	model.Name = ProviderClaudeCLI
	repository.providers[ProviderClaudeCLI] = model
	var receivedConfig claudecli.Config
	service := NewClaudeCLITestService(repository, func(config claudecli.Config) ClaudeCLIProbe {
		receivedConfig = config
		return probe
	})
	return service, &receivedConfig
}

func TestClaudeCLITestSuccess(t *testing.T) {
	probe := &fakeProbe{version: "2.1.0", output: claudecli.RunOutput{Model: "claude-sonnet"}}
	model := ProviderModel{Enabled: false, Params: ProviderParams{BinaryPath: "/bin/claude", ConfigDir: secretConfigDir, TimeoutSeconds: 600}}
	service, receivedConfig := newClaudeCLITestServiceFor(t, probe, model)

	result, err := service.Test(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	if !result.OK || result.Version != "2.1.0" || result.Model != "claude-sonnet" {
		t.Fatalf("unexpected result %+v", result)
	}
	if receivedConfig.BinaryPath != "/bin/claude" || receivedConfig.ConfigDir != secretConfigDir {
		t.Fatalf("stored config not used: %+v", receivedConfig)
	}
	if probe.runInput.Prompt != "Responda somente: ok" || probe.runInput.PersistSession || probe.runInput.MCPConfigJSON != "" {
		t.Fatalf("unexpected run input %+v", probe.runInput)
	}
	if probe.runDeadline <= 50*time.Second || probe.runDeadline > 60*time.Second {
		t.Fatalf("expected 60s timeout, got %v", probe.runDeadline)
	}
}

func TestClaudeCLITestUsesConfiguredTimeoutWhenSmaller(t *testing.T) {
	probe := &fakeProbe{}
	service, _ := newClaudeCLITestServiceFor(t, probe, ProviderModel{Params: ProviderParams{TimeoutSeconds: 30}})

	if _, err := service.Test(context.Background()); err != nil {
		t.Fatal(err)
	}

	if probe.runDeadline > 30*time.Second {
		t.Fatalf("expected at most 30s, got %v", probe.runDeadline)
	}
}

func TestClaudeCLITestFailureReasons(t *testing.T) {
	until := time.Date(2026, 12, 16, 14, 30, 0, 0, time.Local)
	tests := []struct {
		name       string
		probe      *fakeProbe
		reason     string
		messageKey string
	}{
		{"not found", &fakeProbe{versionErr: claudecli.ErrBinaryNotFound}, "not_found", "AI_CLAUDE_CLI_TEST_NOT_FOUND"},
		{"not logged in", &fakeProbe{runErr: fmt.Errorf("x: %w", ai.ErrProviderAuth)}, "not_logged_in", "AI_CLAUDE_CLI_TEST_NOT_LOGGED_IN"},
		{"quota", &fakeProbe{runErr: &claudecli.QuotaError{Until: until}}, "quota", ""},
		{"timeout", &fakeProbe{runErr: fmt.Errorf("x: %w", ai.ErrProviderTimeout)}, "timeout", "AI_CLAUDE_CLI_TEST_TIMEOUT"},
		{"failed", &fakeProbe{runErr: errors.New("boom")}, "failed", "AI_CLAUDE_CLI_TEST_FAILED"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service, _ := newClaudeCLITestServiceFor(t, test.probe, ProviderModel{})

			result, err := service.Test(context.Background())

			if err != nil {
				t.Fatal(err)
			}
			if result.OK || result.Reason != test.reason {
				t.Fatalf("unexpected result %+v", result)
			}
			if result.Message == "" || strings.HasPrefix(result.Message, "AI_CLAUDE_CLI") {
				t.Fatalf("message must be translated, got %q", result.Message)
			}
			if test.messageKey != "" && result.Message != i18n.GetMessage(test.messageKey) {
				t.Fatalf("unexpected message %q", result.Message)
			}
			if test.reason == "quota" {
				if result.UnavailableUntil == nil || !result.UnavailableUntil.Equal(until) || !strings.Contains(result.Message, "14:30") {
					t.Fatalf("quota must carry until and HH:MM: %+v", result)
				}
			}
		})
	}
}

func TestClaudeCLITestRemembersLastResult(t *testing.T) {
	probe := &fakeProbe{versionErr: claudecli.ErrBinaryNotFound}
	service, _ := newClaudeCLITestServiceFor(t, probe, ProviderModel{})
	fixedNow := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return fixedNow }

	if _, hasLastTest := service.LastTest(); hasLastTest {
		t.Fatal("no test should be remembered yet")
	}
	if _, err := service.Test(context.Background()); err != nil {
		t.Fatal(err)
	}

	lastTest, hasLastTest := service.LastTest()
	if !hasLastTest || lastTest.OK || lastTest.Reason != "not_found" || !lastTest.TestedAt.Equal(fixedNow) {
		t.Fatalf("unexpected last test %+v", lastTest)
	}
}

type failingRepository struct{ *fakeRepository }

func (failingRepository) GetByName(ProviderName) (ProviderModel, error) {
	return ProviderModel{}, errors.New("db down " + secretConfigDir)
}

func TestTestClaudeCLIHandlerResponses(t *testing.T) {
	probe := &fakeProbe{version: "2.1.0", output: claudecli.RunOutput{Model: "m"}}
	service, _ := newClaudeCLITestServiceFor(t, probe, ProviderModel{Params: ProviderParams{ConfigDir: secretConfigDir}})
	handler := NewHandler(&serviceMock{})
	handler.SetClaudeCLI(service, nil)
	ctx, rec := newTestContext(http.MethodPost, "/ai/providers/claude_cli/test", nil)

	handler.TestClaudeCLIHandler(ctx)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ok"] != true || body["version"] != "2.1.0" || body["model"] != "m" {
		t.Fatalf("unexpected body %v", body)
	}
	if strings.Contains(rec.Body.String(), secretConfigDir) {
		t.Fatal("config dir leaked in response")
	}
}

func TestTestClaudeCLIHandlerFailureBody(t *testing.T) {
	probe := &fakeProbe{runErr: &claudecli.QuotaError{Until: time.Now().Add(time.Hour)}}
	service, _ := newClaudeCLITestServiceFor(t, probe, ProviderModel{})
	handler := NewHandler(&serviceMock{})
	handler.SetClaudeCLI(service, nil)
	ctx, rec := newTestContext(http.MethodPost, "/x", nil)

	handler.TestClaudeCLIHandler(ctx)

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || body["ok"] != false || body["reason"] != "quota" || body["unavailable_until"] == nil || body["message"] == "" {
		t.Fatalf("unexpected response %d %v", rec.Code, body)
	}
}

func TestTestClaudeCLIHandlerConfigurationErrorIs500WithoutLeak(t *testing.T) {
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatal(err)
	}
	var logOutput bytes.Buffer
	applog.Setup(applog.Options{Writer: &logOutput})
	t.Cleanup(func() { applog.Setup(applog.Options{}) })
	service := NewClaudeCLITestService(failingRepository{newFakeRepository()}, func(claudecli.Config) ClaudeCLIProbe { return &fakeProbe{} })
	handler := NewHandler(&serviceMock{})
	handler.SetClaudeCLI(service, nil)
	ctx, rec := newTestContext(http.MethodPost, "/x", nil)

	handler.TestClaudeCLIHandler(ctx)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), i18n.GetMessage("ERROR_AI_CLAUDE_CLI_TEST_LOAD")) {
		t.Fatalf("expected translated message, got %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "db down") {
		t.Fatal("raw error leaked")
	}
}

func TestClaudeCLIHandlersDoNotLogConfigDir(t *testing.T) {
	var logOutput bytes.Buffer
	applog.Setup(applog.Options{Writer: &logOutput})
	t.Cleanup(func() { applog.Setup(applog.Options{}) })
	probe := &fakeProbe{runErr: errors.New("failed in " + secretConfigDir)}
	service, _ := newClaudeCLITestServiceFor(t, probe, ProviderModel{Params: ProviderParams{ConfigDir: secretConfigDir}})
	handler := NewHandler(&serviceMock{})
	handler.SetClaudeCLI(service, nil)
	ctx, rec := newTestContext(http.MethodPost, "/x", nil)

	handler.TestClaudeCLIHandler(ctx)

	if strings.Contains(rec.Body.String(), secretConfigDir) || strings.Contains(logOutput.String(), secretConfigDir) {
		t.Fatal("config dir leaked")
	}
}
