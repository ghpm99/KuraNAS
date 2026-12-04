package migrations_test

import (
	"database/sql"
	"testing"

	"nas-go/api/internal/testutil"
)

func TestAssistantMessageStatusColumnDefaultsToOK_Postgres(t *testing.T) {
	dbContext := testutil.NewPostgresDB(t, "kuranas_migrations_it")

	err := dbContext.ExecTx(func(tx *sql.Tx) error {
		var conversationID int
		if err := tx.QueryRow(`INSERT INTO assistant_conversations (title) VALUES ('t') RETURNING id`).Scan(&conversationID); err != nil {
			return err
		}
		var status string
		if err := tx.QueryRow(
			`INSERT INTO assistant_messages (conversation_id, role, content) VALUES ($1, 'user', 'x') RETURNING status`,
			conversationID,
		).Scan(&status); err != nil {
			return err
		}
		if status != "ok" {
			t.Fatalf("expected default ok, got %q", status)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("status column: %v", err)
	}
}
