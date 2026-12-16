package claudecli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"nas-go/api/pkg/ai"
)

const successStream = `{"type":"system","subtype":"init","session_id":"sess-1","model":"claude-test"}
not json at all
{"type":"unknown_kind"}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"Ol"}}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"a"}}}
{"type":"assistant","message":{"content":[{"type":"text","text":"Ola"}]}}
{"type":"result","subtype":"success","is_error":false,"result":"Ola final","session_id":"sess-2","usage":{"input_tokens":11,"output_tokens":7}}
`

func argumentFollowedBy(arguments []string, flag string, value string) bool {
	for index, argument := range arguments {
		if argument == flag && index+1 < len(arguments) && arguments[index+1] == value {
			return true
		}
	}
	return false
}

func TestRunnerFixedArgumentsAndIsolation(t *testing.T) {
	harness := newHelperHarness(t, Config{}, helperScenario{jsonLines: successStream})
	secretPrompt := "PROMPT-SECRETO-123"

	_, err := harness.runner.Run(context.Background(), RunInput{Prompt: secretPrompt, SystemPrompt: "sistema"})
	if err != nil {
		t.Fatal(err)
	}

	record := harness.record(t)
	for _, flag := range []string{"-p", "--strict-mcp-config", "--disable-slash-commands", "--verbose", "--no-session-persistence"} {
		if !slices.Contains(record.Arguments, flag) {
			t.Errorf("missing %s in %v", flag, record.Arguments)
		}
	}
	if !argumentFollowedBy(record.Arguments, "--output-format", "stream-json") {
		t.Errorf("missing stream-json: %v", record.Arguments)
	}
	if !argumentFollowedBy(record.Arguments, "--tools", "") {
		t.Errorf("--tools must be followed by an empty argument: %v", record.Arguments)
	}
	if !argumentFollowedBy(record.Arguments, "--settings", `{"disableAllHooks":true}`) {
		t.Errorf("missing disableAllHooks settings: %v", record.Arguments)
	}
	if !argumentFollowedBy(record.Arguments, "--system-prompt", "sistema") {
		t.Errorf("missing system prompt: %v", record.Arguments)
	}
	for _, flag := range []string{"--mcp-config", "--allowedTools", "--resume", "--model", "--include-partial-messages"} {
		if slices.Contains(record.Arguments, flag) {
			t.Errorf("unexpected %s in %v", flag, record.Arguments)
		}
	}
	for _, argument := range record.Arguments {
		if strings.Contains(argument, secretPrompt) {
			t.Fatalf("prompt leaked into arguments: %v", record.Arguments)
		}
	}
	if record.Stdin != secretPrompt {
		t.Errorf("prompt must arrive on stdin, got %q", record.Stdin)
	}
	if record.HasConfigDir && os.Getenv("CLAUDE_CONFIG_DIR") == "" {
		t.Errorf("CLAUDE_CONFIG_DIR must be absent when not configured")
	}
	if len(record.WorkingDirKids) != 0 {
		t.Errorf("working directory must be empty: %v", record.WorkingDirKids)
	}
	if _, statErr := os.Stat(record.WorkingDir); !os.IsNotExist(statErr) {
		t.Errorf("working directory must be removed, stat err: %v", statErr)
	}
}

func TestRunnerOptionalArguments(t *testing.T) {
	config := Config{Model: "sonnet", ConfigDir: "/pasta/config"}
	harness := newHelperHarness(t, config, helperScenario{jsonLines: successStream})

	_, err := harness.runner.Run(context.Background(), RunInput{
		Prompt:           "p",
		MCPConfigJSON:    `{"mcpServers":{}}`,
		AllowedMCPServer: "kuranas",
		ResumeSessionID:  "sess-9",
		PersistSession:   true,
		OnText:           func(string) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}

	record := harness.record(t)
	checks := map[string]string{
		"--model":        "sonnet",
		"--allowedTools": "mcp__kuranas",
		"--resume":       "sess-9",
	}
	if record.MCPConfig != `{"mcpServers":{}}` {
		t.Errorf("mcp config file content: %q", record.MCPConfig)
	}
	if !argumentFollowedBy(record.Arguments, "--mcp-config", filepath.Join(record.WorkingDir, mcpConfigFileName)) {
		t.Errorf("mcp config must be a file inside the run directory: %v", record.Arguments)
	}
	for _, argument := range record.Arguments {
		if strings.Contains(argument, "mcpServers") {
			t.Errorf("mcp config json must not travel on the command line: %v", record.Arguments)
		}
	}
	for flag, value := range checks {
		if !argumentFollowedBy(record.Arguments, flag, value) {
			t.Errorf("expected %s %s in %v", flag, value, record.Arguments)
		}
	}
	if slices.Contains(record.Arguments, "--no-session-persistence") {
		t.Errorf("persisting session must not pass --no-session-persistence")
	}
	if !slices.Contains(record.Arguments, "--include-partial-messages") {
		t.Errorf("streaming must pass --include-partial-messages")
	}
	if !record.HasConfigDir || record.ConfigDir != "/pasta/config" {
		t.Errorf("CLAUDE_CONFIG_DIR not propagated: %+v", record)
	}
}

func TestRunnerParsesStream(t *testing.T) {
	harness := newHelperHarness(t, Config{}, helperScenario{jsonLines: successStream})
	var chunks []string

	output, err := harness.runner.Run(context.Background(), RunInput{
		Prompt: "p",
		OnText: func(chunk string) error { chunks = append(chunks, chunk); return nil },
	})
	if err != nil {
		t.Fatal(err)
	}

	if output.FinalText != "Ola final" || output.SessionID != "sess-2" || output.Model != "claude-test" {
		t.Errorf("unexpected output: %+v", output)
	}
	if output.InputTokens != 11 || output.OutputTokens != 7 {
		t.Errorf("unexpected tokens: %+v", output)
	}
	if !slices.Equal(chunks, []string{"Ol", "a"}) {
		t.Errorf("unexpected chunks: %v", chunks)
	}
}

func TestRunnerFallsBackToAssistantText(t *testing.T) {
	stream := `{"type":"assistant","message":{"content":[{"type":"text","text":"so assistente"}]}}
{"type":"result","subtype":"success","is_error":false}
`
	harness := newHelperHarness(t, Config{}, helperScenario{jsonLines: stream})

	output, err := harness.runner.Run(context.Background(), RunInput{Prompt: "p"})
	if err != nil || output.FinalText != "so assistente" {
		t.Fatalf("unexpected: %+v %v", output, err)
	}
}

func TestRunnerOnTextErrorAborts(t *testing.T) {
	harness := newHelperHarness(t, Config{}, helperScenario{jsonLines: successStream})
	stopped := errors.New("stop")

	_, err := harness.runner.Run(context.Background(), RunInput{
		Prompt: "p",
		OnText: func(string) error { return stopped },
	})
	if !errors.Is(err, stopped) {
		t.Fatalf("expected stop error, got %v", err)
	}
}

func TestRunnerBinaryNotFound(t *testing.T) {
	runner := NewRunner(Config{BinaryPath: "/nao/existe/claude-inexistente"}, time.Now)

	_, err := runner.Run(context.Background(), RunInput{Prompt: "p"})
	if !errors.Is(err, ErrBinaryNotFound) {
		t.Fatalf("expected ErrBinaryNotFound, got %v", err)
	}
}

func TestRunnerErrorResultDoesNotLeakOutput(t *testing.T) {
	stream := `{"type":"result","subtype":"error_during_execution","is_error":true,"result":"conteudo /home/dono/segredo"}
`
	harness := newHelperHarness(t, Config{}, helperScenario{jsonLines: stream, exitCode: 1})

	_, err := harness.runner.Run(context.Background(), RunInput{Prompt: "p"})
	if !errors.Is(err, ErrRunFailed) {
		t.Fatalf("expected ErrRunFailed, got %v", err)
	}
	if strings.Contains(err.Error(), "segredo") || strings.Contains(err.Error(), "/home") {
		t.Errorf("error leaks output: %v", err)
	}
	if !strings.Contains(err.Error(), "error_during_execution") || !strings.Contains(err.Error(), "exit_code=1") {
		t.Errorf("error should carry subtype and exit code: %v", err)
	}
}

func TestRunnerNoResultWithFailingExit(t *testing.T) {
	harness := newHelperHarness(t, Config{}, helperScenario{exitCode: 3, stderr: "boom /home/x"})

	_, err := harness.runner.Run(context.Background(), RunInput{Prompt: "p"})
	if !errors.Is(err, ErrRunFailed) || strings.Contains(err.Error(), "boom") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunnerAuthFailure(t *testing.T) {
	stream := `{"type":"result","subtype":"success","is_error":true,"result":"Not logged in - please run /login"}
`
	harness := newHelperHarness(t, Config{}, helperScenario{jsonLines: stream, exitCode: 1})

	_, err := harness.runner.Run(context.Background(), RunInput{Prompt: "p"})
	if !errors.Is(err, ai.ErrProviderAuth) {
		t.Fatalf("expected ErrProviderAuth, got %v", err)
	}
}

func TestRunnerQuotaFailures(t *testing.T) {
	fixedNow := time.Date(2026, 12, 16, 10, 0, 0, 0, time.Local)
	cases := []struct {
		name     string
		text     string
		expected time.Time
	}{
		{"unix timestamp", "Claude AI usage limit reached|1900000000", time.Unix(1900000000, 0)},
		{"clock pm", "You've hit your limit. Your limit resets 3pm (America/Sao_Paulo)", time.Date(2026, 12, 16, 15, 0, 0, 0, time.Local)},
		{"clock with minutes", "limit reached, resets 3:30pm", time.Date(2026, 12, 16, 15, 30, 0, 0, time.Local)},
		{"clock 24h next day", "limit reached, resets 09:00", time.Date(2026, 12, 17, 9, 0, 0, 0, time.Local)},
		{"no time", "usage limit reached, will reset later", fixedNow.Add(30 * time.Minute)},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			stream := `{"type":"result","subtype":"success","is_error":true,"result":"` + testCase.text + `"}` + "\n"
			harness := newHelperHarness(t, Config{}, helperScenario{jsonLines: stream, exitCode: 1})
			harness.runner.now = func() time.Time { return fixedNow }

			_, err := harness.runner.Run(context.Background(), RunInput{Prompt: "p"})

			var quotaError *QuotaError
			if !errors.As(err, &quotaError) || !errors.Is(err, ai.ErrProviderRateLimit) {
				t.Fatalf("expected QuotaError, got %v", err)
			}
			if !quotaError.Until.Equal(testCase.expected) {
				t.Errorf("until = %v, want %v", quotaError.Until, testCase.expected)
			}
		})
	}
}
