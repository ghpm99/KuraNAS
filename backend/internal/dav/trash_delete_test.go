package dav

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

type recordingTrashMover struct {
	movedPaths []string
	failWith   error
}

func (mover *recordingTrashMover) MoveToTrash(absolutePath string) error {
	mover.movedPaths = append(mover.movedPaths, absolutePath)
	return mover.failWith
}

func TestDeleteFileAndFolderGoToTrashMover(t *testing.T) {
	_, dataRoot, _ := setupDAV(t)
	mover := &recordingTrashMover{}
	handler := NewHandler(nil, mover)
	filePath := filepath.Join(dataRoot, "a.txt")
	folderPath := filepath.Join(dataRoot, "pasta")
	if err := os.WriteFile(filePath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(folderPath, 0o755); err != nil {
		t.Fatal(err)
	}

	fileResponse := doDAV(handler, http.MethodDelete, "/dav/Dados/a.txt", "", nil)
	folderResponse := doDAV(handler, http.MethodDelete, "/dav/Dados/pasta", "", nil)

	if fileResponse.Code != http.StatusNoContent || folderResponse.Code != http.StatusNoContent {
		t.Fatalf("expected 204 twice, got %d and %d", fileResponse.Code, folderResponse.Code)
	}
	if len(mover.movedPaths) != 2 || mover.movedPaths[0] != filePath || mover.movedPaths[1] != folderPath {
		t.Fatalf("unexpected moved paths %v", mover.movedPaths)
	}
	if _, err := os.Stat(filePath); err != nil {
		t.Fatalf("dav must not delete on its own: %v", err)
	}
}

func TestDeleteWithoutTrashMoverFailsClosed(t *testing.T) {
	_, dataRoot, _ := setupDAV(t)
	handler := NewHandler(nil, nil)
	filePath := filepath.Join(dataRoot, "a.txt")
	if err := os.WriteFile(filePath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	response := doDAV(handler, http.MethodDelete, "/dav/Dados/a.txt", "", nil)

	if response.Code < 400 {
		t.Fatalf("expected rejection, got %d", response.Code)
	}
	if _, err := os.Stat(filePath); err != nil {
		t.Fatalf("file must be intact: %v", err)
	}
}

func TestRemoveAllRejectsRootAndMissingEntries(t *testing.T) {
	setupDAV(t)
	mover := &recordingTrashMover{}
	filesystem := rootsFS{trashMover: mover}

	if err := filesystem.RemoveAll(t.Context(), "/Dados"); !os.IsPermission(err) {
		t.Fatalf("root entry: expected permission error, got %v", err)
	}
	if err := filesystem.RemoveAll(t.Context(), "/Dados/nao-existe"); !os.IsNotExist(err) {
		t.Fatalf("missing entry: expected not-exist, got %v", err)
	}
	if len(mover.movedPaths) != 0 {
		t.Fatalf("mover must not be called, got %v", mover.movedPaths)
	}
}

func TestRemoveAllPropagatesTrashMoverFailure(t *testing.T) {
	_, dataRoot, _ := setupDAV(t)
	failure := errors.New("trash unavailable")
	filesystem := rootsFS{trashMover: &recordingTrashMover{failWith: failure}}
	if err := os.WriteFile(filepath.Join(dataRoot, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := filesystem.RemoveAll(t.Context(), "/Dados/a.txt"); !errors.Is(err, failure) {
		t.Fatalf("expected mover failure, got %v", err)
	}
}

func TestContainedAbsolutePathRejectsEscape(t *testing.T) {
	if _, err := containedAbsolutePath("/srv/data", "/../etc"); err == nil {
		t.Fatalf("expected escape to be rejected")
	}
}
