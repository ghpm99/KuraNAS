package app

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/api/v1/backup"
	"nas-go/api/internal/api/v1/storageroots"
	"nas-go/api/internal/api/v1/tiering"
	"nas-go/api/internal/api/v1/watchfolders"
	"nas-go/api/internal/storagepath"
	"nas-go/api/pkg/database"
)

type rootsRepositoryStub struct {
	storageroots.RepositoryInterface
	models []storageroots.StorageRootModel
}

func (stub rootsRepositoryStub) GetAll() ([]storageroots.StorageRootModel, error) {
	return stub.models, nil
}

type tieringServiceStub struct {
	tiering.ServiceInterface
	coldDirPath string
}

func (stub tieringServiceStub) GetSettings() (tiering.SettingsDto, error) {
	return tiering.SettingsDto{ColdDirPath: stub.coldDirPath}, nil
}

type backupServiceStub struct {
	backup.ServiceInterface
	destinationPath string
}

func (stub backupServiceStub) GetSettings() (backup.SettingsDto, error) {
	return backup.SettingsDto{DestinationPath: stub.destinationPath}, nil
}

type watchFoldersRepositoryStub struct {
	models []watchfolders.WatchFolderModel
}

func (stub watchFoldersRepositoryStub) GetDbContext() *database.DbContext { return nil }
func (stub watchFoldersRepositoryStub) GetAll() ([]watchfolders.WatchFolderModel, error) {
	return stub.models, nil
}
func (stub watchFoldersRepositoryStub) GetByID(int) (watchfolders.WatchFolderModel, error) {
	return watchfolders.WatchFolderModel{}, sql.ErrNoRows
}
func (stub watchFoldersRepositoryStub) Create(*sql.Tx, watchfolders.WatchFolderModel) (watchfolders.WatchFolderModel, error) {
	return watchfolders.WatchFolderModel{}, nil
}
func (stub watchFoldersRepositoryStub) Update(*sql.Tx, watchfolders.WatchFolderModel) (watchfolders.WatchFolderModel, error) {
	return watchfolders.WatchFolderModel{}, nil
}
func (stub watchFoldersRepositoryStub) Delete(*sql.Tx, int) error                    { return nil }
func (stub watchFoldersRepositoryStub) UpdateLastScan(*sql.Tx, int, time.Time) error { return nil }
func (stub watchFoldersRepositoryStub) AddImportedCount(*sql.Tx, int, int) error     { return nil }

func TestStorageAreasProviderListsEveryAreaIncludingWatchFolders(t *testing.T) {
	provider := newStorageAreasProvider(
		rootsRepositoryStub{models: []storageroots.StorageRootModel{{ID: 1, Path: "/data", Label: "Principal"}}},
		tieringServiceStub{coldDirPath: "/cold"},
		backupServiceStub{destinationPath: "/backup"},
		watchFoldersRepositoryStub{models: []watchfolders.WatchFolderModel{{ID: 1, Path: "/inbox"}}},
	)

	areas, err := provider()
	if err != nil {
		t.Fatalf("provider returned error: %v", err)
	}
	kindsByPath := map[string]storagepath.AreaKind{}
	for _, area := range areas {
		kindsByPath[area.Path] = area.Kind
	}
	expected := map[string]storagepath.AreaKind{
		"/data":   storagepath.AreaStorageRoot,
		"/cold":   storagepath.AreaColdTier,
		"/backup": storagepath.AreaBackupDestination,
		"/inbox":  storagepath.AreaWatchFolder,
	}
	for path, kind := range expected {
		if kindsByPath[path] != kind {
			t.Fatalf("expected %s as %s, got areas %+v", path, kind, areas)
		}
	}
}
