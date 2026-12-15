package files

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
)

func insertSizedRow(t *testing.T, repo *Repository, name string, path string, parentPath string, fileType FileType, size int64) int {
	t.Helper()
	var createdID int
	err := repo.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		created, createErr := repo.CreateFile(tx, FileModel{
			Name:       name,
			Path:       path,
			ParentPath: parentPath,
			Format:     ".txt",
			Size:       size,
			UpdatedAt:  time.Now(),
			CreatedAt:  time.Now(),
			Type:       fileType,
		})
		createdID = created.ID
		return createErr
	})
	if err != nil {
		t.Fatalf("insert %q: %v", path, err)
	}
	return createdID
}

func TestPostgres_DownloadZipSummaryCountsSelectedFilesAndFolderDescendantsOnce(t *testing.T) {
	repo := NewRepository(testutil.NewPostgresDB(t, "kuranas_files_it"))
	truncateHomeFile(t, repo)
	service := &Service{Repository: repo}
	looseID := insertSizedRow(t, repo, "solto.txt", "/srv/solto.txt", "/srv", File, 100)
	folderID := insertSizedRow(t, repo, "docs", "/srv/docs", "/srv", Directory, 0)
	insideID := insertSizedRow(t, repo, "a.txt", "/srv/docs/a.txt", "/srv/docs", File, 10)
	insertSizedRow(t, repo, "sub", "/srv/docs/sub", "/srv/docs", Directory, 0)
	insertSizedRow(t, repo, "b.txt", "/srv/docs/sub/b.txt", "/srv/docs/sub", File, 20)
	insertSizedRow(t, repo, "apagado.txt", "/srv/docs/apagado.txt", "/srv/docs", File, 999)
	softDeleteRow(t, repo, "/srv/docs/apagado.txt")
	insertSizedRow(t, repo, "vizinho.txt", "/srv/docs2/vizinho.txt", "/srv/docs2", File, 5000)

	summary, err := service.GetDownloadZipSummary([]int{looseID, folderID, insideID})

	if err != nil {
		t.Fatalf("GetDownloadZipSummary: %v", err)
	}
	if summary.FileCount != 3 || summary.TotalSizeBytes != 130 {
		t.Fatalf("expected 3 files and 130 bytes (loose + a.txt once + sub/b.txt), got %+v", summary)
	}
}

func TestPostgres_DownloadZipSummaryRefusesUnknownOrDeletedIds(t *testing.T) {
	repo := NewRepository(testutil.NewPostgresDB(t, "kuranas_files_it"))
	truncateHomeFile(t, repo)
	service := &Service{Repository: repo}
	looseID := insertSizedRow(t, repo, "solto.txt", "/srv/solto.txt", "/srv", File, 100)
	deletedID := insertSizedRow(t, repo, "apagado.txt", "/srv/apagado.txt", "/srv", File, 50)
	softDeleteRow(t, repo, "/srv/apagado.txt")

	for _, selection := range [][]int{{looseID, deletedID}, {looseID, 987654}} {
		if _, err := service.GetDownloadZipSummary(selection); err != sql.ErrNoRows {
			t.Fatalf("selection %v: expected sql.ErrNoRows, got %v", selection, err)
		}
	}
}
