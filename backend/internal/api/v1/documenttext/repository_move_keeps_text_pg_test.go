package documenttext

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"nas-go/api/internal/api/v1/files"
	"nas-go/api/internal/config"
	"nas-go/api/internal/roots"
	"nas-go/api/pkg/utils"
)

const movedDocumentSearchTerm = "zebrafish"

type movableDocumentFixture struct {
	filesService *files.Service
	documents    *Service
	repository   *Repository
	fileFolder   string
	documentID   int
	sourceTime   time.Time
}

func newMovableDocumentFixture(t *testing.T) *movableDocumentFixture {
	t.Helper()
	repository, documents, dbContext := newDocumentTextPostgres(t)

	primaryRoot := t.TempDir()
	previousEntryPoint := config.AppConfig.EntryPoint
	config.AppConfig.EntryPoint = primaryRoot
	t.Cleanup(func() { config.AppConfig.EntryPoint = previousEntryPoint })
	t.Cleanup(roots.Reset)
	roots.Set([]roots.Root{{ID: 1, Path: primaryRoot, Label: "Principal", Enabled: true}})

	filesRepository := files.NewRepository(dbContext)
	filesService := &files.Service{Repository: filesRepository, Tasks: make(chan utils.Task, 32)}

	documentPath := filepath.Join(primaryRoot, "relatorio.txt")
	if err := os.WriteFile(documentPath, []byte(movedDocumentSearchTerm), 0644); err != nil {
		t.Fatal(err)
	}
	sourceTime := time.Now().UTC().Add(-48 * time.Hour).Truncate(time.Second)
	if err := os.Chtimes(documentPath, sourceTime, sourceTime); err != nil {
		t.Fatal(err)
	}
	fixture := &movableDocumentFixture{
		filesService: filesService, documents: documents, repository: repository,
		fileFolder: primaryRoot, sourceTime: sourceTime,
	}
	fixture.documentID = insertFileRowAt(t, filesRepository, "relatorio.txt", documentPath, primaryRoot, files.File, ".txt", sourceTime)
	storeText(t, repository, fixture.documentID, "o "+movedDocumentSearchTerm+" nada no rio", sourceTime, "")
	return fixture
}

func insertFileRowAt(t *testing.T, repository *files.Repository, name string, path string, parentPath string, fileType files.FileType, format string, updatedAt time.Time) int {
	t.Helper()
	var fileID int
	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		created, createErr := repository.CreateFile(tx, files.FileModel{
			Name: name, Path: path, ParentPath: parentPath, Format: format, Size: 10,
			UpdatedAt: updatedAt, CreatedAt: updatedAt, Type: fileType,
		})
		fileID = created.ID
		return createErr
	})
	if err != nil {
		t.Fatalf("insert %q: %v", path, err)
	}
	return fileID
}

func (fixture *movableDocumentFixture) assertDocumentKeepsIndexedText(t *testing.T, movedPath string) {
	t.Helper()
	moved, err := fixture.filesService.GetFileById(fixture.documentID)
	if err != nil {
		t.Fatalf("file id %d must survive the operation: %v", fixture.documentID, err)
	}
	if moved.Path != movedPath {
		t.Fatalf("row path = %q, want %q", moved.Path, movedPath)
	}
	if !moved.UpdatedAt.Equal(fixture.sourceTime) {
		t.Fatalf("updated_at changed from %v to %v", fixture.sourceTime, moved.UpdatedAt)
	}

	movedInfo, err := os.Stat(movedPath)
	if err != nil {
		t.Fatal(err)
	}
	if !movedInfo.ModTime().Truncate(time.Second).Equal(fixture.sourceTime) {
		t.Fatalf("disk mtime %v differs from indexed updated_at %v: the scan would reindex", movedInfo.ModTime(), fixture.sourceTime)
	}

	listed, err := fixture.documents.ListDocuments(DocumentListParams{Sort: SortName, Order: OrderAscending, Page: 1, PageSize: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Items) != 1 || listed.Items[0].ID != fixture.documentID || listed.Items[0].IndexState != StateIndexed {
		t.Fatalf("listing after operation = %+v", listed.Items)
	}

	indexState, err := fixture.documents.GetIndexState(fixture.documentID)
	if err != nil || indexState.State != StateIndexed {
		t.Fatalf("index state = %+v err=%v", indexState, err)
	}

	text, err := fixture.documents.GetDocumentText(fixture.documentID)
	if err != nil || text.Text == "" {
		t.Fatalf("text = %+v err=%v", text, err)
	}

	found := searchPage(t, fixture.documents, DocumentSearchParams{Query: movedDocumentSearchTerm})
	if len(found) != 1 || found[0].FileID != fixture.documentID || found[0].Name != filepath.Base(movedPath) {
		t.Fatalf("search after operation = %+v", found)
	}
}

func TestRenameDocumentKeepsIndexedText_Postgres(t *testing.T) {
	fixture := newMovableDocumentFixture(t)

	renamedPath, err := fixture.filesService.RenameFile(fixture.documentID, "balanco.txt")
	if err != nil {
		t.Fatalf("RenameFile: %v", err)
	}

	fixture.assertDocumentKeepsIndexedText(t, renamedPath)
}

func TestMoveDocumentWithinRootKeepsIndexedText_Postgres(t *testing.T) {
	fixture := newMovableDocumentFixture(t)
	archiveFolder := filepath.Join(fixture.fileFolder, "arquivo")
	if err := os.Mkdir(archiveFolder, 0755); err != nil {
		t.Fatal(err)
	}
	archiveID := insertFileRowAt(t, files.NewRepository(fixture.repository.DbContext), "arquivo", archiveFolder, fixture.fileFolder, files.Directory, "", fixture.sourceTime)

	movedPath, err := fixture.filesService.MoveFile(fixture.documentID, &archiveID, "")
	if err != nil {
		t.Fatalf("MoveFile: %v", err)
	}

	fixture.assertDocumentKeepsIndexedText(t, movedPath)
}

func TestMoveDocumentAcrossRootsKeepsIndexedText_Postgres(t *testing.T) {
	fixture := newMovableDocumentFixture(t)
	secondRoot := t.TempDir()
	roots.Set([]roots.Root{
		{ID: 1, Path: fixture.fileFolder, Label: "Principal", Enabled: true},
		{ID: 2, Path: secondRoot, Label: "Midia", Enabled: true},
	})
	destinationID := insertFileRowAt(t, files.NewRepository(fixture.repository.DbContext), filepath.Base(secondRoot), secondRoot, filepath.Dir(secondRoot), files.Directory, "", fixture.sourceTime)

	movedPath, err := fixture.filesService.MoveFile(fixture.documentID, &destinationID, "")
	if err != nil {
		t.Fatalf("MoveFile across roots: %v", err)
	}

	fixture.assertDocumentKeepsIndexedText(t, movedPath)
}
