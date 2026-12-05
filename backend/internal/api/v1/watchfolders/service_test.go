package watchfolders

import (
	"database/sql"
	"errors"
	"nas-go/api/internal/storagepath"
	"nas-go/api/pkg/database"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type serviceRepositoryMock struct {
	db     *database.DbContext
	models map[int]WatchFolderModel
	nextID int
}

func newServiceRepositoryMock() *serviceRepositoryMock {
	return &serviceRepositoryMock{
		db:     database.NewDbContext(nil),
		models: make(map[int]WatchFolderModel),
		nextID: 1,
	}
}

func (m *serviceRepositoryMock) GetDbContext() *database.DbContext { return m.db }

func (m *serviceRepositoryMock) GetAll() ([]WatchFolderModel, error) {
	result := make([]WatchFolderModel, 0, len(m.models))
	for _, model := range m.models {
		result = append(result, model)
	}
	return result, nil
}

func (m *serviceRepositoryMock) GetByID(id int) (WatchFolderModel, error) {
	model, ok := m.models[id]
	if !ok {
		return WatchFolderModel{}, sql.ErrNoRows
	}
	return model, nil
}

func (m *serviceRepositoryMock) Create(tx *sql.Tx, model WatchFolderModel) (WatchFolderModel, error) {
	model.ID = m.nextID
	m.nextID++
	now := time.Now()
	model.CreatedAt = now
	model.UpdatedAt = now
	m.models[model.ID] = model
	return model, nil
}

func (m *serviceRepositoryMock) Update(tx *sql.Tx, model WatchFolderModel) (WatchFolderModel, error) {
	if _, ok := m.models[model.ID]; !ok {
		return WatchFolderModel{}, sql.ErrNoRows
	}
	model.UpdatedAt = time.Now()
	m.models[model.ID] = model
	return model, nil
}

func (m *serviceRepositoryMock) Delete(tx *sql.Tx, id int) error {
	if _, ok := m.models[id]; !ok {
		return sql.ErrNoRows
	}
	delete(m.models, id)
	return nil
}

func (m *serviceRepositoryMock) UpdateLastScan(tx *sql.Tx, id int, lastScanAt time.Time) error {
	model, ok := m.models[id]
	if !ok {
		return sql.ErrNoRows
	}
	model.LastScanAt = &lastScanAt
	model.UpdatedAt = time.Now()
	m.models[id] = model
	return nil
}

func (m *serviceRepositoryMock) AddImportedCount(tx *sql.Tx, id int, importedFiles int) error {
	model, ok := m.models[id]
	if !ok {
		return sql.ErrNoRows
	}
	model.ImportedCount += int64(importedFiles)
	m.models[id] = model
	return nil
}

func newServiceWithAreas(repository *serviceRepositoryMock, areas ...storagepath.Area) *Service {
	service := NewService(repository)
	service.SetAreasProvider(func() ([]storagepath.Area, error) { return areas, nil })
	return service
}

func TestCreateWatchFolderSuccess(t *testing.T) {
	watch := t.TempDir()

	service := newServiceWithAreas(newServiceRepositoryMock(), storagepath.Area{Kind: storagepath.AreaStorageRoot, Path: t.TempDir(), Label: "Principal"})
	dto, err := service.CreateWatchFolder(CreateWatchFolderDto{Path: "  " + watch + "  ", Label: "OneDrive"})
	if err != nil {
		t.Fatalf("CreateWatchFolder returned error: %v", err)
	}
	if dto.ID <= 0 {
		t.Fatalf("expected positive id, got %d", dto.ID)
	}
	if dto.Path != watch {
		t.Fatalf("expected path %s, got %s", watch, dto.Path)
	}
}

func TestCreateWatchFolderPathMissing(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")

	_, err := newServiceWithAreas(newServiceRepositoryMock()).CreateWatchFolder(CreateWatchFolderDto{Path: missing})
	if !errors.Is(err, storagepath.ErrPathMissing) {
		t.Fatalf("expected ErrPathMissing, got %v", err)
	}
}

func TestCreateWatchFolderRelativePath(t *testing.T) {
	_, err := newServiceWithAreas(newServiceRepositoryMock()).CreateWatchFolder(CreateWatchFolderDto{Path: "Downloads"})
	if !errors.Is(err, storagepath.ErrPathRelative) {
		t.Fatalf("expected ErrPathRelative, got %v", err)
	}
}

func TestCreateWatchFolderRefusesStorageAreasInBothDirections(t *testing.T) {
	rootPath := t.TempDir()
	insideRoot := filepath.Join(rootPath, "OneDrive")
	coldTierParent := t.TempDir()
	coldTierPath := filepath.Join(coldTierParent, "cold")
	backupPath := t.TempDir()
	for _, folder := range []string{insideRoot, coldTierPath} {
		if err := os.MkdirAll(folder, 0755); err != nil {
			t.Fatalf("mkdir %s: %v", folder, err)
		}
	}
	areas := []storagepath.Area{
		{Kind: storagepath.AreaStorageRoot, Path: rootPath, Label: "Principal"},
		{Kind: storagepath.AreaColdTier, Path: coldTierPath},
		{Kind: storagepath.AreaBackupDestination, Path: backupPath},
	}

	for _, candidate := range []string{rootPath, insideRoot, coldTierParent, backupPath} {
		_, err := newServiceWithAreas(newServiceRepositoryMock(), areas...).CreateWatchFolder(CreateWatchFolderDto{Path: candidate})
		if !errors.Is(err, storagepath.ErrPathOverlap) {
			t.Fatalf("%s must be refused as overlapping a storage area, got %v", candidate, err)
		}
	}
}

func TestCreateWatchFolderDuplicate(t *testing.T) {
	watch := t.TempDir()
	repo := newServiceRepositoryMock()
	repo.models[1] = WatchFolderModel{ID: 1, Path: watch, Enabled: true}
	repo.nextID = 2

	_, err := newServiceWithAreas(repo).CreateWatchFolder(CreateWatchFolderDto{Path: watch})
	if !errors.Is(err, ErrPathAlreadyWatched) {
		t.Fatalf("expected ErrPathAlreadyWatched, got %v", err)
	}
}

func TestCreateWatchFolderRefusesNestingWithAnotherWatchFolder(t *testing.T) {
	outerWatch := t.TempDir()
	innerWatch := filepath.Join(outerWatch, "Camera")
	if err := os.MkdirAll(innerWatch, 0755); err != nil {
		t.Fatalf("mkdir inner: %v", err)
	}

	containedRepo := newServiceRepositoryMock()
	containedRepo.models[1] = WatchFolderModel{ID: 1, Path: outerWatch, Enabled: true}
	containedRepo.nextID = 2
	if _, err := newServiceWithAreas(containedRepo).CreateWatchFolder(CreateWatchFolderDto{Path: innerWatch}); !errors.Is(err, ErrPathOverlapsWatchFolder) {
		t.Fatalf("a folder inside a watch folder must be refused, got %v", err)
	}

	containingRepo := newServiceRepositoryMock()
	containingRepo.models[1] = WatchFolderModel{ID: 1, Path: innerWatch, Enabled: true}
	containingRepo.nextID = 2
	if _, err := newServiceWithAreas(containingRepo).CreateWatchFolder(CreateWatchFolderDto{Path: outerWatch}); !errors.Is(err, ErrPathOverlapsWatchFolder) {
		t.Fatalf("a folder containing a watch folder must be refused, got %v", err)
	}
}

func TestUpdateWatchFolderSuccess(t *testing.T) {
	watchA := t.TempDir()
	watchB := t.TempDir()
	repo := newServiceRepositoryMock()
	repo.models[1] = WatchFolderModel{ID: 1, Path: watchA, Label: "A", Enabled: true}
	repo.nextID = 2

	newLabel := "Updated"
	enabled := false
	updated, err := newServiceWithAreas(repo).UpdateWatchFolder(1, UpdateWatchFolderDto{Path: &watchB, Label: &newLabel, Enabled: &enabled})
	if err != nil {
		t.Fatalf("UpdateWatchFolder returned error: %v", err)
	}
	if updated.Path != watchB || updated.Label != newLabel || updated.Enabled != enabled {
		t.Fatalf("unexpected update result: %+v", updated)
	}
}

func TestUpdateWatchFolderKeepingItsOwnPathIsNotADuplicate(t *testing.T) {
	watch := t.TempDir()
	repo := newServiceRepositoryMock()
	repo.models[1] = WatchFolderModel{ID: 1, Path: watch, Enabled: true}
	repo.nextID = 2

	if _, err := newServiceWithAreas(repo).UpdateWatchFolder(1, UpdateWatchFolderDto{Path: &watch}); err != nil {
		t.Fatalf("saving a watch folder with its own path must succeed, got %v", err)
	}
}

func TestPausingWatchFolderWhosePathVanishedSucceeds(t *testing.T) {
	vanishedPath := filepath.Join(t.TempDir(), "unplugged")
	repo := newServiceRepositoryMock()
	repo.models[1] = WatchFolderModel{ID: 1, Path: vanishedPath, Enabled: true}
	repo.nextID = 2

	paused := false
	updated, err := newServiceWithAreas(repo).UpdateWatchFolder(1, UpdateWatchFolderDto{Enabled: &paused})
	if err != nil {
		t.Fatalf("pausing must not revalidate an unchanged path, got %v", err)
	}
	if updated.Enabled {
		t.Fatalf("expected the watch folder paused")
	}
}

func TestDeleteWatchFolderSuccess(t *testing.T) {
	repo := newServiceRepositoryMock()
	repo.models[1] = WatchFolderModel{ID: 1, Path: t.TempDir(), Enabled: true}
	service := NewService(repo)

	if err := service.DeleteWatchFolder(1); err != nil {
		t.Fatalf("DeleteWatchFolder returned error: %v", err)
	}
	if len(repo.models) != 0 {
		t.Fatalf("expected empty repo after delete")
	}
}

func TestGetEnabledWatchFolders(t *testing.T) {
	repo := newServiceRepositoryMock()
	repo.models[1] = WatchFolderModel{ID: 1, Path: t.TempDir(), Enabled: true}
	repo.models[2] = WatchFolderModel{ID: 2, Path: t.TempDir(), Enabled: false}

	service := NewService(repo)
	enabled, err := service.GetEnabledWatchFolders()
	if err != nil {
		t.Fatalf("GetEnabledWatchFolders returned error: %v", err)
	}
	if len(enabled) != 1 || enabled[0].ID != 1 {
		t.Fatalf("expected only id=1 enabled, got %+v", enabled)
	}
}

func TestGetWatchFoldersReportsSituationOfEachFolder(t *testing.T) {
	activePath := t.TempDir()
	repo := newServiceRepositoryMock()
	repo.models[1] = WatchFolderModel{ID: 1, Path: activePath, Enabled: true, ImportedCount: 7}
	repo.models[2] = WatchFolderModel{ID: 2, Path: t.TempDir(), Enabled: false}
	repo.models[3] = WatchFolderModel{ID: 3, Path: filepath.Join(t.TempDir(), "unplugged"), Enabled: true}

	watchFolders, err := newServiceWithAreas(repo).GetWatchFolders()
	if err != nil {
		t.Fatalf("GetWatchFolders returned error: %v", err)
	}
	watchFoldersByID := map[int]WatchFolderDto{}
	for _, watchFolder := range watchFolders {
		watchFoldersByID[watchFolder.ID] = watchFolder
	}
	if watchFoldersByID[1].Situation != WatchFolderSituationActive || watchFoldersByID[2].Situation != WatchFolderSituationPaused || watchFoldersByID[3].Situation != WatchFolderSituationUnavailable {
		t.Fatalf("unexpected situations: %+v", watchFoldersByID)
	}
	if watchFoldersByID[1].ImportedCount != 7 {
		t.Fatalf("expected imported count 7, got %d", watchFoldersByID[1].ImportedCount)
	}
}

func TestUnavailableWatchFolderBecomesActiveWhenPathReturns(t *testing.T) {
	returningPath := filepath.Join(t.TempDir(), "usb")
	repo := newServiceRepositoryMock()
	repo.models[1] = WatchFolderModel{ID: 1, Path: returningPath, Enabled: true}
	service := newServiceWithAreas(repo)

	before, _ := service.GetWatchFolders()
	if err := os.MkdirAll(returningPath, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	after, _ := service.GetWatchFolders()

	if before[0].Situation != WatchFolderSituationUnavailable || after[0].Situation != WatchFolderSituationActive {
		t.Fatalf("expected unavailable then active, got %s then %s", before[0].Situation, after[0].Situation)
	}
}

func TestAddWatchFolderImportedFilesAccumulates(t *testing.T) {
	repo := newServiceRepositoryMock()
	repo.models[1] = WatchFolderModel{ID: 1, Path: t.TempDir(), Enabled: true}
	service := newServiceWithAreas(repo)

	if err := service.AddWatchFolderImportedFiles(1, 3); err != nil {
		t.Fatalf("AddWatchFolderImportedFiles: %v", err)
	}
	if err := service.AddWatchFolderImportedFiles(1, 0); err != nil {
		t.Fatalf("zero imports must be a no-op, got %v", err)
	}
	if err := service.AddWatchFolderImportedFiles(1, 2); err != nil {
		t.Fatalf("AddWatchFolderImportedFiles: %v", err)
	}
	if repo.models[1].ImportedCount != 5 {
		t.Fatalf("expected 5 imported, got %d", repo.models[1].ImportedCount)
	}
	if err := service.AddWatchFolderImportedFiles(99, 1); !errors.Is(err, ErrWatchFolderNotFound) {
		t.Fatalf("expected ErrWatchFolderNotFound, got %v", err)
	}
	if err := service.AddWatchFolderImportedFiles(0, 1); !errors.Is(err, ErrInvalidWatchFolderID) {
		t.Fatalf("expected ErrInvalidWatchFolderID, got %v", err)
	}
}
