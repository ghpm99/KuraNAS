package analytics

import (
	"database/sql"
	"reflect"
	"testing"
)

func seedAIUsageCalls(t *testing.T, repo *Repository, statements ...string) {
	t.Helper()
	err := repo.DbContext.ExecTx(func(tx *sql.Tx) error {
		allStatements := append([]string{"TRUNCATE ai_usage_call RESTART IDENTITY"}, statements...)
		for _, statement := range allStatements {
			if _, execErr := tx.Exec(statement); execErr != nil {
				return execErr
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed ai_usage_call: %v", err)
	}
}

func TestPostgres_AIUsageRestrictedToPeriodAndGrouped(t *testing.T) {
	repo := newDuplicateGroupsRepository(t)
	seedAIUsageCalls(t, repo,
		"INSERT INTO ai_usage_call (provider, function, succeeded, input_tokens, output_tokens, latency_ms) VALUES ('ollama', 'email_summary', TRUE, 10, 5, 100)",
		"INSERT INTO ai_usage_call (provider, function, succeeded, input_tokens, output_tokens, latency_ms) VALUES ('ollama', 'assistant_chat', TRUE, NULL, NULL, 300)",
		"INSERT INTO ai_usage_call (provider, function, succeeded, latency_ms) VALUES ('openai', 'assistant_chat', FALSE, 200)",
		"INSERT INTO ai_usage_call (provider, function, succeeded, input_tokens, output_tokens, latency_ms, called_at) VALUES ('openai', 'email_summary', TRUE, 1000, 1000, 900, NOW() - INTERVAL '10 days')",
		"INSERT INTO ai_usage_call (provider, function, succeeded, input_tokens, output_tokens, latency_ms, called_at) VALUES ('anthropic', 'insights', TRUE, 50, 50, 900, NOW() - INTERVAL '40 days')",
	)
	sevenDays := PeriodConfig{Label: "7d", Interval: "7 days"}

	usage, err := repo.GetAIUsageSummary(sevenDays)
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	expectedUsage := AIUsageModel{Total: 3, Success: 2, Failure: 1, TotalTokens: 15, AvgLatencyMs: 200}
	if usage != expectedUsage {
		t.Fatalf("expected %+v, got %+v", expectedUsage, usage)
	}

	byProvider, err := repo.GetAIUsageByProvider(sevenDays)
	if err != nil {
		t.Fatalf("by provider: %v", err)
	}
	expectedProviders := []AIUsageGroupModel{
		{Name: "ollama", AIUsageModel: AIUsageModel{Total: 2, Success: 2, TotalTokens: 15, AvgLatencyMs: 200}},
		{Name: "openai", AIUsageModel: AIUsageModel{Total: 1, Failure: 1, AvgLatencyMs: 200}},
	}
	if !reflect.DeepEqual(byProvider, expectedProviders) {
		t.Fatalf("expected %+v, got %+v", expectedProviders, byProvider)
	}

	byFunction, err := repo.GetAIUsageByFunction(sevenDays)
	if err != nil {
		t.Fatalf("by function: %v", err)
	}
	expectedFunctions := []AIUsageGroupModel{
		{Name: "assistant_chat", AIUsageModel: AIUsageModel{Total: 2, Success: 1, Failure: 1, AvgLatencyMs: 250}},
		{Name: "email_summary", AIUsageModel: AIUsageModel{Total: 1, Success: 1, TotalTokens: 15, AvgLatencyMs: 100}},
	}
	if !reflect.DeepEqual(byFunction, expectedFunctions) {
		t.Fatalf("expected %+v, got %+v", expectedFunctions, byFunction)
	}

	ninetyDays, err := repo.GetAIUsageSummary(PeriodConfig{Label: "90d", Interval: "90 days"})
	if err != nil {
		t.Fatalf("summary 90d: %v", err)
	}
	if ninetyDays.Total != 5 || ninetyDays.TotalTokens != 2115 {
		t.Fatalf("expected 5 calls and 2115 tokens in 90d, got %+v", ninetyDays)
	}
}

func TestPostgres_AIUsageTieBreaksGroupsByNameAscending(t *testing.T) {
	repo := newDuplicateGroupsRepository(t)
	seedAIUsageCalls(t, repo,
		"INSERT INTO ai_usage_call (provider, function, succeeded, latency_ms) VALUES ('zeta', 'f', TRUE, 10)",
		"INSERT INTO ai_usage_call (provider, function, succeeded, latency_ms) VALUES ('alpha', 'f', TRUE, 10)",
	)
	byProvider, err := repo.GetAIUsageByProvider(PeriodConfig{Label: "7d", Interval: "7 days"})
	if err != nil {
		t.Fatalf("by provider: %v", err)
	}
	if len(byProvider) != 2 || byProvider[0].Name != "alpha" || byProvider[1].Name != "zeta" {
		t.Fatalf("expected alpha before zeta, got %+v", byProvider)
	}
}

func TestPostgres_AIUsageEmptyIsZeroWithEmptyGroups(t *testing.T) {
	repo := newDuplicateGroupsRepository(t)
	seedAIUsageCalls(t, repo)
	sevenDays := PeriodConfig{Label: "7d", Interval: "7 days"}

	usage, err := repo.GetAIUsageSummary(sevenDays)
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if usage != (AIUsageModel{}) {
		t.Fatalf("expected zero usage, got %+v", usage)
	}
	byProvider, err := repo.GetAIUsageByProvider(sevenDays)
	if err != nil || byProvider == nil || len(byProvider) != 0 {
		t.Fatalf("expected empty non-nil provider list, got %+v / %v", byProvider, err)
	}
}
