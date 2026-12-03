package aiusage

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
	"nas-go/api/pkg/ai"
)

type storedUsageCall struct {
	provider     string
	function     string
	succeeded    bool
	inputTokens  sql.NullInt64
	outputTokens sql.NullInt64
	latencyMs    int
}

func TestPostgres_RecordUsagePersistsSuccessAndFailure(t *testing.T) {
	repo := NewRepository(testutil.NewPostgresDB(t, "kuranas_aiusage_it"))
	truncateUsageCalls(t, repo)

	inputTokens, outputTokens := 12, 7
	err := repo.RecordUsage(context.Background(), ai.UsageRecord{
		Provider: "ollama", Function: ai.FunctionImageClassification, Succeeded: true,
		InputTokens: &inputTokens, OutputTokens: &outputTokens, Latency: 250 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("record success: %v", err)
	}
	err = repo.RecordUsage(context.Background(), ai.UsageRecord{
		Provider: "openai", Function: ai.FunctionAssistantChat, Succeeded: false, Latency: 90 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("record failure: %v", err)
	}

	calls := readUsageCalls(t, repo)
	if len(calls) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(calls))
	}
	first, second := calls[0], calls[1]
	if first.provider != "ollama" || first.function != ai.FunctionImageClassification || !first.succeeded ||
		first.inputTokens.Int64 != 12 || first.outputTokens.Int64 != 7 || first.latencyMs != 250 {
		t.Fatalf("unexpected first row %+v", first)
	}
	if second.provider != "openai" || second.succeeded || second.inputTokens.Valid || second.outputTokens.Valid || second.latencyMs != 90 {
		t.Fatalf("unexpected second row %+v", second)
	}
}

func truncateUsageCalls(t *testing.T, repo *Repository) {
	t.Helper()
	err := repo.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec("TRUNCATE ai_usage_call RESTART IDENTITY")
		return execErr
	})
	if err != nil {
		t.Fatalf("truncate ai_usage_call: %v", err)
	}
}

func readUsageCalls(t *testing.T, repo *Repository) []storedUsageCall {
	t.Helper()
	var calls []storedUsageCall
	err := repo.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, queryErr := tx.Query("SELECT provider, function, succeeded, input_tokens, output_tokens, latency_ms FROM ai_usage_call ORDER BY id")
		if queryErr != nil {
			return queryErr
		}
		defer rows.Close()
		for rows.Next() {
			var call storedUsageCall
			if scanErr := rows.Scan(&call.provider, &call.function, &call.succeeded, &call.inputTokens, &call.outputTokens, &call.latencyMs); scanErr != nil {
				return scanErr
			}
			calls = append(calls, call)
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatalf("read ai_usage_call: %v", err)
	}
	return calls
}
