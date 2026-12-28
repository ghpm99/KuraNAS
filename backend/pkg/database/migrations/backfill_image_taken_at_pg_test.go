package migrations_test

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
	"nas-go/api/pkg/database/migrations"
)

func TestBackfillImageTakenAtFromFileName_Postgres(t *testing.T) {
	dbContext := testutil.NewPostgresDB(t, "kuranas_migrations_it")
	storedDate := time.Date(2026, 11, 30, 4, 5, 6, 0, time.UTC)

	seeds := []struct {
		name             string
		dateTimeOriginal any
		expected         time.Time
	}{
		{"IMG-20221126-WA0001.jpg", nil, time.Date(2022, 11, 26, 12, 0, 0, 0, time.UTC)},
		{"Screenshot_20221126_211627.jpg", "0000:00:00 00:00:00", time.Date(2022, 11, 26, 21, 16, 27, 0, time.UTC)},
		{"IMG-20221126-WA0002.jpg", "2026:11:30 04:05:06", storedDate},
		{"photo.jpg", nil, storedDate},
	}

	runErr := dbContext.ExecTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`TRUNCATE image_metadata, home_file RESTART IDENTITY CASCADE`); err != nil {
			return err
		}
		for _, seed := range seeds {
			var fileID int
			if err := tx.QueryRow(`INSERT INTO home_file (name, path, parent_path, format, size, updated_at, created_at, type, checksum)
				VALUES ($1, $2, '/lib', '.jpg', 1, $3, now(), 2, '') RETURNING id`,
				seed.name, "/lib/"+seed.name, storedDate).Scan(&fileID); err != nil {
				return err
			}
			if _, err := tx.Exec(`INSERT INTO image_metadata (file_id, path, datetime_original, taken_at, created_at)
				VALUES ($1, $2, $3, $4, now())`, fileID, "/lib/"+seed.name, seed.dateTimeOriginal, storedDate); err != nil {
				return err
			}
		}
		return migrations.BackfillImageTakenAtFromFileName(tx)
	})
	if runErr != nil {
		t.Fatalf("seed and run migration: %v", runErr)
	}

	for _, seed := range seeds {
		var takenAt time.Time
		queryErr := dbContext.QueryTx(func(tx *sql.Tx) error {
			return tx.QueryRow(`SELECT im.taken_at FROM image_metadata im JOIN home_file hf ON hf.id = im.file_id WHERE hf.name = $1`, seed.name).Scan(&takenAt)
		})
		if queryErr != nil {
			t.Fatalf("read taken_at of %s: %v", seed.name, queryErr)
		}
		if !takenAt.Equal(seed.expected) {
			t.Fatalf("taken_at of %s = %v, want %v", seed.name, takenAt, seed.expected)
		}
	}
}
