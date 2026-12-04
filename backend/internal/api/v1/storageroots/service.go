package storageroots

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"

	"nas-go/api/internal/config"
	"nas-go/api/internal/reindexkey"
	"nas-go/api/internal/roots"
	"nas-go/api/internal/storagepath"
	"nas-go/api/internal/storagevolume"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/diskspace"
)

type Service struct {
	Repository   RepositoryInterface
	IndexTrigger IndexTrigger
	IndexRemover IndexRemover

	indexLauncher   IndexLauncher
	areasProvider   storagepath.AreasProvider
	isRootAvailable func(rootPath string) bool
	readVolumeUsage func(path string) (diskspace.VolumeUsage, error)
}

func NewService(repository RepositoryInterface, indexTrigger IndexTrigger, indexRemover IndexRemover) *Service {
	service := &Service{Repository: repository, IndexTrigger: indexTrigger, IndexRemover: indexRemover}
	service.areasProvider = service.RegisteredRootAreas
	service.isRootAvailable = func(rootPath string) bool { return roots.IsAvailable(roots.Root{Path: rootPath}) }
	service.readVolumeUsage = diskspace.VolumeUsageAt
	return service
}

func (s *Service) withTransaction(fn func(tx *sql.Tx) error) error {
	return database.ExecOptionalTx(s.Repository.GetDbContext(), fn)
}

// ReloadRegistry loads the table into the in-memory registry. With an empty
// table and a configured ENTRY_POINT it seeds the legacy root first, so
// existing installs migrate without user action.
func (s *Service) ReloadRegistry() error {
	models, err := s.Repository.GetAll()
	if err != nil {
		return err
	}

	if len(models) == 0 {
		seeded, seedErr := s.seedFromEntryPoint()
		if seedErr != nil {
			return seedErr
		}
		models = seeded
	}

	registry := make([]roots.Root, 0, len(models))
	for index := range models {
		registry = append(registry, models[index].toRegistryRoot())
	}
	roots.Set(registry)
	return nil
}

func (s *Service) seedFromEntryPoint() ([]StorageRootModel, error) {
	entryPoint := strings.TrimSpace(config.AppConfig.EntryPoint)
	if entryPoint == "" {
		return nil, nil
	}
	cleanPath := filepath.Clean(entryPoint)

	var created StorageRootModel
	err := s.withTransaction(func(tx *sql.Tx) error {
		var createErr error
		created, createErr = s.Repository.Create(tx, StorageRootModel{
			Path:    cleanPath,
			Label:   filepath.Base(cleanPath),
			Enabled: true,
		})
		return createErr
	})
	if err != nil {
		return nil, fmt.Errorf("seed storage root from ENTRY_POINT: %w", err)
	}

	applog.Info("storageroots: seeded the primary storage root from ENTRY_POINT", "path", cleanPath)
	return []StorageRootModel{created}, nil
}

func (s *Service) GetRoots() ([]StorageRootDto, error) {
	models, err := s.Repository.GetAll()
	if err != nil {
		return nil, err
	}

	dtos := make([]StorageRootDto, 0, len(models))
	for index := range models {
		dtos = append(dtos, models[index].ToDto())
	}
	return dtos, nil
}

func (s *Service) validateRootPath(candidate string, registered []StorageRootModel) (string, error) {
	cleanPath, err := storagepath.CheckFolder(candidate)
	if err != nil {
		return "", err
	}

	for _, existing := range registered {
		if filepath.Clean(existing.Path) == cleanPath {
			return "", ErrDuplicateRoot
		}
	}

	if err := storagepath.CheckNoOverlap(cleanPath, s.areasProvider, ""); err != nil {
		return "", err
	}
	return cleanPath, nil
}

// RegisteredRootAreas lists every registered root, enabled or not, as a storage area.
func (s *Service) RegisteredRootAreas() ([]storagepath.Area, error) {
	models, err := s.Repository.GetAll()
	if err != nil {
		return nil, err
	}
	areas := make([]storagepath.Area, 0, len(models))
	for _, model := range models {
		areas = append(areas, storagepath.Area{Kind: storagepath.AreaStorageRoot, Path: model.Path, Label: model.Label})
	}
	return areas, nil
}

// SetAreasProvider replaces the source of areas checked for overlap on create.
func (s *Service) SetAreasProvider(provider storagepath.AreasProvider) {
	s.areasProvider = provider
}

func validateRootLabel(candidate string, fallback string, registered []StorageRootModel, selfID int) (string, error) {
	label := strings.TrimSpace(candidate)
	if label == "" {
		label = fallback
	}
	if label == "" || strings.ContainsAny(label, "/\\") {
		return "", ErrInvalidRootLabel
	}
	for _, existing := range registered {
		if existing.ID != selfID && existing.Label == label {
			return "", ErrDuplicateRoot
		}
	}
	return label, nil
}

func (s *Service) CreateRoot(request CreateStorageRootDto) (StorageRootDto, error) {
	registered, err := s.Repository.GetAll()
	if err != nil {
		return StorageRootDto{}, err
	}

	cleanPath, err := s.validateRootPath(request.Path, registered)
	if err != nil {
		return StorageRootDto{}, err
	}
	label, err := validateRootLabel(request.Label, filepath.Base(cleanPath), registered, 0)
	if err != nil {
		return StorageRootDto{}, err
	}
	if err := storagevolume.InitializeRoot(cleanPath); err != nil {
		return StorageRootDto{}, fmt.Errorf("%w: %v", ErrInvalidRootPath, err)
	}

	enabled := true
	if request.Enabled != nil {
		enabled = *request.Enabled
	}

	var created StorageRootModel
	err = s.withTransaction(func(tx *sql.Tx) error {
		var createErr error
		created, createErr = s.Repository.Create(tx, StorageRootModel{
			Path:    cleanPath,
			Label:   label,
			Enabled: enabled,
		})
		return createErr
	})
	if err != nil {
		return StorageRootDto{}, err
	}

	if reloadErr := s.ReloadRegistry(); reloadErr != nil {
		applog.ErrorWithStack("storageroots: registry reload after create failed", reloadErr)
	}

	createdDto := created.ToDto()
	if enabled {
		createdDto.IndexingJobID = s.triggerIndexing(created)
	}

	return createdDto, nil
}

// isPrimary reports whether id is the first registered root — the anchor of
// the legacy bare relative paths, which must always stay enabled.
func isPrimary(id int, registered []StorageRootModel) bool {
	return len(registered) > 0 && registered[0].ID == id
}

func (s *Service) UpdateRoot(id int, request UpdateStorageRootDto) (StorageRootDto, error) {
	registered, err := s.Repository.GetAll()
	if err != nil {
		return StorageRootDto{}, err
	}

	current, found, err := s.Repository.GetByID(id)
	if err != nil {
		return StorageRootDto{}, err
	}
	if !found {
		return StorageRootDto{}, ErrRootNotFound
	}

	label, err := validateRootLabel(request.Label, current.Label, registered, id)
	if err != nil {
		return StorageRootDto{}, err
	}

	enabled := current.Enabled
	if request.Enabled != nil {
		enabled = *request.Enabled
	}
	if !enabled && isPrimary(id, registered) {
		return StorageRootDto{}, ErrPrimaryRootImmutable
	}

	var updated StorageRootModel
	err = s.withTransaction(func(tx *sql.Tx) error {
		var updateErr error
		updated, updateErr = s.Repository.Update(tx, StorageRootModel{
			ID:      id,
			Label:   label,
			Enabled: enabled,
		})
		return updateErr
	})
	if err != nil {
		return StorageRootDto{}, err
	}

	if reloadErr := s.ReloadRegistry(); reloadErr != nil {
		applog.ErrorWithStack("storageroots: registry reload after update failed", reloadErr)
	}

	updatedDto := updated.ToDto()
	isReenabled := !current.Enabled && updated.Enabled
	if isReenabled {
		updatedDto.IndexingJobID = s.triggerIndexing(updated)
	}

	return updatedDto, nil
}

// SetIndexLauncher sets the launcher that indexes a new or re-enabled root as
// a tracked reindex job.
func (s *Service) SetIndexLauncher(launcher IndexLauncher) {
	s.indexLauncher = launcher
}

func (s *Service) triggerIndexing(root StorageRootModel) *int {
	if s.indexLauncher != nil {
		jobID, _, err := s.indexLauncher.LaunchReindex(reindexkey.ForRoot(root.ID), []string{root.Path})
		if err == nil {
			return &jobID
		}
		applog.ErrorWithStack("storageroots: launch root indexing failed, falling back to a scan task", err, "root_id", root.ID)
	}
	if s.IndexTrigger != nil {
		s.IndexTrigger.ScanDirTask(root.Path)
	}
	return nil
}

func (s *Service) DeleteRoot(id int) error {
	registered, err := s.Repository.GetAll()
	if err != nil {
		return err
	}
	if isPrimary(id, registered) {
		return ErrPrimaryRootImmutable
	}

	removedRoot, found, err := s.Repository.GetByID(id)
	if err != nil {
		return err
	}
	if !found {
		return ErrRootNotFound
	}
	if err := s.IndexRemover.RemoveSubtreeFromIndex(removedRoot.Path); err != nil {
		return fmt.Errorf("remove root items from index: %w", err)
	}

	err = s.withTransaction(func(tx *sql.Tx) error {
		return s.Repository.Delete(tx, id)
	})
	if err != nil {
		return err
	}

	if reloadErr := s.ReloadRegistry(); reloadErr != nil {
		applog.ErrorWithStack("storageroots: registry reload after delete failed", reloadErr)
	}

	return nil
}

func (s *Service) findRoot(id int) (StorageRootModel, error) {
	model, found, err := s.Repository.GetByID(id)
	if err != nil {
		return StorageRootModel{}, err
	}
	if !found {
		return StorageRootModel{}, ErrRootNotFound
	}
	return model, nil
}

func (s *Service) GetRootSituation(id int) (StorageRootSituationDto, error) {
	model, err := s.findRoot(id)
	if err != nil {
		return StorageRootSituationDto{}, err
	}
	if !model.Enabled {
		return StorageRootSituationDto{Situation: StorageRootSituationDisabled}, nil
	}
	if !s.isRootAvailable(model.Path) {
		return StorageRootSituationDto{Situation: StorageRootSituationUnavailable}, nil
	}
	return StorageRootSituationDto{Situation: StorageRootSituationActive}, nil
}

func (s *Service) GetRootIndexedItems(id int) (StorageRootIndexedItemsDto, error) {
	model, err := s.findRoot(id)
	if err != nil {
		return StorageRootIndexedItemsDto{}, err
	}
	return s.Repository.CountIndexedItems(model.Path)
}

func (s *Service) GetRootVolumeSpace(id int) (StorageRootVolumeSpaceDto, error) {
	model, err := s.findRoot(id)
	if err != nil {
		return StorageRootVolumeSpaceDto{}, err
	}
	if !s.isRootAvailable(model.Path) {
		return StorageRootVolumeSpaceDto{}, ErrRootUnavailable
	}

	usage, err := s.readVolumeUsage(model.Path)
	if err != nil {
		applog.ErrorWithStack("storageroots: read volume usage failed", err, "root_id", id)
		return StorageRootVolumeSpaceDto{}, ErrRootUnavailable
	}
	return StorageRootVolumeSpaceDto{
		TotalBytes:     usage.TotalBytes,
		AvailableBytes: usage.AvailableBytes,
		UsedBytes:      usage.TotalBytes - usage.AvailableBytes,
	}, nil
}
