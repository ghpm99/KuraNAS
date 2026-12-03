package aiusage

import (
	"context"
	"database/sql"
	"fmt"

	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/aiusage"
)

type Repository struct {
	DbContext *database.DbContext
}

func NewRepository(dbContext *database.DbContext) *Repository {
	return &Repository{DbContext: dbContext}
}

// RecordUsage inserts one AI provider call into ai_usage_call.
func (r *Repository) RecordUsage(_ context.Context, record ai.UsageRecord) error {
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(
			queries.InsertAIUsageCallQuery,
			record.Provider,
			record.Function,
			record.Succeeded,
			nullableTokens(record.InputTokens),
			nullableTokens(record.OutputTokens),
			record.Latency.Milliseconds(),
		)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("insert ai usage call failed: %w", err)
	}
	return nil
}

func nullableTokens(tokens *int) sql.NullInt64 {
	if tokens == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*tokens), Valid: true}
}
