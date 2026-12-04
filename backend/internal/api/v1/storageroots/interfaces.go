package storageroots

import (
	"database/sql"

	"nas-go/api/pkg/database"
)

type RepositoryInterface interface {
	GetDbContext() *database.DbContext
	GetAll() ([]StorageRootModel, error)
	GetByID(id int) (StorageRootModel, bool, error)
	Create(tx *sql.Tx, model StorageRootModel) (StorageRootModel, error)
	Update(tx *sql.Tx, model StorageRootModel) (StorageRootModel, error)
	Delete(tx *sql.Tx, id int) error
	CountIndexedItems(rootPath string) (StorageRootIndexedItemsDto, error)
}

type ServiceInterface interface {
	GetRoots() ([]StorageRootDto, error)
	CreateRoot(request CreateStorageRootDto) (StorageRootDto, error)
	UpdateRoot(id int, request UpdateStorageRootDto) (StorageRootDto, error)
	DeleteRoot(id int) error
	GetRootSituation(id int) (StorageRootSituationDto, error)
	GetRootIndexedItems(id int) (StorageRootIndexedItemsDto, error)
	GetRootVolumeSpace(id int) (StorageRootVolumeSpaceDto, error)
	// ReloadRegistry re-reads the table into the in-memory registry (boot,
	// and after every CRUD change). Seeds ENTRY_POINT when the table is empty.
	ReloadRegistry() error
}

// IndexTrigger is the slice of the files domain the roots need: a newly
// registered root must be indexed without waiting for the next boot.
type IndexTrigger interface {
	ScanDirTask(path string)
}

// IndexRemover is the slice of the files domain a removed root needs: its
// items leave the index while the files on disk stay untouched.
type IndexRemover interface {
	RemoveSubtreeFromIndex(path string) error
}

// IndexLauncher starts a tracked reindex job for a scope key and paths,
// returning the job id (an already running job of the same key is reused).
type IndexLauncher interface {
	LaunchReindex(reindexKey string, paths []string) (jobID int, isAlreadyRunning bool, err error)
}
