package jobs

import (
	"errors"
	"testing"

	"nas-go/api/internal/roots"
	"nas-go/api/pkg/i18n"
)

type folderPathResolverSpy struct {
	pathsByFolderID map[int]string
	receivedBatches [][]int
}

func (spy *folderPathResolverSpy) GetPathsByFileIDs(fileIDs []int) (map[int]string, error) {
	spy.receivedBatches = append(spy.receivedBatches, fileIDs)
	return spy.pathsByFolderID, nil
}

func registerTargetLabelRoots(t *testing.T) {
	t.Helper()
	roots.Set([]roots.Root{
		{ID: 1, Path: "/data", Label: "nas-data", Enabled: true},
		{ID: 2, Path: "/media", Label: "midia", Enabled: true},
	})
	t.Cleanup(roots.Reset)
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("load translations: %v", err)
	}
}

func TestJobTargetLabelStartupScanUsesRootLabel(t *testing.T) {
	registerTargetLabelRoots(t)

	if got := jobTargetLabel(JobScopeDto{"root": "/data"}, nil); got != "nas-data" {
		t.Fatalf("expected root label, got %q", got)
	}
}

func TestJobTargetLabelStartupScanUnknownRootUsesLastSegment(t *testing.T) {
	registerTargetLabelRoots(t)

	if got := jobTargetLabel(JobScopeDto{"root": "/old/archive"}, nil); got != "archive" {
		t.Fatalf("expected last segment, got %q", got)
	}
}

func TestJobTargetLabelReindexKeys(t *testing.T) {
	registerTargetLabelRoots(t)
	folderPaths := map[int]string{7: "/data/fotos/2024"}
	allRootsLabel := i18n.GetMessage(allRootsTargetLabelKey)
	if allRootsLabel == "" || allRootsLabel == allRootsTargetLabelKey {
		t.Fatalf("missing translation for %s", allRootsTargetLabelKey)
	}

	cases := []struct {
		name     string
		key      string
		expected string
	}{
		{"all roots", "all", allRootsLabel},
		{"root label", "root:2", "midia"},
		{"deleted root", "root:99", ""},
		{"folder relative path", "folder:7", "/fotos/2024"},
		{"deleted folder", "folder:8", ""},
		{"malformed id", "folder:abc", ""},
		{"unknown key", "other", ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := jobTargetLabel(JobScopeDto{"reindex_key": testCase.key}, folderPaths); got != testCase.expected {
				t.Fatalf("expected %q, got %q", testCase.expected, got)
			}
		})
	}
}

func TestResolveReindexFolderPathsQueriesOncePerPage(t *testing.T) {
	spy := &folderPathResolverSpy{pathsByFolderID: map[int]string{3: "/data/a", 4: "/data/b"}}
	service := &Service{FolderPaths: spy}

	pageJobs := []JobModel{
		{Scope: []byte(`{"reindex_key":"folder:3"}`)},
		{Scope: []byte(`{"reindex_key":"folder:4"}`)},
		{Scope: []byte(`{"reindex_key":"folder:3"}`)},
		{Scope: []byte(`{"reindex_key":"root:1"}`)},
		{Scope: []byte(`{"path":"/data/x"}`)},
	}
	folderPaths := service.resolveReindexFolderPaths(pageJobs)
	if len(spy.receivedBatches) != 1 || len(spy.receivedBatches[0]) != 2 {
		t.Fatalf("expected one batch of 2 distinct ids, got %v", spy.receivedBatches)
	}
	if folderPaths[3] != "/data/a" || folderPaths[4] != "/data/b" {
		t.Fatalf("unexpected paths: %v", folderPaths)
	}
}

func TestResolveReindexFolderPathsSkipsLookupWithoutFolderKeys(t *testing.T) {
	spy := &folderPathResolverSpy{}
	service := &Service{FolderPaths: spy}

	service.resolveReindexFolderPaths([]JobModel{{Scope: []byte(`{"reindex_key":"all"}`)}})
	if len(spy.receivedBatches) != 0 {
		t.Fatalf("expected no lookup, got %v", spy.receivedBatches)
	}
}

type failingFolderPathResolver struct{}

func (failingFolderPathResolver) GetPathsByFileIDs([]int) (map[int]string, error) {
	return nil, errors.New("database unavailable")
}

func TestResolveReindexFolderPathsDegradesToEmptyOnLookupFailure(t *testing.T) {
	service := &Service{FolderPaths: failingFolderPathResolver{}}

	folderPaths := service.resolveReindexFolderPaths([]JobModel{{Scope: []byte(`{"reindex_key":"folder:7"}`)}})

	if len(folderPaths) != 0 {
		t.Fatalf("expected no resolved paths, got %v", folderPaths)
	}
}
