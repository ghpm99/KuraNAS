package analytics

import "testing"

func TestPostgres_StorageTiersSplitLiveFilesAndMatchUsedBytes(t *testing.T) {
	repo := newDuplicateGroupsRepository(t)
	insertDuplicateFixtures(t, repo, []duplicateFileFixture{
		{name: "hot-a.jpg", size: 100},
		{name: "hot-b.jpg", size: 200},
		{name: "cold-a.jpg", size: 1000, physicalPath: "/cold/cold-a.jpg"},
		{name: "cold-b.jpg", size: 2000, physicalPath: "/cold/cold-b.jpg"},
		{name: "trashed-hot.jpg", size: 10000, isDeleted: true},
		{name: "trashed-cold.jpg", size: 20000, isDeleted: true, physicalPath: "/cold/trashed-cold.jpg"},
		{name: "folder", size: 40000, fileType: 1},
	})

	tiers, err := repo.GetStorageTiers()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tiers.HotBytes != 300 || tiers.ColdBytes != 3000 {
		t.Fatalf("expected hot 300 and cold 3000, got %+v", tiers)
	}

	kpis, err := repo.GetStorageKpis(PeriodConfig{Label: "30d", Interval: "30 days"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tiers.HotBytes+tiers.ColdBytes != kpis.UsedBytes {
		t.Fatalf("tiers sum %d differs from used_bytes %d", tiers.HotBytes+tiers.ColdBytes, kpis.UsedBytes)
	}
}

func TestPostgres_StorageTiersEmptyLibraryIsZero(t *testing.T) {
	repo := newDuplicateGroupsRepository(t)

	tiers, err := repo.GetStorageTiers()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tiers.HotBytes != 0 || tiers.ColdBytes != 0 {
		t.Fatalf("expected zero tiers, got %+v", tiers)
	}
}
