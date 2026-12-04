package documenttext

import (
	"database/sql"
	"testing"
	"time"
)

func TestListDocumentsSkipsDisabledRootsUntilReenabled_Postgres(t *testing.T) {
	repository, _, dbContext := newDocumentTextPostgres(t)
	useTwoRoots(t)
	now := time.Now().UTC().Truncate(time.Second)
	seedLibraryEntry(t, dbContext, libraryEntry{name: "kept.pdf", directory: "/data/main/Casa", size: 10, updatedAt: now})
	seedLibraryEntry(t, dbContext, libraryEntry{name: "hidden.pdf", directory: "/data/media/docs", size: 20, updatedAt: now})
	setMediaRootEnabled := func(isEnabled bool) {
		err := dbContext.ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(`INSERT INTO storage_root (path, label, enabled) VALUES ('/data/media', 'Midia', $1)
				ON CONFLICT (path) DO UPDATE SET enabled = EXCLUDED.enabled`, isEnabled)
			return execErr
		})
		if err != nil {
			t.Fatalf("toggle media root: %v", err)
		}
	}

	setMediaRootEnabled(false)
	assertNames(t, listAll(t, repository, DocumentFilter{}, ""), "kept.pdf")
	total, err := repository.CountDocuments(DocumentFilter{}, "")
	if err != nil || total != 1 {
		t.Fatalf("count %d err %v", total, err)
	}

	setMediaRootEnabled(true)
	assertNames(t, listAll(t, repository, DocumentFilter{}, ""), "hidden.pdf", "kept.pdf")
}
