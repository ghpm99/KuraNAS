package watchfolders

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"nas-go/api/internal/storagepath"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/i18n"
	"os"
	"strings"
	"time"
)

type Service struct {
	Repository    RepositoryInterface
	areasProvider storagepath.AreasProvider
}

func NewService(repository RepositoryInterface) *Service {
	return &Service{Repository: repository}
}

// SetAreasProvider sets the source of storage areas (roots, cold tier, backup
// destination) a watch folder must stay out of.
func (s *Service) SetAreasProvider(provider storagepath.AreasProvider) {
	s.areasProvider = provider
}

func (s *Service) withTransaction(fn func(tx *sql.Tx) error) error {
	return database.ExecOptionalTx(s.Repository.GetDbContext(), fn)
}

func (s *Service) GetWatchFolders() ([]WatchFolderDto, error) {
	models, err := s.Repository.GetAll()
	if err != nil {
		return nil, fmt.Errorf("GetWatchFolders: %w", err)
	}

	dtos := make([]WatchFolderDto, 0, len(models))
	for _, model := range models {
		dtos = append(dtos, toWatchFolderDto(model))
	}
	return dtos, nil
}

func (s *Service) CreateWatchFolder(dto CreateWatchFolderDto) (WatchFolderDto, error) {
	cleanPath, err := s.validateWatchFolderPath(dto.Path, 0)
	if err != nil {
		return WatchFolderDto{}, err
	}

	model := WatchFolderModel{
		Path:    cleanPath,
		Label:   strings.TrimSpace(dto.Label),
		Enabled: true,
	}

	var created WatchFolderModel
	err = s.withTransaction(func(tx *sql.Tx) error {
		var createErr error
		created, createErr = s.Repository.Create(tx, model)
		return createErr
	})
	if err != nil {
		return WatchFolderDto{}, fmt.Errorf("CreateWatchFolder: %w", err)
	}

	log.Println(i18n.Translate("WATCH_FOLDER_CREATED", created.Path))
	return toWatchFolderDto(created), nil
}

func (s *Service) UpdateWatchFolder(id int, dto UpdateWatchFolderDto) (WatchFolderDto, error) {
	if id <= 0 {
		return WatchFolderDto{}, ErrInvalidWatchFolderID
	}

	existing, err := s.Repository.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return WatchFolderDto{}, ErrWatchFolderNotFound
		}
		return WatchFolderDto{}, fmt.Errorf("UpdateWatchFolder get by id: %w", err)
	}

	updated := existing
	if dto.Path != nil {
		cleanPath, validationErr := s.validateWatchFolderPath(*dto.Path, id)
		if validationErr != nil {
			return WatchFolderDto{}, validationErr
		}
		updated.Path = cleanPath
	}
	if dto.Label != nil {
		updated.Label = strings.TrimSpace(*dto.Label)
	}
	if dto.Enabled != nil {
		updated.Enabled = *dto.Enabled
	}

	var result WatchFolderModel
	err = s.withTransaction(func(tx *sql.Tx) error {
		var updateErr error
		result, updateErr = s.Repository.Update(tx, updated)
		return updateErr
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return WatchFolderDto{}, ErrWatchFolderNotFound
		}
		return WatchFolderDto{}, fmt.Errorf("UpdateWatchFolder: %w", err)
	}

	log.Println(i18n.Translate("WATCH_FOLDER_UPDATED", result.Path))
	return toWatchFolderDto(result), nil
}

func (s *Service) DeleteWatchFolder(id int) error {
	if id <= 0 {
		return ErrInvalidWatchFolderID
	}

	existing, err := s.Repository.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWatchFolderNotFound
		}
		return fmt.Errorf("DeleteWatchFolder get by id: %w", err)
	}

	err = s.withTransaction(func(tx *sql.Tx) error {
		return s.Repository.Delete(tx, id)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWatchFolderNotFound
		}
		return fmt.Errorf("DeleteWatchFolder: %w", err)
	}

	log.Println(i18n.Translate("WATCH_FOLDER_DELETED", existing.Path))
	return nil
}

func (s *Service) GetEnabledWatchFolders() ([]WatchFolderModel, error) {
	models, err := s.Repository.GetAll()
	if err != nil {
		return nil, fmt.Errorf("GetEnabledWatchFolders: %w", err)
	}

	enabled := make([]WatchFolderModel, 0, len(models))
	for _, model := range models {
		if model.Enabled {
			enabled = append(enabled, model)
		}
	}
	return enabled, nil
}

func (s *Service) UpdateWatchFolderLastScan(id int, lastScanAt time.Time) error {
	if id <= 0 {
		return ErrInvalidWatchFolderID
	}

	err := s.withTransaction(func(tx *sql.Tx) error {
		return s.Repository.UpdateLastScan(tx, id, lastScanAt)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWatchFolderNotFound
		}
		return fmt.Errorf("UpdateWatchFolderLastScan: %w", err)
	}

	return nil
}

func (s *Service) validateWatchFolderPath(candidatePath string, ignoreID int) (string, error) {
	cleanPath, err := storagepath.CheckFolder(candidatePath)
	if err != nil {
		return "", err
	}
	if err := storagepath.CheckNoOverlap(cleanPath, s.areasProvider, storagepath.AreaWatchFolder); err != nil {
		return "", err
	}
	if err := s.checkNoOtherWatchFolderOverlap(cleanPath, ignoreID); err != nil {
		return "", err
	}
	return cleanPath, nil
}

func (s *Service) checkNoOtherWatchFolderOverlap(cleanPath string, ignoreID int) error {
	registered, err := s.Repository.GetAll()
	if err != nil {
		return fmt.Errorf("validateWatchFolderPath get all: %w", err)
	}
	for _, other := range registered {
		if other.ID == ignoreID {
			continue
		}
		if storagepath.IsSamePath(cleanPath, other.Path) {
			return ErrPathAlreadyWatched
		}
		otherArea := []storagepath.Area{{Kind: storagepath.AreaWatchFolder, Path: other.Path}}
		if _, overlaps := storagepath.FindOverlap(cleanPath, otherArea); overlaps {
			return ErrPathOverlapsWatchFolder
		}
	}
	return nil
}

func (s *Service) AddWatchFolderImportedFiles(id int, importedFiles int) error {
	if importedFiles <= 0 {
		return nil
	}
	if id <= 0 {
		return ErrInvalidWatchFolderID
	}

	err := s.withTransaction(func(tx *sql.Tx) error {
		return s.Repository.AddImportedCount(tx, id, importedFiles)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWatchFolderNotFound
		}
		return fmt.Errorf("AddWatchFolderImportedFiles: %w", err)
	}
	return nil
}

func toWatchFolderDto(model WatchFolderModel) WatchFolderDto {
	dto := model.ToDto()
	dto.Situation = situationOf(model)
	return dto
}

func situationOf(model WatchFolderModel) WatchFolderSituation {
	if !model.Enabled {
		return WatchFolderSituationPaused
	}
	info, err := os.Stat(model.Path)
	if err != nil || !info.IsDir() {
		return WatchFolderSituationUnavailable
	}
	return WatchFolderSituationActive
}
