package libraries

import (
	"database/sql"
	"errors"
	"nas-go/api/internal/config"
	"nas-go/api/internal/roots"
	"nas-go/api/pkg/database"
	"os"
	"path/filepath"
	"testing"
)

type serviceRepositoryMock struct {
	db      *database.DbContext
	models  map[LibraryCategory]LibraryModel
	upserts int
}

func newServiceRepositoryMock() *serviceRepositoryMock {
	return &serviceRepositoryMock{
		db:     database.NewDbContext(nil),
		models: make(map[LibraryCategory]LibraryModel),
	}
}

func (m *serviceRepositoryMock) GetDbContext() *database.DbContext {
	return m.db
}

func (m *serviceRepositoryMock) GetAll() ([]LibraryModel, error) {
	result := make([]LibraryModel, 0, len(m.models))
	for _, category := range AllCategories {
		if model, ok := m.models[category]; ok {
			result = append(result, model)
		}
	}
	return result, nil
}

func (m *serviceRepositoryMock) GetByCategory(category LibraryCategory) (LibraryModel, error) {
	model, ok := m.models[category]
	if !ok {
		return LibraryModel{}, sql.ErrNoRows
	}
	return model, nil
}

func (m *serviceRepositoryMock) Upsert(tx *sql.Tx, model LibraryModel) (LibraryModel, error) {
	m.upserts++
	m.models[model.Category] = model
	return model, nil
}

func TestServiceGetLibrariesOnlyReadsSavedLibraries(t *testing.T) {
	root := t.TempDir()
	originalEntryPoint := config.AppConfig.EntryPoint
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = originalEntryPoint
	})
	config.AppConfig.EntryPoint = root

	repository := newServiceRepositoryMock()
	repository.models[LibraryCategoryImages] = LibraryModel{Category: LibraryCategoryImages, Path: filepath.Join(root, "Fotos")}
	service := NewService(repository)

	libraries, err := service.GetLibraries()
	if err != nil {
		t.Fatalf("GetLibraries returned error: %v", err)
	}
	if len(libraries) != 1 || libraries[0].Category != string(LibraryCategoryImages) {
		t.Fatalf("expected only the saved library, got %+v", libraries)
	}
	if repository.upserts != 0 {
		t.Fatalf("GetLibraries must not write, got %d upserts", repository.upserts)
	}
	entries, _ := os.ReadDir(root)
	if len(entries) != 0 {
		t.Fatalf("GetLibraries must not create folders, found %d entries", len(entries))
	}
}

func TestServiceResolveLibrariesKeepsSavedPathOfOfflineVolume(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "Imagens"), 0755); err != nil {
		t.Fatalf("failed to create images folder: %v", err)
	}
	originalEntryPoint := config.AppConfig.EntryPoint
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = originalEntryPoint
	})
	config.AppConfig.EntryPoint = root

	offlinePath := filepath.Join(t.TempDir(), "unplugged", "Fotos")
	repository := newServiceRepositoryMock()
	repository.models[LibraryCategoryImages] = LibraryModel{Category: LibraryCategoryImages, Path: offlinePath}
	service := NewService(repository)

	if err := service.ResolveLibraries(); err != nil {
		t.Fatalf("ResolveLibraries returned error: %v", err)
	}
	if repository.models[LibraryCategoryImages].Path != offlinePath {
		t.Fatalf("a saved library on an offline volume must not be re-pointed, got %q", repository.models[LibraryCategoryImages].Path)
	}
}

func TestServiceGetLibraryByCategoryInvalid(t *testing.T) {
	service := NewService(newServiceRepositoryMock())
	_, err := service.GetLibraryByCategory("invalid")
	if !errors.Is(err, ErrInvalidCategory) {
		t.Fatalf("expected invalid category error, got %v", err)
	}
}

func TestServiceGetLibraryByCategoryValid(t *testing.T) {
	repository := newServiceRepositoryMock()
	repository.models[LibraryCategoryImages] = LibraryModel{
		Category: LibraryCategoryImages,
		Path:     "/data/Imagens",
	}

	service := NewService(repository)
	library, err := service.GetLibraryByCategory(LibraryCategoryImages)
	if err != nil {
		t.Fatalf("GetLibraryByCategory returned error: %v", err)
	}
	if library.Path != "/data/Imagens" {
		t.Fatalf("expected /data/Imagens, got %s", library.Path)
	}
}

func TestServiceGetLibraryByCategoryResolvesMissing(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "Imagens"), 0755); err != nil {
		t.Fatalf("failed to create folder: %v", err)
	}

	originalEntryPoint := config.AppConfig.EntryPoint
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = originalEntryPoint
	})
	config.AppConfig.EntryPoint = root

	repository := newServiceRepositoryMock()
	service := NewService(repository)

	library, err := service.GetLibraryByCategory(LibraryCategoryImages)
	if err != nil {
		t.Fatalf("GetLibraryByCategory returned error: %v", err)
	}
	if library.Path != filepath.Join(root, "Imagens") {
		t.Fatalf("expected resolved path, got %s", library.Path)
	}
}

func TestServiceUpdateLibraryValid(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "Imagens")
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatalf("failed to create target folder: %v", err)
	}

	originalEntryPoint := config.AppConfig.EntryPoint
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = originalEntryPoint
	})
	config.AppConfig.EntryPoint = root

	repository := newServiceRepositoryMock()
	service := NewService(repository)

	library, err := service.UpdateLibrary(LibraryCategoryImages, UpdateLibraryDto{Path: target})
	if err != nil {
		t.Fatalf("UpdateLibrary returned error: %v", err)
	}
	if library.Path != target {
		t.Fatalf("expected updated path %s, got %s", target, library.Path)
	}
}

func TestServiceUpdateLibraryOutsideEveryRoot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()

	originalEntryPoint := config.AppConfig.EntryPoint
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = originalEntryPoint
	})
	config.AppConfig.EntryPoint = root

	service := NewService(newServiceRepositoryMock())
	_, err := service.UpdateLibrary(LibraryCategoryImages, UpdateLibraryDto{Path: outside})
	if !errors.Is(err, ErrPathOutsideRoots) {
		t.Fatalf("expected ErrPathOutsideRoots, got %v", err)
	}
}

func TestServiceUpdateLibraryPathNotExists(t *testing.T) {
	root := t.TempDir()
	missing := filepath.Join(root, "missing")

	originalEntryPoint := config.AppConfig.EntryPoint
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = originalEntryPoint
	})
	config.AppConfig.EntryPoint = root

	service := NewService(newServiceRepositoryMock())
	_, err := service.UpdateLibrary(LibraryCategoryImages, UpdateLibraryDto{Path: missing})
	if !errors.Is(err, ErrPathNotExists) {
		t.Fatalf("expected ErrPathNotExists, got %v", err)
	}
}

func TestServiceResolveLibraries(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "Imagens"), 0755); err != nil {
		t.Fatalf("failed to create images folder: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "Videos"), 0755); err != nil {
		t.Fatalf("failed to create videos folder: %v", err)
	}

	originalEntryPoint := config.AppConfig.EntryPoint
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = originalEntryPoint
	})
	config.AppConfig.EntryPoint = root

	repository := newServiceRepositoryMock()
	service := NewService(repository)

	if err := service.ResolveLibraries(); err != nil {
		t.Fatalf("ResolveLibraries returned error: %v", err)
	}
	if len(repository.models) != 4 {
		t.Fatalf("expected 4 resolved libraries, got %d", len(repository.models))
	}
}

func TestServiceResolveLibrariesWithoutEntryPoint(t *testing.T) {
	originalEntryPoint := config.AppConfig.EntryPoint
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = originalEntryPoint
	})
	config.AppConfig.EntryPoint = ""

	service := NewService(newServiceRepositoryMock())
	if err := service.ResolveLibraries(); err == nil {
		t.Fatalf("expected error when entry point is missing")
	}
}

func TestValidatePathInsideEnabledRootAcceptsAnyEnabledRoot(t *testing.T) {
	primaryRoot := t.TempDir()
	mediaRoot := t.TempDir()
	disabledRoot := t.TempDir()
	roots.Set([]roots.Root{
		{ID: 1, Path: primaryRoot, Label: "Principal", Enabled: true},
		{ID: 2, Path: mediaRoot, Label: "Midia", Enabled: true},
		{ID: 3, Path: disabledRoot, Label: "Antigo", Enabled: false},
	})
	t.Cleanup(roots.Reset)

	for _, acceptedPath := range []string{filepath.Join(primaryRoot, "Imagens"), filepath.Join(mediaRoot, "Filmes"), mediaRoot} {
		if err := validatePathInsideEnabledRoot(acceptedPath); err != nil {
			t.Fatalf("%s must be accepted, got %v", acceptedPath, err)
		}
	}
	for _, refusedPath := range []string{filepath.Join(disabledRoot, "Musicas"), t.TempDir()} {
		if err := validatePathInsideEnabledRoot(refusedPath); !errors.Is(err, ErrPathOutsideRoots) {
			t.Fatalf("%s must be refused, got %v", refusedPath, err)
		}
	}
}

func TestServiceCheckLibraryPath(t *testing.T) {
	root := t.TempDir()
	usableFolder := filepath.Join(root, "Imagens")
	if err := os.MkdirAll(usableFolder, 0755); err != nil {
		t.Fatalf("failed to create folder: %v", err)
	}
	regularFile := filepath.Join(root, "arquivo.txt")
	if err := os.WriteFile(regularFile, []byte("x"), 0644); err != nil {
		t.Fatalf("failed to create file: %v", err)
	}

	originalEntryPoint := config.AppConfig.EntryPoint
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = originalEntryPoint
	})
	config.AppConfig.EntryPoint = root

	cases := map[string]struct {
		category      LibraryCategory
		path          string
		expectedError error
	}{
		"usable folder":    {LibraryCategoryImages, usableFolder, nil},
		"outside roots":    {LibraryCategoryImages, t.TempDir(), ErrPathOutsideRoots},
		"missing folder":   {LibraryCategoryImages, filepath.Join(root, "missing"), ErrPathNotExists},
		"file not folder":  {LibraryCategoryImages, regularFile, ErrPathNotExists},
		"invalid category": {LibraryCategory("unknown"), usableFolder, ErrInvalidCategory},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			repository := newServiceRepositoryMock()
			service := NewService(repository)

			err := service.CheckLibraryPath(testCase.category, testCase.path)

			if !errors.Is(err, testCase.expectedError) {
				t.Fatalf("expected %v, got %v", testCase.expectedError, err)
			}
			if repository.upserts != 0 {
				t.Fatalf("check must not persist, got %d upserts", repository.upserts)
			}
		})
	}
}
