package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"nas-go/api/internal/api/v1/files"
	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/config"
	"nas-go/api/internal/testutil"
	"nas-go/api/pkg/logger"

	"github.com/gin-gonic/gin"
)

type transferRoundTrip struct {
	t       *testing.T
	router  *gin.Engine
	service files.ServiceInterface
}

func newTransferRoundTrip(t *testing.T) transferRoundTrip {
	t.Helper()
	database := testutil.NewPostgresDB(t, "kuranas_app_transfer_it")
	setTransferPathsForTest(t, t.TempDir(), t.TempDir())
	service := files.NewService(files.NewRepository(database), jobs.NewRepository(database), nil)
	routeContext := buildRouteContext()
	recentFileService := files.NewRecentFileService(files.NewRecentFileRepository(database))
	routeContext.Files = &FileContext{Handler: files.NewHandler(service, recentFileService, logger.NewLoggerService(logger.NewLoggerRepository(database)))}
	router := SetUpRouter()
	RegisterRoutes(router, routeContext)
	return transferRoundTrip{t: t, router: router, service: service}
}

func setTransferPathsForTest(t *testing.T, entryPoint string, capturesPath string) {
	t.Helper()
	previousEntryPoint := config.AppConfig.EntryPoint
	previousCapturesPath := config.AppConfig.CapturesPath
	config.AppConfig.EntryPoint = entryPoint
	config.AppConfig.CapturesPath = capturesPath
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = previousEntryPoint
		config.AppConfig.CapturesPath = previousCapturesPath
	})
}

func (roundTrip transferRoundTrip) send(request *http.Request) *httptest.ResponseRecorder {
	request.RemoteAddr = "127.0.0.1:51000"
	request.Header.Set("Accept-Encoding", "gzip")
	recorder := httptest.NewRecorder()
	roundTrip.router.ServeHTTP(recorder, request)
	return recorder
}

func (roundTrip transferRoundTrip) postJSON(target string, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	return roundTrip.send(request)
}

func (roundTrip transferRoundTrip) postMultipart(target string, fields map[string]string, fileField string, fileName string, content []byte) *httptest.ResponseRecorder {
	roundTrip.t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	for fieldName, fieldValue := range fields {
		writer.WriteField(fieldName, fieldValue)
	}
	filePart, err := writer.CreateFormFile(fileField, fileName)
	if err != nil {
		roundTrip.t.Fatalf("create form file: %v", err)
	}
	filePart.Write(content)
	writer.Close()
	request := httptest.NewRequest(http.MethodPost, target, body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return roundTrip.send(request)
}

func (roundTrip transferRoundTrip) requireStatus(recorder *httptest.ResponseRecorder, expectedStatus int, step string) {
	roundTrip.t.Helper()
	if recorder.Code != expectedStatus {
		roundTrip.t.Fatalf("%s: expected %d, got %d %s", step, expectedStatus, recorder.Code, recorder.Body.String())
	}
	if encoding := recorder.Header().Get("Content-Encoding"); encoding != "" {
		roundTrip.t.Fatalf("%s: transfer route answered Content-Encoding %q", step, encoding)
	}
}

func (roundTrip transferRoundTrip) publishedFileID(fileName string) int {
	roundTrip.t.Helper()
	publishedPath := filepath.Join(config.AppConfig.EntryPoint, fileName)
	published, err := roundTrip.service.GetFileByNameAndPath(fileName, publishedPath)
	if err != nil || published.ID == 0 {
		roundTrip.t.Fatalf("published file %q not indexed: %+v %v", publishedPath, published, err)
	}
	return published.ID
}

func TestChunkedUploadAndRangedDownloadThroughTheRealRoutes_Postgres(t *testing.T) {
	roundTrip := newTransferRoundTrip(t)
	content := []byte(strings.Repeat("conteudo enviado em partes e baixado com retomada ", 100))
	digest := sha256.Sum256(content)

	initRecorder := roundTrip.postJSON("/api/v1/files/upload/init",
		`{"file_name":"ida e volta.txt","size":`+strconv.Itoa(len(content))+`,"checksum":"`+hex.EncodeToString(digest[:])+`"}`)
	roundTrip.requireStatus(initRecorder, http.StatusCreated, "init")
	var initBody struct {
		UploadID string `json:"upload_id"`
	}
	json.Unmarshal(initRecorder.Body.Bytes(), &initBody)

	chunkRecorder := roundTrip.postMultipart("/api/v1/files/upload/chunk",
		map[string]string{"upload_id": initBody.UploadID, "offset": "0"}, "chunk", "blob", content)
	roundTrip.requireStatus(chunkRecorder, http.StatusOK, "chunk")

	completeRecorder := roundTrip.postJSON("/api/v1/files/upload/complete", `{"upload_id":"`+initBody.UploadID+`"}`)
	roundTrip.requireStatus(completeRecorder, http.StatusCreated, "complete")

	fileID := roundTrip.publishedFileID("ida e volta.txt")
	downloadRequest := httptest.NewRequest(http.MethodGet, "/api/v1/files/download/"+strconv.Itoa(fileID), nil)
	downloadRequest.Header.Set("Range", "bytes=100-")
	downloadRecorder := roundTrip.send(downloadRequest)

	roundTrip.requireStatus(downloadRecorder, http.StatusPartialContent, "download")
	if !bytes.Equal(downloadRecorder.Body.Bytes(), content[100:]) {
		t.Fatal("the ranged download must return the exact bytes that were uploaded")
	}
}

func TestMultipartUploadThroughTheRealRoutesPublishesTheFile_Postgres(t *testing.T) {
	roundTrip := newTransferRoundTrip(t)

	recorder := roundTrip.postMultipart("/api/v1/files/upload", map[string]string{"on_conflict": "rename"}, "files", "nota.txt", []byte("pelo multipart"))

	roundTrip.requireStatus(recorder, http.StatusAccepted, "upload")
	publishedContent, err := os.ReadFile(filepath.Join(config.AppConfig.EntryPoint, "nota.txt"))
	if err != nil || string(publishedContent) != "pelo multipart" {
		t.Fatalf("expected the file on disk, got %q %v", publishedContent, err)
	}
	roundTrip.publishedFileID("nota.txt")
}
