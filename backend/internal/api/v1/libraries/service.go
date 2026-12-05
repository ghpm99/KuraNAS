package libraries

import (
	"database/sql"
	"errors"
	"fmt"
	"nas-go/api/internal/config"
	"nas-go/api/internal/roots"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/database"
	"os"
	"path/filepath"
	"strings"
)

type Service struct {
	Repository RepositoryInterface
}

func NewService(repository RepositoryInterface) ServiceInterface {
	return &Service{Repository: repository}
}

func (s *Service) withTransaction(fn func(tx *sql.Tx) error) error {
	return database.ExecOptionalTx(s.Repository.GetDbContext(), fn)
}

func (s *Service) GetLibraries() ([]LibraryDto, error) {
	models, err := s.Repository.GetAll()
	if err != nil {
		return nil, fmt.Errorf("GetLibraries: %w", err)
	}

	modelByCategory := make(map[LibraryCategory]LibraryModel, len(models))
	for _, model := range models {
		modelByCategory[model.Category] = model
	}

	dtos := make([]LibraryDto, 0, len(AllCategories))
	for _, category := range AllCategories {
		model, exists := modelByCategory[category]
		if !exists {
			continue
		}
		dtos = append(dtos, model.ToDto())
	}

	return dtos, nil
}

func (s *Service) GetLibraryByCategory(category LibraryCategory) (LibraryDto, error) {
	if !category.IsValid() {
		return LibraryDto{}, ErrInvalidCategory
	}

	model, err := s.Repository.GetByCategory(category)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			entryPoint := filepath.Clean(config.AppConfig.EntryPoint)
			resolvedPath := resolveLibraryPath(entryPoint, category)
			resolveErr := s.withTransaction(func(tx *sql.Tx) error {
				var upsertErr error
				model, upsertErr = s.Repository.Upsert(tx, LibraryModel{
					Category: category,
					Path:     resolvedPath,
				})
				return upsertErr
			})
			if resolveErr != nil {
				return LibraryDto{}, fmt.Errorf("GetLibraryByCategory upsert resolve: %w", resolveErr)
			}
			return model.ToDto(), nil
		}
		return LibraryDto{}, fmt.Errorf("GetLibraryByCategory: %w", err)
	}

	return model.ToDto(), nil
}

func (s *Service) UpdateLibrary(category LibraryCategory, dto UpdateLibraryDto) (LibraryDto, error) {
	if !category.IsValid() {
		return LibraryDto{}, ErrInvalidCategory
	}

	cleanPath, err := validateLibraryPath(dto.Path)
	if err != nil {
		return LibraryDto{}, err
	}

	var result LibraryModel
	err = s.withTransaction(func(tx *sql.Tx) error {
		var upsertErr error
		result, upsertErr = s.Repository.Upsert(tx, LibraryModel{
			Category: category,
			Path:     cleanPath,
		})
		return upsertErr
	})

	if err != nil {
		return LibraryDto{}, fmt.Errorf("UpdateLibrary: %w", err)
	}

	applog.Info("library updated", "category", string(category), "path", cleanPath)
	return result.ToDto(), nil
}

func (s *Service) CheckLibraryPath(category LibraryCategory, path string) error {
	if !category.IsValid() {
		return ErrInvalidCategory
	}

	_, err := validateLibraryPath(path)
	return err
}

func (s *Service) ResolveLibraries() error {
	if strings.TrimSpace(config.AppConfig.EntryPoint) == "" {
		return fmt.Errorf("ResolveLibraries: ENTRY_POINT is not configured")
	}

	entryPoint := filepath.Clean(config.AppConfig.EntryPoint)
	if entryPoint == "" || entryPoint == "." {
		return fmt.Errorf("ResolveLibraries: ENTRY_POINT is not configured")
	}

	for _, category := range AllCategories {
		if err := s.resolveCategory(entryPoint, category); err != nil {
			applog.ErrorWithStack("resolve library failed", err, "category", string(category))
		}
	}

	return nil
}

func (s *Service) resolveCategory(entryPoint string, category LibraryCategory) error {
	existing, err := s.Repository.GetByCategory(category)
	if err == nil && existing.Path != "" {
		applog.Info("library resolved", "category", string(category), "path", existing.Path)
		return nil
	}

	resolvedPath := resolveLibraryPath(entryPoint, category)

	return s.withTransaction(func(tx *sql.Tx) error {
		result, upsertErr := s.Repository.Upsert(tx, LibraryModel{
			Category: category,
			Path:     resolvedPath,
		})
		if upsertErr != nil {
			return upsertErr
		}
		applog.Info("library resolved", "category", string(category), "path", result.Path)
		return nil
	})
}

func validatePathInsideEnabledRoot(path string) error {
	if _, isInsideRoot := roots.OwnerOf(path); !isInsideRoot {
		return ErrPathOutsideRoots
	}
	return nil
}

func validateLibraryPath(path string) (string, error) {
	cleanPath := filepath.Clean(path)

	if err := validatePathInsideEnabledRoot(cleanPath); err != nil {
		return "", err
	}

	info, err := os.Stat(cleanPath)
	if os.IsNotExist(err) {
		return "", ErrPathNotExists
	}
	if err != nil {
		return "", fmt.Errorf("validateLibraryPath stat path: %w", err)
	}
	if !info.IsDir() {
		return "", ErrPathNotExists
	}

	return cleanPath, nil
}
