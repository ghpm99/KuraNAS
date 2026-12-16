package migrations_test

import (
	"database/sql"
	"testing"

	"nas-go/api/internal/testutil"
	"nas-go/api/pkg/database/migrations"
)

func TestAddClaudeCLIAIProviderAcceptsNameAndKeepsCheck_Postgres(t *testing.T) {
	dbContext := testutil.NewPostgresDB(t, "kuranas_migrations_it")

	err := dbContext.ExecTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`DELETE FROM ai_providers WHERE name IN ('claude_cli', 'bogus')`); err != nil {
			return err
		}
		if _, err := tx.Exec(migrations.AddClaudeCLIAIProviderQuery); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO ai_providers (name) VALUES ('claude_cli')`); err != nil {
			t.Fatalf("claude_cli must be accepted: %v", err)
		}
		if _, err := tx.Exec(`SAVEPOINT before_bogus`); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO ai_providers (name) VALUES ('bogus')`); err == nil {
			t.Fatal("unknown provider name must still be refused")
		}
		if _, err := tx.Exec(`ROLLBACK TO SAVEPOINT before_bogus`); err != nil {
			return err
		}
		_, err := tx.Exec(`DELETE FROM ai_providers WHERE name = 'claude_cli'`)
		return err
	})
	if err != nil {
		t.Fatalf("migration: %v", err)
	}
}
