package aiproviders

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/ai/providers/claudecli"
	"nas-go/api/pkg/i18n"
)

const (
	claudeCLITestPrompt         = "Responda somente: ok"
	claudeCLITestMaxTimeout     = 60 * time.Second
	claudeCLITestReasonNotFound = "not_found"
	claudeCLITestReasonNoLogin  = "not_logged_in"
	claudeCLITestReasonQuota    = "quota"
	claudeCLITestReasonTimeout  = "timeout"
	claudeCLITestReasonFailed   = "failed"
)

// ClaudeCLIProbe is the slice of the CLI runner used by the provider test.
type ClaudeCLIProbe interface {
	Version(ctx context.Context) (string, error)
	Run(ctx context.Context, input claudecli.RunInput) (claudecli.RunOutput, error)
}

// ClaudeCLIProbeFactory builds a probe from the persisted configuration.
type ClaudeCLIProbeFactory func(config claudecli.Config) ClaudeCLIProbe

// NewClaudeCLIProbe builds the real CLI runner as a probe.
func NewClaudeCLIProbe(config claudecli.Config) ClaudeCLIProbe {
	return claudecli.NewRunner(config, time.Now)
}

// ClaudeCLITestResult is the outcome of testing the Claude CLI provider.
type ClaudeCLITestResult struct {
	OK               bool       `json:"ok"`
	Version          string     `json:"version,omitempty"`
	Model            string     `json:"model,omitempty"`
	Reason           string     `json:"reason,omitempty"`
	Message          string     `json:"message,omitempty"`
	UnavailableUntil *time.Time `json:"unavailable_until,omitempty"`
}

// ClaudeCLILastTest is the remembered summary of the latest provider test.
type ClaudeCLILastTest struct {
	OK       bool      `json:"ok"`
	Reason   string    `json:"reason,omitempty"`
	TestedAt time.Time `json:"tested_at"`
}

type ClaudeCLITestServiceInterface interface {
	Test(ctx context.Context) (ClaudeCLITestResult, error)
	LastTest() (ClaudeCLILastTest, bool)
}

// ClaudeCLITestService runs one minimal execution of the CLI with the stored
// configuration, on its own runner, and remembers the latest outcome.
type ClaudeCLITestService struct {
	repository RepositoryInterface
	newProbe   ClaudeCLIProbeFactory
	now        func() time.Time

	mutex      sync.Mutex
	lastTest   ClaudeCLILastTest
	hasResults bool
}

func NewClaudeCLITestService(repository RepositoryInterface, newProbe ClaudeCLIProbeFactory) *ClaudeCLITestService {
	return &ClaudeCLITestService{repository: repository, newProbe: newProbe, now: time.Now}
}

func (service *ClaudeCLITestService) Test(ctx context.Context) (ClaudeCLITestResult, error) {
	model, err := service.repository.GetByName(ProviderClaudeCLI)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return ClaudeCLITestResult{}, err
	}
	config := claudeCLIConfigFromModel(model)
	result := service.runMinimalExecution(ctx, service.newProbe(config), config.Timeout)
	service.rememberTest(result)
	return result, nil
}

func (service *ClaudeCLITestService) LastTest() (ClaudeCLILastTest, bool) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return service.lastTest, service.hasResults
}

func (service *ClaudeCLITestService) rememberTest(result ClaudeCLITestResult) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.lastTest = ClaudeCLILastTest{OK: result.OK, Reason: result.Reason, TestedAt: service.now()}
	service.hasResults = true
}

func (service *ClaudeCLITestService) runMinimalExecution(ctx context.Context, probe ClaudeCLIProbe, configuredTimeout time.Duration) ClaudeCLITestResult {
	version, err := probe.Version(ctx)
	if err != nil {
		return failedTestResult(err)
	}
	runContext, cancelRun := context.WithTimeout(ctx, minDuration(configuredTimeout, claudeCLITestMaxTimeout))
	defer cancelRun()
	output, err := probe.Run(runContext, claudecli.RunInput{Prompt: claudeCLITestPrompt, PersistSession: false})
	if err != nil {
		return failedTestResult(err)
	}
	return ClaudeCLITestResult{OK: true, Version: version, Model: output.Model}
}

func claudeCLIConfigFromModel(model ProviderModel) claudecli.Config {
	timeout := time.Duration(model.Params.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = DefaultClaudeCLITimeoutSeconds * time.Second
	}
	return claudecli.Config{
		BinaryPath: model.Params.BinaryPath,
		ConfigDir:  model.Params.ConfigDir,
		Model:      model.Model,
		Timeout:    timeout,
	}
}

func minDuration(first time.Duration, second time.Duration) time.Duration {
	if first < second {
		return first
	}
	return second
}

func failedTestResult(err error) ClaudeCLITestResult {
	var quotaError *claudecli.QuotaError
	switch {
	case errors.Is(err, claudecli.ErrBinaryNotFound):
		return failedResult(claudeCLITestReasonNotFound, i18n.GetMessage("AI_CLAUDE_CLI_TEST_NOT_FOUND"))
	case errors.Is(err, ai.ErrProviderAuth):
		return failedResult(claudeCLITestReasonNoLogin, i18n.GetMessage("AI_CLAUDE_CLI_TEST_NOT_LOGGED_IN"))
	case errors.As(err, &quotaError):
		return quotaFailedResult(quotaError.Until)
	case errors.Is(err, ai.ErrProviderTimeout):
		return failedResult(claudeCLITestReasonTimeout, i18n.GetMessage("AI_CLAUDE_CLI_TEST_TIMEOUT"))
	default:
		return failedResult(claudeCLITestReasonFailed, i18n.GetMessage("AI_CLAUDE_CLI_TEST_FAILED"))
	}
}

func failedResult(reason string, message string) ClaudeCLITestResult {
	return ClaudeCLITestResult{Reason: reason, Message: message}
}

func quotaFailedResult(until time.Time) ClaudeCLITestResult {
	result := failedResult(claudeCLITestReasonQuota, i18n.Translate("AI_CLAUDE_CLI_TEST_QUOTA", until.Local().Format("15:04")))
	result.UnavailableUntil = &until
	return result
}
