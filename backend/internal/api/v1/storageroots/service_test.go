package storageroots

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"nas-go/api/internal/config"
	"nas-go/api/internal/roots"
	"nas-go/api/internal/storagepath"
	"nas-go/api/internal/storagevolume"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/diskspace"
)

// rootsRepoMock is an in-memory registry implementing RepositoryInterface.
type rootsRepoMock struct {
	mu     sync.Mutex
	nextID int
	models map[int]StorageRootModel

	getErr    error
	createErr error

	indexedItems     StorageRootIndexedItemsDto
	indexedItemsErr  error
	countedRootPaths []string
}

func newRootsRepoMock() *rootsRepoMock {
	return &rootsRepoMock{nextID: 1, models: map[int]StorageRootModel{}}
}

func (m *rootsRepoMock) GetDbContext() *database.DbContext { return database.NewDbContext(nil) }

func (m *rootsRepoMock) sorted() []StorageRootModel {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]StorageRootModel, 0, len(m.models))
	for id := 1; id < m.nextID; id++ {
		if model, ok := m.models[id]; ok {
			out = append(out, model)
		}
	}
	return out
}

func (m *rootsRepoMock) GetAll() ([]StorageRootModel, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.sorted(), nil
}

func (m *rootsRepoMock) CountIndexedItems(rootPath string) (StorageRootIndexedItemsDto, error) {
	m.countedRootPaths = append(m.countedRootPaths, rootPath)
	return m.indexedItems, m.indexedItemsErr
}

func (m *rootsRepoMock) GetByID(id int) (StorageRootModel, bool, error) {
	if m.getErr != nil {
		return StorageRootModel{}, false, m.getErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	model, ok := m.models[id]
	return model, ok, nil
}

func (m *rootsRepoMock) Create(tx *sql.Tx, model StorageRootModel) (StorageRootModel, error) {
	if m.createErr != nil {
		return StorageRootModel{}, m.createErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	model.ID = m.nextID
	model.CreatedAt = time.Now()
	m.nextID++
	m.models[model.ID] = model
	return model, nil
}

func (m *rootsRepoMock) Update(tx *sql.Tx, model StorageRootModel) (StorageRootModel, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.models[model.ID]
	if !ok {
		return StorageRootModel{}, ErrRootNotFound
	}
	current.Label = model.Label
	current.Enabled = model.Enabled
	m.models[model.ID] = current
	return current, nil
}

func (m *rootsRepoMock) Delete(tx *sql.Tx, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.models[id]; !ok {
		return ErrRootNotFound
	}
	delete(m.models, id)
	return nil
}

type indexTriggerMock struct {
	mu           sync.Mutex
	paths        []string
	removedPaths []string
	removeErr    error
}

func (m *indexTriggerMock) RemoveSubtreeFromIndex(path string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.removeErr != nil {
		return m.removeErr
	}
	m.removedPaths = append(m.removedPaths, path)
	return nil
}

func (m *indexTriggerMock) ScanDirTask(path string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.paths = append(m.paths, path)
}

func (m *indexTriggerMock) scanned() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.paths...)
}

func newServiceForTest(t *testing.T) (*Service, *rootsRepoMock, *indexTriggerMock) {
	t.Helper()
	previousEntryPoint := config.AppConfig.EntryPoint
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = previousEntryPoint
		roots.Reset()
	})
	roots.Reset()

	repo := newRootsRepoMock()
	trigger := &indexTriggerMock{}
	return NewService(repo, trigger, trigger), repo, trigger
}

func TestReloadRegistrySeedsEntryPointOnEmptyTable(t *testing.T) {
	service, repo, _ := newServiceForTest(t)
	entryPoint := t.TempDir()
	config.AppConfig.EntryPoint = entryPoint

	if err := service.ReloadRegistry(); err != nil {
		t.Fatalf("ReloadRegistry: %v", err)
	}

	registered, err := repo.GetAll()
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(registered) != 1 || registered[0].Path != filepath.Clean(entryPoint) {
		t.Fatalf("expected seeded entry point root, got %+v", registered)
	}
	primary, ok := roots.Primary()
	if !ok || primary.Path != filepath.Clean(entryPoint) {
		t.Fatalf("expected primary root %q in registry, got %+v ok=%v", entryPoint, primary, ok)
	}
}

func TestReloadRegistryWithoutEntryPointStaysEmpty(t *testing.T) {
	service, repo, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""

	if err := service.ReloadRegistry(); err != nil {
		t.Fatalf("ReloadRegistry: %v", err)
	}
	if registered, _ := repo.GetAll(); len(registered) != 0 {
		t.Fatalf("expected no seed without ENTRY_POINT, got %+v", registered)
	}
}

func TestReloadRegistryLoadsExistingRows(t *testing.T) {
	service, repo, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = t.TempDir()

	first := t.TempDir()
	second := t.TempDir()
	repo.Create(nil, StorageRootModel{Path: first, Label: "first", Enabled: true})
	repo.Create(nil, StorageRootModel{Path: second, Label: "second", Enabled: false})

	if err := service.ReloadRegistry(); err != nil {
		t.Fatalf("ReloadRegistry: %v", err)
	}

	enabled := roots.Enabled()
	if len(enabled) != 1 || enabled[0].Path != filepath.Clean(first) {
		t.Fatalf("expected only the enabled root in the registry, got %+v", enabled)
	}
}

func TestCreateRootValidAndIndexTriggered(t *testing.T) {
	service, _, trigger := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""
	newRoot := t.TempDir()

	created, err := service.CreateRoot(CreateStorageRootDto{Path: newRoot, Label: "Midia"})
	if err != nil {
		t.Fatalf("CreateRoot: %v", err)
	}
	if created.Path != filepath.Clean(newRoot) || created.Label != "Midia" || !created.Enabled {
		t.Fatalf("unexpected created root: %+v", created)
	}

	scanned := trigger.scanned()
	if len(scanned) != 1 || scanned[0] != created.Path {
		t.Fatalf("expected index trigger for %q, got %v", created.Path, scanned)
	}
}

func TestCreateRootWritesRootMarker(t *testing.T) {
	service, _, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""
	newRoot := t.TempDir()

	if _, err := service.CreateRoot(CreateStorageRootDto{Path: newRoot}); err != nil {
		t.Fatalf("CreateRoot: %v", err)
	}
	if !storagevolume.IsRootPresent(newRoot) {
		t.Fatalf("CreateRoot must write the root marker")
	}
}

func TestCreateRootDisabledSkipsIndex(t *testing.T) {
	service, _, trigger := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""
	disabled := false

	created, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Enabled: &disabled})
	if err != nil {
		t.Fatalf("CreateRoot: %v", err)
	}
	if created.Enabled {
		t.Fatalf("expected disabled root, got %+v", created)
	}
	if scanned := trigger.scanned(); len(scanned) != 0 {
		t.Fatalf("disabled root must not trigger indexing, got %v", scanned)
	}
}

func TestCreateRootLabelFallsBackToBaseName(t *testing.T) {
	service, _, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""
	newRoot := t.TempDir()

	created, err := service.CreateRoot(CreateStorageRootDto{Path: newRoot})
	if err != nil {
		t.Fatalf("CreateRoot: %v", err)
	}
	if created.Label != filepath.Base(filepath.Clean(newRoot)) {
		t.Fatalf("expected base-name label, got %q", created.Label)
	}
}

func TestCreateRootRejectsInvalidPathsWithSpecificReason(t *testing.T) {
	service, _, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""

	filePath := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(filePath, []byte("x"), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	cases := []struct {
		name      string
		candidate string
		expected  error
	}{
		{"empty", "", storagepath.ErrPathEmpty},
		{"relative", "relative/path", storagepath.ErrPathRelative},
		{"missing", filepath.Join(t.TempDir(), "missing"), storagepath.ErrPathMissing},
		{"not a directory", filePath, storagepath.ErrPathNotDirectory},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := service.CreateRoot(CreateStorageRootDto{Path: testCase.candidate}); !errors.Is(err, testCase.expected) {
				t.Fatalf("expected %v, got %v", testCase.expected, err)
			}
		})
	}
}

func TestCreateRootRejectsUnreadableAndUnwritablePaths(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission checks are bypassed for root")
	}
	service, _, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""

	unreadable := t.TempDir()
	unwritable := t.TempDir()
	if err := os.Chmod(unreadable, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	if err := os.Chmod(unwritable, 0o555); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(unreadable, 0o755)
		_ = os.Chmod(unwritable, 0o755)
	})

	if _, err := service.CreateRoot(CreateStorageRootDto{Path: unreadable}); !errors.Is(err, storagepath.ErrPathNotReadable) {
		t.Fatalf("expected ErrPathNotReadable, got %v", err)
	}
	if _, err := service.CreateRoot(CreateStorageRootDto{Path: unwritable}); !errors.Is(err, storagepath.ErrPathNotWritable) {
		t.Fatalf("expected ErrPathNotWritable, got %v", err)
	}
}

func TestCreateRootRejectsOverlapWithColdTierAndBackupDestination(t *testing.T) {
	service, _, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""

	base := t.TempDir()
	coldTier := filepath.Join(base, "cold")
	backupDestination := filepath.Join(base, "nested", "backup")
	for _, directory := range []string{coldTier, backupDestination} {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}
	service.SetAreasProvider(func() ([]storagepath.Area, error) {
		return []storagepath.Area{
			{Kind: storagepath.AreaColdTier, Path: coldTier},
			{Kind: storagepath.AreaBackupDestination, Path: backupDestination},
		}, nil
	})

	insideCold := filepath.Join(coldTier, "inner")
	if err := os.MkdirAll(insideCold, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	var overlap *storagepath.OverlapError
	_, err := service.CreateRoot(CreateStorageRootDto{Path: insideCold, Label: "inner"})
	if !errors.As(err, &overlap) || overlap.Area.Kind != storagepath.AreaColdTier {
		t.Fatalf("root inside cold tier: expected cold tier OverlapError, got %v", err)
	}

	_, err = service.CreateRoot(CreateStorageRootDto{Path: base, Label: "parent"})
	if !errors.Is(err, storagepath.ErrPathOverlap) {
		t.Fatalf("root containing cold tier: expected ErrPathOverlap, got %v", err)
	}

	_, err = service.CreateRoot(CreateStorageRootDto{Path: filepath.Join(base, "nested"), Label: "nested"})
	if !errors.As(err, &overlap) || overlap.Area.Kind != storagepath.AreaBackupDestination {
		t.Fatalf("root containing backup destination: expected backup OverlapError, got %v", err)
	}
}

func TestCreateRootRejectsDuplicateAndOverlap(t *testing.T) {
	service, _, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""

	base := t.TempDir()
	child := filepath.Join(base, "child")
	if err := os.MkdirAll(child, 0755); err != nil {
		t.Fatalf("mkdir child: %v", err)
	}

	if _, err := service.CreateRoot(CreateStorageRootDto{Path: base, Label: "base"}); err != nil {
		t.Fatalf("CreateRoot base: %v", err)
	}

	if _, err := service.CreateRoot(CreateStorageRootDto{Path: base, Label: "again"}); !errors.Is(err, ErrDuplicateRoot) {
		t.Fatalf("same path: expected ErrDuplicateRoot, got %v", err)
	}
	if _, err := service.CreateRoot(CreateStorageRootDto{Path: child, Label: "child"}); !errors.Is(err, storagepath.ErrPathOverlap) {
		t.Fatalf("descendant: expected ErrPathOverlap, got %v", err)
	}
	if _, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "base"}); !errors.Is(err, ErrDuplicateRoot) {
		t.Fatalf("same label: expected ErrDuplicateRoot, got %v", err)
	}
	if _, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "bad/label"}); !errors.Is(err, ErrInvalidRootLabel) {
		t.Fatalf("path-like label: expected ErrInvalidRootLabel, got %v", err)
	}
}

func TestUpdateRootChangesLabelAndEnabled(t *testing.T) {
	service, _, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""

	if _, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "primary"}); err != nil {
		t.Fatalf("CreateRoot primary: %v", err)
	}
	created, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "secondary"})
	if err != nil {
		t.Fatalf("CreateRoot secondary: %v", err)
	}

	disabled := false
	updated, err := service.UpdateRoot(created.ID, UpdateStorageRootDto{Label: "renamed", Enabled: &disabled})
	if err != nil {
		t.Fatalf("UpdateRoot: %v", err)
	}
	if updated.Label != "renamed" || updated.Enabled {
		t.Fatalf("unexpected update result: %+v", updated)
	}

	enabled := roots.Enabled()
	if len(enabled) != 1 || enabled[0].Label != "primary" {
		t.Fatalf("registry should drop the disabled root, got %+v", enabled)
	}
}

func TestUpdateRootNotFound(t *testing.T) {
	service, _, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""

	if _, err := service.UpdateRoot(42, UpdateStorageRootDto{Label: "x"}); !errors.Is(err, ErrRootNotFound) {
		t.Fatalf("expected ErrRootNotFound, got %v", err)
	}
}

func TestPrimaryRootCannotBeDisabledOrDeleted(t *testing.T) {
	service, _, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""

	primary, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "primary"})
	if err != nil {
		t.Fatalf("CreateRoot: %v", err)
	}

	disabled := false
	if _, err := service.UpdateRoot(primary.ID, UpdateStorageRootDto{Enabled: &disabled}); !errors.Is(err, ErrPrimaryRootImmutable) {
		t.Fatalf("disable primary: expected ErrPrimaryRootImmutable, got %v", err)
	}
	if err := service.DeleteRoot(primary.ID); !errors.Is(err, ErrPrimaryRootImmutable) {
		t.Fatalf("delete primary: expected ErrPrimaryRootImmutable, got %v", err)
	}
}

func TestDeleteSecondaryRootRemovesFromRegistry(t *testing.T) {
	service, repo, trigger := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""

	if _, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "primary"}); err != nil {
		t.Fatalf("CreateRoot primary: %v", err)
	}
	secondary, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "secondary"})
	if err != nil {
		t.Fatalf("CreateRoot secondary: %v", err)
	}

	if err := service.DeleteRoot(secondary.ID); err != nil {
		t.Fatalf("DeleteRoot: %v", err)
	}
	if registered, _ := repo.GetAll(); len(registered) != 1 {
		t.Fatalf("expected one remaining root, got %+v", registered)
	}
	if enabled := roots.Enabled(); len(enabled) != 1 || enabled[0].Label != "primary" {
		t.Fatalf("registry should hold only the primary, got %+v", enabled)
	}
	if len(trigger.removedPaths) != 1 || trigger.removedPaths[0] != secondary.Path {
		t.Fatalf("expected the secondary path to leave the index, got %+v", trigger.removedPaths)
	}
}

func TestDeleteRootKeepsRootWhenIndexRemovalFails(t *testing.T) {
	service, repo, trigger := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""

	if _, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "primary"}); err != nil {
		t.Fatalf("CreateRoot primary: %v", err)
	}
	secondary, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "secondary"})
	if err != nil {
		t.Fatalf("CreateRoot secondary: %v", err)
	}
	trigger.removeErr = errors.New("index unavailable")

	if err := service.DeleteRoot(secondary.ID); err == nil {
		t.Fatalf("DeleteRoot: expected error")
	}
	if registered, _ := repo.GetAll(); len(registered) != 2 {
		t.Fatalf("root must stay registered when its items could not leave the index, got %+v", registered)
	}
}

func TestDeleteUnknownRootReturnsNotFoundWithoutTouchingIndex(t *testing.T) {
	service, _, trigger := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""

	if _, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "primary"}); err != nil {
		t.Fatalf("CreateRoot primary: %v", err)
	}

	if err := service.DeleteRoot(999); !errors.Is(err, ErrRootNotFound) {
		t.Fatalf("expected ErrRootNotFound, got %v", err)
	}
	if len(trigger.removedPaths) != 0 {
		t.Fatalf("unknown root must not touch the index, got %+v", trigger.removedPaths)
	}
}

func TestGetRootsReturnsDtos(t *testing.T) {
	service, _, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""

	created, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "primary"})
	if err != nil {
		t.Fatalf("CreateRoot: %v", err)
	}

	dtos, err := service.GetRoots()
	if err != nil {
		t.Fatalf("GetRoots: %v", err)
	}
	if len(dtos) != 1 || dtos[0].ID != created.ID || dtos[0].Label != "primary" {
		t.Fatalf("unexpected dtos: %+v", dtos)
	}
}

func TestServiceSurfacesRepositoryErrors(t *testing.T) {
	service, repo, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""
	repo.getErr = errors.New("boom")

	if _, err := service.GetRoots(); err == nil {
		t.Fatalf("GetRoots: expected error")
	}
	if _, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir()}); err == nil {
		t.Fatalf("CreateRoot: expected error")
	}
	if _, err := service.UpdateRoot(1, UpdateStorageRootDto{}); err == nil {
		t.Fatalf("UpdateRoot: expected error")
	}
	if err := service.DeleteRoot(1); err == nil {
		t.Fatalf("DeleteRoot: expected error")
	}
	if err := service.ReloadRegistry(); err == nil {
		t.Fatalf("ReloadRegistry: expected error")
	}
}

func TestReloadRegistrySeedFailureIsReturned(t *testing.T) {
	service, repo, _ := newServiceForTest(t)
	config.AppConfig.EntryPoint = t.TempDir()
	repo.createErr = errors.New("insert failed")

	if err := service.ReloadRegistry(); err == nil {
		t.Fatalf("expected seed failure to surface")
	}
}

func TestReenablingRootTriggersIndexingButRenamingDoesNot(t *testing.T) {
	service, _, trigger := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""

	if _, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "primary"}); err != nil {
		t.Fatalf("CreateRoot primary: %v", err)
	}
	disabled := false
	secondary, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "secondary", Enabled: &disabled})
	if err != nil {
		t.Fatalf("CreateRoot secondary: %v", err)
	}
	scansBeforeUpdates := len(trigger.scanned())

	if _, err := service.UpdateRoot(secondary.ID, UpdateStorageRootDto{Label: "renamed-while-disabled"}); err != nil {
		t.Fatalf("rename disabled root: %v", err)
	}
	enabled := true
	if _, err := service.UpdateRoot(secondary.ID, UpdateStorageRootDto{Enabled: &enabled}); err != nil {
		t.Fatalf("re-enable root: %v", err)
	}
	if _, err := service.UpdateRoot(secondary.ID, UpdateStorageRootDto{Label: "renamed-while-enabled"}); err != nil {
		t.Fatalf("rename enabled root: %v", err)
	}

	newScans := trigger.scanned()[scansBeforeUpdates:]
	if len(newScans) != 1 || newScans[0] != secondary.Path {
		t.Fatalf("expected exactly one scan of the re-enabled root, got %v", newScans)
	}
}

func newReadingService(t *testing.T, enabled bool, isAvailable bool) (*Service, *rootsRepoMock, int) {
	t.Helper()
	repo := newRootsRepoMock()
	repo.models[1] = StorageRootModel{ID: 1, Path: "/data/a", Label: "a", Enabled: enabled}
	repo.nextID = 2
	service := NewService(repo, nil, nil)
	service.isRootAvailable = func(string) bool { return isAvailable }
	return service, repo, 1
}

func TestGetRootSituation(t *testing.T) {
	cases := []struct {
		name        string
		isEnabled   bool
		isAvailable bool
		want        StorageRootSituation
	}{
		{"disabled wins over availability", false, true, StorageRootSituationDisabled},
		{"disabled and unavailable", false, false, StorageRootSituationDisabled},
		{"unavailable", true, false, StorageRootSituationUnavailable},
		{"active", true, true, StorageRootSituationActive},
	}
	for _, testCase := range cases {
		service, _, id := newReadingService(t, testCase.isEnabled, testCase.isAvailable)
		got, err := service.GetRootSituation(id)
		if err != nil || got.Situation != testCase.want {
			t.Fatalf("%s: got %+v, %v, want %s", testCase.name, got, err, testCase.want)
		}
	}
}

func TestRootReadingReturnsNotFoundForUnknownID(t *testing.T) {
	service, _, _ := newReadingService(t, true, true)
	if _, err := service.GetRootSituation(99); !errors.Is(err, ErrRootNotFound) {
		t.Fatalf("situation: %v", err)
	}
	if _, err := service.GetRootIndexedItems(99); !errors.Is(err, ErrRootNotFound) {
		t.Fatalf("indexed items: %v", err)
	}
	if _, err := service.GetRootVolumeSpace(99); !errors.Is(err, ErrRootNotFound) {
		t.Fatalf("volume space: %v", err)
	}
}

func TestGetRootIndexedItemsDelegatesToRepositoryEvenWhenDisabled(t *testing.T) {
	service, repo, id := newReadingService(t, false, false)
	repo.indexedItems = StorageRootIndexedItemsDto{Files: 5, Folders: 2}

	got, err := service.GetRootIndexedItems(id)
	if err != nil || got != repo.indexedItems {
		t.Fatalf("got %+v, %v", got, err)
	}
	if len(repo.countedRootPaths) != 1 || repo.countedRootPaths[0] != "/data/a" {
		t.Fatalf("counted paths = %v", repo.countedRootPaths)
	}
}

func TestGetRootIndexedItemsPropagatesRepositoryError(t *testing.T) {
	service, repo, id := newReadingService(t, true, true)
	repo.indexedItemsErr = errors.New("db down")
	if _, err := service.GetRootIndexedItems(id); !errors.Is(err, repo.indexedItemsErr) {
		t.Fatalf("got %v", err)
	}
}

func TestGetRootVolumeSpaceComputesUsedBytes(t *testing.T) {
	service, _, id := newReadingService(t, false, true)
	var queriedPath string
	service.readVolumeUsage = func(path string) (diskspace.VolumeUsage, error) {
		queriedPath = path
		return diskspace.VolumeUsage{TotalBytes: 1000, AvailableBytes: 300}, nil
	}

	got, err := service.GetRootVolumeSpace(id)
	want := StorageRootVolumeSpaceDto{TotalBytes: 1000, AvailableBytes: 300, UsedBytes: 700}
	if err != nil || got != want || queriedPath != "/data/a" {
		t.Fatalf("got %+v, %v, path %q", got, err, queriedPath)
	}
}

func TestGetRootVolumeSpaceUnavailableRoot(t *testing.T) {
	service, _, id := newReadingService(t, true, false)
	service.readVolumeUsage = func(string) (diskspace.VolumeUsage, error) {
		t.Fatal("volume must not be read for an unavailable root")
		return diskspace.VolumeUsage{}, nil
	}
	if _, err := service.GetRootVolumeSpace(id); !errors.Is(err, ErrRootUnavailable) {
		t.Fatalf("got %v", err)
	}
}

func TestGetRootVolumeSpaceStatfsFailureIsUnavailable(t *testing.T) {
	service, _, id := newReadingService(t, true, true)
	service.readVolumeUsage = func(string) (diskspace.VolumeUsage, error) {
		return diskspace.VolumeUsage{}, errors.New("statfs failed")
	}
	if _, err := service.GetRootVolumeSpace(id); !errors.Is(err, ErrRootUnavailable) {
		t.Fatalf("got %v", err)
	}
}
