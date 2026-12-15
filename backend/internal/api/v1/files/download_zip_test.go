package files

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

type failingListingDownloadStub struct {
	downloadServiceStub
	failingPrefix string
}

func (stub *failingListingDownloadStub) GetFilesByPathPrefix(prefix string, page int, pageSize int) (utils.PaginationResponse[FileDto], error) {
	if prefix == stub.failingPrefix {
		return utils.PaginationResponse[FileDto]{}, errors.New("listing exploded")
	}
	return stub.downloadServiceStub.GetFilesByPathPrefix(prefix, page, pageSize)
}

func newZipRouterFor(service ServiceInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(service, &filesRecentServiceMock{}, &filesLoggerMock{})
	router := gin.New()
	router.GET("/files/download-zip", handler.DownloadZipHandler)
	return router
}

func TestDownloadZipNameHasDateAndMinute(t *testing.T) {
	root := t.TempDir()
	loosePath := filepath.Join(root, "loose.txt")
	writeTestFile(t, loosePath, "loose")
	router := newDownloadRouter(&downloadServiceStub{filesById: map[int]FileDto{
		1: {ID: 1, Name: "loose.txt", Path: loosePath, Type: File},
	}})

	recorder := performGet(router, "/files/download-zip?ids=1", nil)

	_, params, _ := mime.ParseMediaType(recorder.Header().Get("Content-Disposition"))
	if !regexp.MustCompile(`^kuranas-\d{8}-\d{4}\.zip$`).MatchString(params["filename"]) {
		t.Fatalf("expected kuranas-AAAAMMDD-HHMM.zip, got %q", params["filename"])
	}
}

func TestDownloadZipKeepsEmptyAndNestedFoldersAsEntries(t *testing.T) {
	root := t.TempDir()
	emptyFolderPath := filepath.Join(root, "vazia")
	folderPath := filepath.Join(root, "projeto")
	nestedEmptyPath := filepath.Join(folderPath, "rascunhos")
	insidePath := filepath.Join(folderPath, "leia.txt")
	writeTestFile(t, insidePath, "leia")
	router := newDownloadRouter(&downloadServiceStub{filesById: map[int]FileDto{
		1: {ID: 1, Name: "vazia", Path: emptyFolderPath, Type: Directory},
		2: {ID: 2, Name: "projeto", Path: folderPath, Type: Directory},
		3: {ID: 3, Name: "rascunhos", Path: nestedEmptyPath, Type: Directory},
		4: {ID: 4, Name: "leia.txt", Path: insidePath, Type: File},
	}})

	recorder := performGet(router, "/files/download-zip?ids=1,2", nil)

	entries := readZipEntries(t, recorder.Body.Bytes())
	for _, expectedEntry := range []string{"vazia/", "projeto/", "projeto/rascunhos/", "projeto/leia.txt"} {
		if _, exists := entries[expectedEntry]; !exists {
			t.Fatalf("missing entry %q in %v", expectedEntry, entries)
		}
	}
	if entries["projeto/leia.txt"] != "leia" {
		t.Fatalf("unexpected content %q", entries["projeto/leia.txt"])
	}
}

func TestDownloadZipListsUnreadableFilesInsteadOfDroppingThemSilently(t *testing.T) {
	root := t.TempDir()
	presentPath := filepath.Join(root, "presente.txt")
	missingPath := filepath.Join(root, "sumiu.txt")
	writeTestFile(t, presentPath, "presente")
	router := newDownloadRouter(&downloadServiceStub{filesById: map[int]FileDto{
		1: {ID: 1, Name: "presente.txt", Path: presentPath, Type: File},
		2: {ID: 2, Name: "sumiu.txt", Path: missingPath, Type: File},
	}})

	recorder := performGet(router, "/files/download-zip?ids=1,2", nil)

	entries := readZipEntries(t, recorder.Body.Bytes())
	if entries["presente.txt"] != "presente" {
		t.Fatalf("the readable file must still be delivered, got %v", entries)
	}
	if _, exists := entries["sumiu.txt"]; exists {
		t.Fatal("an unreadable file must not appear as an empty entry")
	}
	report := entries["ZIP_SKIPPED_ENTRIES_FILE_NAME"]
	if !strings.HasPrefix(report, "ZIP_SKIPPED_ENTRIES_HEADER") || !strings.Contains(report, missingPath) {
		t.Fatalf("the skipped report must name the unreadable file, got %q", report)
	}
}

func TestDownloadZipWithoutFailuresHasNoSkippedReport(t *testing.T) {
	root := t.TempDir()
	presentPath := filepath.Join(root, "presente.txt")
	writeTestFile(t, presentPath, "presente")
	router := newDownloadRouter(&downloadServiceStub{filesById: map[int]FileDto{
		1: {ID: 1, Name: "presente.txt", Path: presentPath, Type: File},
	}})

	entries := readZipEntries(t, performGet(router, "/files/download-zip?ids=1", nil).Body.Bytes())

	if _, exists := entries["ZIP_SKIPPED_ENTRIES_FILE_NAME"]; exists {
		t.Fatal("no report is expected when every file was read")
	}
}

func TestDownloadZipListingFailureNeverDeliversAValidZip(t *testing.T) {
	forensicLog := captureTransferForensicLog(t)
	root := t.TempDir()
	loosePath := filepath.Join(root, "solto.txt")
	folderPath := filepath.Join(root, "pasta")
	writeTestFile(t, loosePath, "solto")
	router := newZipRouterFor(&failingListingDownloadStub{
		downloadServiceStub: downloadServiceStub{filesById: map[int]FileDto{
			1: {ID: 1, Name: "solto.txt", Path: loosePath, Type: File},
			2: {ID: 2, Name: "pasta", Path: folderPath, Type: Directory},
		}},
		failingPrefix: folderPath + string(filepath.Separator),
	})

	recorder := performGet(router, "/files/download-zip?ids=1,2", nil)

	if _, err := zipReaderOf(recorder.Body.Bytes()); err == nil {
		t.Fatal("a zip whose folder listing failed must not be a readable archive")
	}
	logged := forensicLog.String()
	for _, expectedField := range []string{"zip stream aborted", "path=/files/download-zip", "status=500", "listing exploded", "stack"} {
		if !strings.Contains(logged, expectedField) {
			t.Fatalf("expected %q in the forensic log, got %s", expectedField, logged)
		}
	}
}

func TestDownloadZipListingFailureClosesTheRealConnection(t *testing.T) {
	captureTransferForensicLog(t)
	root := t.TempDir()
	loosePath := filepath.Join(root, "solto.txt")
	folderPath := filepath.Join(root, "pasta")
	writeTestFile(t, loosePath, strings.Repeat("conteudo ", 5000))
	server := httptest.NewServer(newZipRouterFor(&failingListingDownloadStub{
		downloadServiceStub: downloadServiceStub{filesById: map[int]FileDto{
			1: {ID: 1, Name: "solto.txt", Path: loosePath, Type: File},
			2: {ID: 2, Name: "pasta", Path: folderPath, Type: Directory},
		}},
		failingPrefix: folderPath + string(filepath.Separator),
	}))
	defer server.Close()

	response, err := http.Get(server.URL + "/files/download-zip?ids=1,2")
	if err != nil {
		t.Fatalf("request failed before the body: %v", err)
	}
	defer response.Body.Close()
	_, readErr := io.ReadAll(response.Body)

	if readErr == nil {
		t.Fatal("the client must see the download fail, not a cleanly finished response")
	}
}

func zipReaderOf(body []byte) (*zip.Reader, error) {
	return zip.NewReader(bytes.NewReader(body), int64(len(body)))
}
