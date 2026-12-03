package analytics

import (
	"database/sql"
	"testing"
)

func TestPostgres_AIUsageSummaryAggregatesPersistedCalls(t *testing.T) {
	repo := newDuplicateGroupsRepository(t)
	err := repo.DbContext.ExecTx(func(tx *sql.Tx) error {
		statements := []string{
			"TRUNCATE ai_usage_call RESTART IDENTITY",
			"INSERT INTO ai_usage_call (provider, function, succeeded, input_tokens, output_tokens, latency_ms) VALUES ('ollama', 'email_summary', TRUE, 10, 5, 100)",
			"INSERT INTO ai_usage_call (provider, function, succeeded, input_tokens, output_tokens, latency_ms) VALUES ('ollama', 'assistant_chat', TRUE, NULL, NULL, 300)",
			"INSERT INTO ai_usage_call (provider, function, succeeded, latency_ms) VALUES ('openai', 'assistant_chat', FALSE, 200)",
		}
		for _, statement := range statements {
			if _, execErr := tx.Exec(statement); execErr != nil {
				return execErr
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed ai_usage_call: %v", err)
	}

	usage, err := repo.GetAIUsageSummary()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := AIUsageModel{Total: 3, Success: 2, Failure: 1, TotalTokens: 15, AvgLatencyMs: 200}
	if usage != expected {
		t.Fatalf("expected %+v, got %+v", expected, usage)
	}
}

func TestPostgres_AIUsageSummaryEmptyIsZero(t *testing.T) {
	repo := newDuplicateGroupsRepository(t)
	err := repo.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec("TRUNCATE ai_usage_call RESTART IDENTITY")
		return execErr
	})
	if err != nil {
		t.Fatalf("truncate: %v", err)
	}

	usage, err := repo.GetAIUsageSummary()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if usage != (AIUsageModel{}) {
		t.Fatalf("expected zero usage, got %+v", usage)
	}
}
