package files

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
)

func uploadInChunksWithChecksum(t *testing.T, router *gin.Engine, fileName string, declaredChecksum string, chunks []string) string {
	t.Helper()
	totalSize := 0
	for _, chunk := range chunks {
		totalSize += len(chunk)
	}
	initRequest := `{"file_name":"` + fileName + `","size":` + strconv.Itoa(totalSize) + `,"checksum":"` + declaredChecksum + `"}`
	uploadID := decodeInitResponse(t, postInitUpload(router, initRequest)).UploadID
	offset := 0
	for _, chunk := range chunks {
		if recorder := postChunk(t, router, uploadID, strconv.Itoa(offset), chunk); recorder.Code != http.StatusOK {
			t.Fatalf("chunk at %d failed: %d %s", offset, recorder.Code, recorder.Body.String())
		}
		offset += len(chunk)
		session, err := loadUploadSession(uploadID)
		if err != nil {
			t.Fatalf("load session: %v", err)
		}
		if session.ChecksumStateSize != int64(offset) || len(session.ChecksumState) == 0 {
			t.Fatalf("after %d bytes the checksum progress covers %d bytes", offset, session.ChecksumStateSize)
		}
	}
	return uploadID
}

func overwritePartialKeepingSize(t *testing.T, uploadID string) {
	t.Helper()
	partialPath := uploadSessionPartialPath(uploadID)
	info, err := os.Stat(partialPath)
	if err != nil {
		t.Fatalf("stat partial: %v", err)
	}
	if err := os.WriteFile(partialPath, make([]byte, info.Size()), 0644); err != nil {
		t.Fatalf("overwrite partial: %v", err)
	}
}

func TestCompleteUsesTheChecksumAccumulatedWhileTheChunksArrived(t *testing.T) {
	environment := newUploadTestEnvironment(t, nil)
	router := newCompleteRouter(environment.service)
	chunks := []string{"primeira parte, ", "segunda parte, ", "fim"}
	uploadID := uploadInChunksWithChecksum(t, router, "partes.txt", sha256HexOf("primeira parte, segunda parte, fim"), chunks)
	overwritePartialKeepingSize(t, uploadID)

	recorder := postComplete(router, completeBody(uploadID))

	if recorder.Code != http.StatusCreated {
		t.Fatalf("complete must trust the accumulated checksum instead of rereading the file, got %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestCompleteRefusesWhenTheAccumulatedChecksumDiffersFromTheDeclaredOne(t *testing.T) {
	environment := newUploadTestEnvironment(t, nil)
	router := newCompleteRouter(environment.service)
	uploadID := uploadInChunksWithChecksum(t, router, "errado.txt", sha256HexOf("outro conteudo"), []string{"conteudo ", "real"})

	recorder := postComplete(router, completeBody(uploadID))

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for a diverging checksum, got %d %s", recorder.Code, recorder.Body.String())
	}
	requireSessionDiscarded(t, uploadID)
	requireNothingPublished(t, environment.entryPoint)
}

func TestCompleteRereadsTheFileWhenTheSessionHasNoChecksumProgress(t *testing.T) {
	environment := newUploadTestEnvironment(t, nil)
	router := newCompleteRouter(environment.service)
	content := "sessao aberta antes da versao com progresso"
	uploadID := uploadInChunksWithChecksum(t, router, "antiga.txt", sha256HexOf(content), []string{content})
	session, _ := loadUploadSession(uploadID)
	session.forgetChecksumHasher()
	if err := saveUploadSession(session); err != nil {
		t.Fatalf("save session: %v", err)
	}

	recorder := postComplete(router, completeBody(uploadID))

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected the file reread to confirm the checksum, got %d %s", recorder.Code, recorder.Body.String())
	}
	requireFileContent(t, filepath.Join(environment.entryPoint, "antiga.txt"), content)
}

func TestChunksOfASessionWithoutProgressStopTrackingAndCompleteRereads(t *testing.T) {
	environment := newUploadTestEnvironment(t, nil)
	router := newCompleteRouter(environment.service)
	initRequest := `{"file_name":"meio.txt","size":10,"checksum":"` + sha256HexOf("abcdefghij") + `"}`
	uploadID := decodeInitResponse(t, postInitUpload(router, initRequest)).UploadID
	postChunk(t, router, uploadID, "0", "abcde")
	session, _ := loadUploadSession(uploadID)
	session.forgetChecksumHasher()
	if err := saveUploadSession(session); err != nil {
		t.Fatalf("save session: %v", err)
	}

	postChunk(t, router, uploadID, "5", "fghij")
	resumedSession, _ := loadUploadSession(uploadID)
	if len(resumedSession.ChecksumState) != 0 || resumedSession.ChecksumStateSize != 0 {
		t.Fatalf("a chunk that cannot resume the progress must drop it, got %d bytes covered", resumedSession.ChecksumStateSize)
	}

	if recorder := postComplete(router, completeBody(uploadID)); recorder.Code != http.StatusCreated {
		t.Fatalf("expected complete to reread and accept, got %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestChunksWithoutDeclaredChecksumKeepNoProgress(t *testing.T) {
	environment := newUploadTestEnvironment(t, nil)
	router := newCompleteRouter(environment.service)
	uploadID := uploadAllChunks(t, router, initBody("sem.txt", "sem checksum", ""), "sem checksum")

	session, err := loadUploadSession(uploadID)
	if err != nil || len(session.ChecksumState) != 0 {
		t.Fatalf("no checksum progress is expected without a declared checksum: %v %d", err, len(session.ChecksumState))
	}
}
