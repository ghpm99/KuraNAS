package email

import (
	"context"
	"testing"

	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/ai/providers/claudecli"
)

type countingClaudeExecutor struct{ runs int }

func (executor *countingClaudeExecutor) Run(context.Context, claudecli.RunInput) (claudecli.RunOutput, error) {
	executor.runs++
	return claudecli.RunOutput{FinalText: `{"verdict":"legitimate","risk_score":1,"evidence":[],"importance":"low"}`}, nil
}

func claudeCLIOnlyManager(executor *countingClaudeExecutor) *ai.Manager {
	claudeProvider := claudecli.New(
		claudecli.Config{AllowedFunctions: []string{ai.FunctionEmailClassification, ai.FunctionEmailSummary, ai.FunctionAssistantChat}},
		claudecli.WithExecutor(executor),
	)
	router := ai.NewRouter()
	router.RegisterChain(ai.TaskClassification, claudeProvider)
	router.RegisterChain(ai.TaskSummarization, claudeProvider)
	manager := ai.NewManager(ai.NewService(router))
	manager.SwapNamed(map[string]ai.Provider{"claude_cli": claudeProvider})
	return manager
}

func TestAnalyzePendingNeverRunsTheClaudeCLIEvenAsTheOnlyProvider(t *testing.T) {
	repo := newFakeRepo()
	repo.providerKey = ProviderPrefAuto
	seedPendingMessage(t, repo, 5, "Invoice", "Please pay the attached invoice.")
	executor := &countingClaudeExecutor{}
	service := newAnalysisService(t, repo, claudeCLIOnlyManager(executor))

	stats, err := service.AnalyzePending()

	if err != nil {
		t.Fatalf("AnalyzePending: %v", err)
	}
	if !stats.AIUnavailable || stats.Analyzed != 0 {
		t.Fatalf("e-mail must stay pending as AI unavailable, got %+v", stats)
	}
	if executor.runs != 0 {
		t.Fatalf("the Claude CLI must never run for e-mail, ran %d times", executor.runs)
	}
	if status := repo.messages[len(repo.messages)-1].Status; status != MsgStatusPending {
		t.Fatalf("message status = %q, want pending", status)
	}
}
