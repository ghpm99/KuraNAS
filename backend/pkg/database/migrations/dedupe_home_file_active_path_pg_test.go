package migrations_test

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
	"nas-go/api/pkg/database/migrations"
	filequeries "nas-go/api/pkg/database/queries/files"
)

const truncateDedupeFixtureQuery = `TRUNCATE recent_file, playlist_track, playlist, audio_metadata, home_file RESTART IDENTITY CASCADE`

func insertDuplicateHomeFile(t *testing.T, tx *sql.Tx, path string, isStarred bool, checksum string) int {
	t.Helper()
	var fileID int
	err := tx.QueryRow(`INSERT INTO home_file (name, path, parent_path, format, size, updated_at, created_at, type, checksum, starred)
		VALUES ('dup.mp3', $1, '/m', '.mp3', 1, now(), now(), 2, $2, $3) RETURNING id`, path, checksum, isStarred).Scan(&fileID)
	if err != nil {
		t.Fatalf("insert home_file %s: %v", path, err)
	}
	return fileID
}

func countRows(t *testing.T, tx *sql.Tx, query string, args ...any) int {
	t.Helper()
	var total int
	if err := tx.QueryRow(query, args...).Scan(&total); err != nil {
		t.Fatalf("count %q: %v", query, err)
	}
	return total
}

func TestDedupeHomeFileActivePathMigration_Postgres(t *testing.T) {
	dbContext := testutil.NewPostgresDB(t, "kuranas_migrations_it")

	var plainFirstID, checksumSecondID, starredThirdID, soloID, checksumWinnerFirstID, checksumWinnerSecondID int
	var playlistID int

	seedErr := dbContext.ExecTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(truncateDedupeFixtureQuery); err != nil {
			return err
		}
		if _, err := tx.Exec(`DROP INDEX IF EXISTS home_file_active_path_unique`); err != nil {
			return err
		}
		plainFirstID = insertDuplicateHomeFile(t, tx, "/m/starred.mp3", false, "")
		checksumSecondID = insertDuplicateHomeFile(t, tx, "/m/starred.mp3", false, "abc")
		starredThirdID = insertDuplicateHomeFile(t, tx, "/m/starred.mp3", true, "")
		soloID = insertDuplicateHomeFile(t, tx, "/m/solo.mp3", false, "")
		checksumWinnerFirstID = insertDuplicateHomeFile(t, tx, "/m/checksum.mp3", false, "")
		checksumWinnerSecondID = insertDuplicateHomeFile(t, tx, "/m/checksum.mp3", false, "def")

		for _, fileID := range []int{plainFirstID, checksumSecondID, starredThirdID} {
			if _, err := tx.Exec(`INSERT INTO audio_metadata (file_id, path) VALUES ($1, '/m/starred.mp3')`, fileID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`INSERT INTO audio_metadata (file_id, path) VALUES ($1, '/m/other.mp3')`, plainFirstID); err != nil {
			return err
		}
		if err := tx.QueryRow(`INSERT INTO playlist (name) VALUES ('p') RETURNING id`).Scan(&playlistID); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO playlist_track (playlist_id, file_id, position) VALUES ($1, $2, 1)`, playlistID, checksumSecondID); err != nil {
			return err
		}
		for _, fileID := range []int{plainFirstID, starredThirdID} {
			if _, err := tx.Exec(`INSERT INTO recent_file (ip_address, file_id) VALUES ('10.0.0.1', $1)`, fileID); err != nil {
				return err
			}
		}
		return nil
	})
	if seedErr != nil {
		t.Fatalf("seed: %v", seedErr)
	}

	for attempt := 0; attempt < 2; attempt++ {
		runErr := dbContext.ExecTx(func(tx *sql.Tx) error {
			_, err := tx.Exec(migrations.DedupeHomeFileActivePathAndCreateUniqueIndexQuery)
			return err
		})
		if runErr != nil {
			t.Fatalf("run migration attempt %d: %v", attempt, runErr)
		}
	}

	checkErr := dbContext.QueryTx(func(tx *sql.Tx) error {
		if duplicated := countRows(t, tx, `SELECT count(*) FROM (SELECT path FROM home_file WHERE deleted_at IS NULL GROUP BY path HAVING count(*) > 1) d`); duplicated != 0 {
			t.Errorf("active duplicated paths = %d, want 0", duplicated)
		}
		activeIDs := map[string]int{}
		rows, err := tx.Query(`SELECT path, id FROM home_file WHERE deleted_at IS NULL`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var path string
			var fileID int
			if err := rows.Scan(&path, &fileID); err != nil {
				return err
			}
			activeIDs[path] = fileID
		}
		if activeIDs["/m/starred.mp3"] != starredThirdID {
			t.Errorf("kept starred.mp3 = %d, want starred %d", activeIDs["/m/starred.mp3"], starredThirdID)
		}
		if activeIDs["/m/checksum.mp3"] != checksumWinnerSecondID {
			t.Errorf("kept checksum.mp3 = %d, want checksummed %d (not %d)", activeIDs["/m/checksum.mp3"], checksumWinnerSecondID, checksumWinnerFirstID)
		}
		if activeIDs["/m/solo.mp3"] != soloID {
			t.Errorf("solo row changed: %d, want %d", activeIDs["/m/solo.mp3"], soloID)
		}
		if discarded := countRows(t, tx, `SELECT count(*) FROM home_file WHERE deleted_at IS NOT NULL AND id IN ($1, $2, $3)`, plainFirstID, checksumSecondID, checksumWinnerFirstID); discarded != 3 {
			t.Errorf("soft-deleted discarded rows = %d, want 3", discarded)
		}
		if metadata := countRows(t, tx, `SELECT count(*) FROM audio_metadata WHERE file_id = $1`, starredThirdID); metadata != 2 {
			t.Errorf("audio_metadata on kept row = %d, want 2 (starred.mp3 and other.mp3)", metadata)
		}
		if tracks := countRows(t, tx, `SELECT count(*) FROM playlist_track WHERE file_id = $1`, starredThirdID); tracks != 1 {
			t.Errorf("playlist_track relinked to kept row = %d, want 1", tracks)
		}
		if recents := countRows(t, tx, `SELECT count(*) FROM recent_file WHERE file_id = $1`, starredThirdID); recents != 1 {
			t.Errorf("recent_file on kept row = %d, want 1", recents)
		}
		if recents := countRows(t, tx, `SELECT count(*) FROM recent_file WHERE file_id = $1`, plainFirstID); recents != 1 {
			t.Errorf("colliding recent_file left on discarded row = %d, want 1", recents)
		}
		if indexes := countRows(t, tx, `SELECT count(*) FROM pg_indexes WHERE indexname = 'home_file_active_path_unique'`); indexes != 1 {
			t.Errorf("unique index count = %d, want 1", indexes)
		}
		return nil
	})
	if checkErr != nil {
		t.Fatalf("check: %v", checkErr)
	}

	insertTwiceErr := dbContext.ExecTx(func(tx *sql.Tx) error {
		insertSameActivePath := func() (int, error) {
			var fileID int
			err := tx.QueryRow(filequeries.InsertFileQuery,
				"solo.mp3", "/m/solo.mp3", "/m", ".mp3", 9, time.Now(), time.Now(), nil, nil, nil, 2, "zzz").Scan(&fileID)
			return fileID, err
		}
		firstID, err := insertSameActivePath()
		if err != nil {
			return err
		}
		if firstID != soloID {
			t.Errorf("conflicting insert returned %d, want existing %d", firstID, soloID)
		}
		var size int
		if err := tx.QueryRow(`SELECT size FROM home_file WHERE id = $1`, soloID).Scan(&size); err != nil {
			return err
		}
		if size != 1 {
			t.Errorf("existing row overwritten: size = %d, want 1", size)
		}
		return nil
	})
	if insertTwiceErr != nil {
		t.Fatalf("conflicting insert: %v", insertTwiceErr)
	}
}
