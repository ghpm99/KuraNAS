package analytics

import (
	"database/sql"
	"testing"
)

type storageExclusionFixture struct {
	path         string
	size         int64
	physicalPath string
}

func TestPostgres_StorageQueriesExcludeTemporariesAndDisabledRoots(t *testing.T) {
	repo := newDuplicateGroupsRepository(t)
	fixtures := []storageExclusionFixture{
		{path: "/data/photos/hot.jpg", size: 100},
		{path: "/data/photos/cold.jpg", size: 1000, physicalPath: "/cold/cold.jpg"},
		{path: "/off/disabled.jpg", size: 10000},
		{path: "/off/sub/disabled-cold.jpg", size: 20000, physicalPath: "/cold/disabled-cold.jpg"},
		{path: "/offline/other-root.jpg", size: 300},
		{path: "/data/.takeout_uploads/abc/takeout.zip", size: 40000},
		{path: "/data/capturas/.files-uploads/abc/payload.part", size: 80000},
		{path: "/data/capturas/.uploads/abc/chunk", size: 160000},
		{path: "/data/photos/.takeout-123.part", size: 320000},
		{path: "/data/photos/.video.mp4.kuranas-part", size: 640000},
		{path: `C:\off\windows.jpg`, size: 1280000},
		{path: `C:\data\.takeout_uploads\abc\takeout.zip`, size: 2560000},
	}
	err := repo.DbContext.ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec("TRUNCATE storage_root RESTART IDENTITY"); execErr != nil {
			return execErr
		}
		if _, execErr := tx.Exec(`INSERT INTO storage_root (path, label, enabled) VALUES
			('/data', 'data', TRUE), ('/off', 'off', FALSE), ('/offline', 'offline', TRUE), ('C:\off', 'windows-off', FALSE)`); execErr != nil {
			return execErr
		}
		for _, fixture := range fixtures {
			var physicalPath any
			if fixture.physicalPath != "" {
				physicalPath = fixture.physicalPath
			}
			if _, execErr := tx.Exec(
				`INSERT INTO home_file (name, path, parent_path, format, size, updated_at, created_at, type, physical_path)
				 VALUES ('f', $1, '/p', '.x', $2, NOW(), NOW(), 2, $3)`,
				fixture.path, fixture.size, physicalPath,
			); execErr != nil {
				return execErr
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed fixtures: %v", err)
	}

	tiers, err := repo.GetStorageTiers()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tiers.HotBytes != 400 || tiers.ColdBytes != 1000 {
		t.Fatalf("expected hot 400 and cold 1000, got %+v", tiers)
	}

	kpis, err := repo.GetStorageKpis(PeriodConfig{Label: "30d", Interval: "30 days"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if kpis.UsedBytes != 1400 || kpis.FilesTotal != 3 {
		t.Fatalf("expected used 1400 over 3 files, got %+v", kpis)
	}
	if tiers.HotBytes+tiers.ColdBytes != kpis.UsedBytes {
		t.Fatalf("tiers sum %d differs from used_bytes %d", tiers.HotBytes+tiers.ColdBytes, kpis.UsedBytes)
	}
}
