package claudecli

import (
	"context"
	"errors"
	"testing"
	"time"

	"nas-go/api/pkg/ai"
)

type scriptedExecutor struct {
	inputs   []RunInput
	failures []error
	output   RunOutput
}

func (executor *scriptedExecutor) Run(_ context.Context, input RunInput) (RunOutput, error) {
	attempt := len(executor.inputs)
	executor.inputs = append(executor.inputs, input)
	if attempt < len(executor.failures) && executor.failures[attempt] != nil {
		return RunOutput{}, executor.failures[attempt]
	}
	if input.OnText != nil {
		_ = input.OnText(executor.output.FinalText)
	}
	return executor.output, nil
}

func newAssistantProvider(executor Executor, starter TaskRunStarter) *Provider {
	options := []Option{WithExecutor(executor), WithClock(time.Now)}
	if starter != nil {
		options = append(options, WithTaskRunStarter(starter))
	}
	return New(Config{AllowedFunctions: []string{ai.FunctionAssistantChat, ai.FunctionAssistantAgent}}, options...)
}

func assistantRequest(sessionID string) ai.Request {
	return ai.Request{
		Function:      ai.FunctionAssistantChat,
		SystemPrompt:  "sistema",
		Prompt:        "transcript",
		LatestMessage: "nova",
		SessionID:     sessionID,
	}
}

func TestAssistantWithoutSessionSendsTranscriptAndOpensMCPContext(t *testing.T) {
	starter := &fakeTaskRunStarter{}
	executor := &scriptedExecutor{output: RunOutput{FinalText: "oi", SessionID: "s-1"}}
	provider := newAssistantProvider(executor, starter)

	response, err := provider.Complete(context.Background(), assistantRequest(""))
	if err != nil {
		t.Fatal(err)
	}

	input := executor.inputs[0]
	if input.Prompt != "transcript" || input.ResumeSessionID != "" || !input.PersistSession {
		t.Errorf("input = %+v", input)
	}
	if input.MCPConfigJSON == "" || input.AllowedMCPServer != MCPServerName {
		t.Errorf("mcp not wired: %+v", input)
	}
	if len(starter.functions) != 1 || starter.functions[0] != ai.FunctionAssistantChat || starter.taskSets[0] != nil {
		t.Errorf("starter = %+v", starter)
	}
	if !starter.runs[0].ended {
		t.Error("mcp run must end")
	}
	if starter.ttls[0] != defaultTimeout+taskRunGracePeriod {
		t.Errorf("ttl = %v", starter.ttls[0])
	}
	if response.SessionID != "s-1" || response.Provider != providerName {
		t.Errorf("response = %+v", response)
	}
}

func TestAssistantWithoutStarterRunsWithoutMCP(t *testing.T) {
	executor := &scriptedExecutor{output: RunOutput{FinalText: "oi"}}
	provider := newAssistantProvider(executor, nil)

	if _, err := provider.Complete(context.Background(), assistantRequest("")); err != nil {
		t.Fatal(err)
	}

	if input := executor.inputs[0]; input.MCPConfigJSON != "" || input.AllowedMCPServer != "" || !input.PersistSession {
		t.Errorf("input = %+v", input)
	}
}

func TestAssistantWithSessionResumesWithLatestMessage(t *testing.T) {
	executor := &scriptedExecutor{output: RunOutput{FinalText: "oi", SessionID: "s-1"}}
	provider := newAssistantProvider(executor, &fakeTaskRunStarter{})

	if _, err := provider.Complete(context.Background(), assistantRequest("s-1")); err != nil {
		t.Fatal(err)
	}

	if len(executor.inputs) != 1 {
		t.Fatalf("runs = %d", len(executor.inputs))
	}
	if input := executor.inputs[0]; input.ResumeSessionID != "s-1" || input.Prompt != "nova" || !input.PersistSession {
		t.Errorf("input = %+v", input)
	}
}

func TestAssistantResumeWithoutLatestMessageFallsBackToPrompt(t *testing.T) {
	executor := &scriptedExecutor{output: RunOutput{FinalText: "oi"}}
	provider := newAssistantProvider(executor, nil)
	request := assistantRequest("s-1")
	request.LatestMessage = ""

	if _, err := provider.Complete(context.Background(), request); err != nil {
		t.Fatal(err)
	}

	if input := executor.inputs[0]; input.ResumeSessionID != "s-1" || input.Prompt != "transcript" {
		t.Errorf("input = %+v", input)
	}
}

func TestAssistantRetriesOnceWithTranscriptWhenResumeFails(t *testing.T) {
	starter := &fakeTaskRunStarter{}
	executor := &scriptedExecutor{
		failures: []error{ErrRunFailed},
		output:   RunOutput{FinalText: "oi", SessionID: "s-2"},
	}
	provider := newAssistantProvider(executor, starter)

	response, err := provider.Complete(context.Background(), assistantRequest("s-1"))
	if err != nil {
		t.Fatal(err)
	}

	if len(executor.inputs) != 2 {
		t.Fatalf("runs = %d", len(executor.inputs))
	}
	if retry := executor.inputs[1]; retry.ResumeSessionID != "" || retry.Prompt != "transcript" || !retry.PersistSession {
		t.Errorf("retry = %+v", retry)
	}
	if len(starter.runs) != 1 || response.SessionID != "s-2" {
		t.Errorf("runs=%d response=%+v", len(starter.runs), response)
	}
}

func TestAssistantRetryFailureIsReturned(t *testing.T) {
	executor := &scriptedExecutor{failures: []error{ErrRunFailed, ErrRunFailed}}
	provider := newAssistantProvider(executor, nil)

	_, err := provider.Complete(context.Background(), assistantRequest("s-1"))

	if !errors.Is(err, ErrRunFailed) || len(executor.inputs) != 2 {
		t.Fatalf("err=%v runs=%d", err, len(executor.inputs))
	}
}

func TestAssistantDoesNotRetryOnQuotaAuthOrTimeout(t *testing.T) {
	failures := map[string]error{
		"quota":   &QuotaError{Until: time.Now().Add(time.Hour)},
		"auth":    ai.ErrProviderAuth,
		"timeout": ai.ErrProviderTimeout,
	}
	for name, failure := range failures {
		t.Run(name, func(t *testing.T) {
			executor := &scriptedExecutor{failures: []error{failure}}
			provider := newAssistantProvider(executor, nil)

			_, err := provider.Complete(context.Background(), assistantRequest("s-1"))

			if !errors.Is(err, failure) || len(executor.inputs) != 1 {
				t.Fatalf("err=%v runs=%d", err, len(executor.inputs))
			}
		})
	}
}

func TestAssistantStreamForwardsDeltasAndSession(t *testing.T) {
	executor := &scriptedExecutor{output: RunOutput{FinalText: "parte", SessionID: "s-1"}}
	provider := newAssistantProvider(executor, &fakeTaskRunStarter{})
	var deltas []string

	response, err := provider.CompleteStream(context.Background(), assistantRequest(""), func(delta string) error {
		deltas = append(deltas, delta)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(deltas) != 1 || deltas[0] != "parte" || response.SessionID != "s-1" {
		t.Errorf("deltas=%v response=%+v", deltas, response)
	}
}

func TestAssistantAgentFunctionUsesItsOwnMCPContext(t *testing.T) {
	starter := &fakeTaskRunStarter{}
	provider := newAssistantProvider(&scriptedExecutor{}, starter)
	request := assistantRequest("")
	request.Function = ai.FunctionAssistantAgent

	if _, err := provider.Complete(context.Background(), request); err != nil {
		t.Fatal(err)
	}

	if starter.functions[0] != ai.FunctionAssistantAgent {
		t.Errorf("functions = %v", starter.functions)
	}
}

func TestNonAssistantFunctionKeepsPlainRunWithoutSession(t *testing.T) {
	starter := &fakeTaskRunStarter{}
	executor := &scriptedExecutor{output: RunOutput{FinalText: "ok", SessionID: "ignored"}}
	provider := New(Config{AllowedFunctions: []string{ai.FunctionSearchExpansion}}, WithExecutor(executor), WithTaskRunStarter(starter))

	response, err := provider.Complete(context.Background(), ai.Request{Function: ai.FunctionSearchExpansion, Prompt: "p", SessionID: "s-1"})
	if err != nil {
		t.Fatal(err)
	}

	input := executor.inputs[0]
	if input.PersistSession || input.ResumeSessionID != "" || input.MCPConfigJSON != "" || input.Prompt != "p" {
		t.Errorf("input = %+v", input)
	}
	if len(starter.runs) != 0 || response.SessionID != "" {
		t.Errorf("runs=%d response=%+v", len(starter.runs), response)
	}
}
