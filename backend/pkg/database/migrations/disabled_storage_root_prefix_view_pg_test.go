package migrations_test

import (
	"database/sql"
	"slices"
	"testing"

	"nas-go/api/internal/testutil"
)

func TestDisabledStorageRootPrefixViewListsOnlyDisabledRootsWithBothSeparators_Postgres(t *testing.T) {
	dbContext := testutil.NewPostgresDB(t, "kuranas_migrations_it")
	seedErr := dbContext.ExecTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`TRUNCATE storage_root RESTART IDENTITY`); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO storage_root (path, label, enabled) VALUES ('/active', 'active', true), ('/paused', 'paused', false)`)
		return err
	})
	if seedErr != nil {
		t.Fatalf("seed: %v", seedErr)
	}

	rows, err := dbContext.GetDatabase().Query(`SELECT root_path, descendant_prefix FROM disabled_storage_root_prefix ORDER BY descendant_prefix`)
	if err != nil {
		t.Fatalf("query view: %v", err)
	}
	defer rows.Close()
	prefixes := []string{}
	for rows.Next() {
		var rootPath, descendantPrefix string
		if err := rows.Scan(&rootPath, &descendantPrefix); err != nil {
			t.Fatalf("scan: %v", err)
		}
		if rootPath != "/paused" {
			t.Fatalf("enabled root leaked into the view: %q", rootPath)
		}
		prefixes = append(prefixes, descendantPrefix)
	}
	if !slices.Equal(prefixes, []string{"/paused/", `/paused\`}) {
		t.Fatalf("prefixes = %v", prefixes)
	}
}
