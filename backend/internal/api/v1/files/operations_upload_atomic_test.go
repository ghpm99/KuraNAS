package files

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"nas-go/api/pkg/i18n"
)

func requireNoUploadLeftovers(t *testing.T, directory string) {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}
	for _, entry := range entries {
		if IsUploadTemporaryFile(entry.Name()) {
			t.Fatalf("temporary upload file left behind: %s", entry.Name())
		}
	}
}

func TestUploadPublishesTheFileOnlyAfterItIsComplete(t *testing.T) {
	service, entryPoint := newUploadTestService(t, nil)

	result, err := uploadSingle(t, service, "novo.txt", "conteudo completo", UploadOptions{})

	if err != nil || result.Files[0].Status != UploadStatusUploaded {
		t.Fatalf("unexpected result %+v err=%v", result, err)
	}
	requireFileContent(t, filepath.Join(entryPoint, "novo.txt"), "conteudo completo")
	requireNoUploadLeftovers(t, entryPoint)
}

func TestUploadThatCannotBeWrittenLeavesNoPartialFileAndKeepsTheOriginalOnReplace(t *testing.T) {
	service, entryPoint := newUploadTestService(t, nil)
	destinationPath := filepath.Join(entryPoint, "contrato.pdf")
	writeExistingFile(t, destinationPath, "original intacto")
	blockedTemporaryPath := uploadTemporaryPathFor(destinationPath)
	if err := os.MkdirAll(filepath.Join(blockedTemporaryPath, "ocupado"), 0755); err != nil {
		t.Fatalf("block temporary path: %v", err)
	}

	result, err := uploadSingle(t, service, "contrato.pdf", "versao nova", UploadOptions{OnConflict: UploadConflictReplace})

	if err != nil {
		t.Fatalf("a per-file failure must not fail the request: %v", err)
	}
	if result.Files[0].Status != UploadStatusFailed || len(result.Uploaded) != 0 {
		t.Fatalf("expected the file to fail without being recorded, got %+v", result)
	}
	requireFileContent(t, destinationPath, "original intacto")
}

func TestUploadWithoutFreeSpaceAnswersInsufficientStorageAndWritesNothing(t *testing.T) {
	service, entryPoint := newUploadTestService(t, nil)
	service.AvailableBytesAt = func(string) (int64, error) { return 3, nil }

	_, err := uploadSingle(t, service, "grande.bin", "mais de tres bytes", UploadOptions{})

	var operationErr *FileOperationError
	if !errors.As(err, &operationErr) || operationErr.StatusCode != http.StatusInsufficientStorage || operationErr.MessageKey != "ERROR_UPLOAD_INSUFFICIENT_SPACE" {
		t.Fatalf("expected 507 ERROR_UPLOAD_INSUFFICIENT_SPACE, got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(entryPoint, "grande.bin")); !os.IsNotExist(statErr) {
		t.Fatalf("nothing may be written without space, stat err=%v", statErr)
	}
	requireNoUploadLeftovers(t, entryPoint)
}

func TestUploadWithoutFreeSpaceFailsPerFileWhenThePolicyContinuesTheBatch(t *testing.T) {
	service, entryPoint := newUploadTestService(t, nil)
	service.AvailableBytesAt = func(string) (int64, error) { return 3, nil }

	result, err := uploadSingle(t, service, "grande.bin", "mais de tres bytes", UploadOptions{OnConflict: UploadConflictRename})

	if err != nil {
		t.Fatalf("with a continuing policy the failure is per file: %v", err)
	}
	if result.Files[0].Status != UploadStatusFailed || result.Files[0].Error != i18n.GetMessage("ERROR_UPLOAD_INSUFFICIENT_SPACE") {
		t.Fatalf("expected a failed file with the space message, got %+v", result.Files[0])
	}
	if _, statErr := os.Stat(filepath.Join(entryPoint, "grande.bin")); !os.IsNotExist(statErr) {
		t.Fatalf("nothing may be written without space, stat err=%v", statErr)
	}
}
