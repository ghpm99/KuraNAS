package app

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

var compressibleFileContent = []byte(strings.Repeat("conteudo repetido que comprime bem ", 200))

func serveCompressibleFile(c *gin.Context) {
	http.ServeContent(c.Writer, c.Request, "arquivo.txt", time.Unix(0, 0), bytes.NewReader(compressibleFileContent))
}

func newCompressionProbeRouter(byteStreamPaths []string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(newResponseCompressionMiddleware())
	for _, byteStreamPath := range byteStreamPaths {
		router.Any(byteStreamPath, serveCompressibleFile)
	}
	router.GET("/api/v1/files/tree", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json", compressibleFileContent)
	})
	return router
}

func requestWithGzipAccepted(router *gin.Engine, target string, rangeHeader string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, target, nil)
	request.Header.Set("Accept-Encoding", "gzip")
	if rangeHeader != "" {
		request.Header.Set("Range", rangeHeader)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

var byteStreamProbePaths = []string{
	"/api/v1/files/download/:id",
	"/api/v1/files/download-zip",
	"/api/v1/files/blob/:id",
	"/api/v1/files/upload/:upload_id",
	"/api/v1/files/stream/:id",
	"/api/v1/files/video-stream/:id",
	"/api/v1/video/stream/:file_id/transcode",
	"/api/v1/music/tracks/:file_id/stream",
}

var byteStreamProbeTargets = []string{
	"/api/v1/files/download/1",
	"/api/v1/files/download-zip",
	"/api/v1/files/blob/1",
	"/api/v1/files/upload/abc",
	"/api/v1/files/stream/1",
	"/api/v1/files/video-stream/1",
	"/api/v1/video/stream/1/transcode",
	"/api/v1/music/tracks/1/stream",
}

func TestByteStreamsKeepTheirExactBytesWhenGzipIsAccepted(t *testing.T) {
	router := newCompressionProbeRouter(byteStreamProbePaths)

	for _, target := range byteStreamProbeTargets {
		fullResponse := requestWithGzipAccepted(router, target, "")
		if encoding := fullResponse.Header().Get("Content-Encoding"); encoding != "" {
			t.Fatalf("%s answered Content-Encoding %q", target, encoding)
		}
		if fullResponse.Header().Get("Content-Length") != strconv.Itoa(len(compressibleFileContent)) {
			t.Fatalf("%s lost the real Content-Length: %q", target, fullResponse.Header().Get("Content-Length"))
		}

		partialResponse := requestWithGzipAccepted(router, target, "bytes=100-199")
		if partialResponse.Code != http.StatusPartialContent || partialResponse.Header().Get("Content-Encoding") != "" {
			t.Fatalf("%s range answered %d with Content-Encoding %q", target, partialResponse.Code, partialResponse.Header().Get("Content-Encoding"))
		}
		if !bytes.Equal(partialResponse.Body.Bytes(), compressibleFileContent[100:200]) {
			t.Fatalf("%s range body is not the requested slice of the file", target)
		}
	}
}

func TestJSONResponsesStayGzipped(t *testing.T) {
	router := newCompressionProbeRouter(byteStreamProbePaths)

	recorder := requestWithGzipAccepted(router, "/api/v1/files/tree", "")

	if recorder.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected a JSON response to stay gzipped, got %q", recorder.Header().Get("Content-Encoding"))
	}
}

func TestOnlyTheTrackStreamMatchesTheMusicExclusion(t *testing.T) {
	isExcluded := func(requestPath string) bool {
		for _, pattern := range byteStreamPathPatterns {
			if regexp.MustCompile(pattern).MatchString(requestPath) {
				return true
			}
		}
		return false
	}

	if !isExcluded("/api/v1/music/tracks/42/stream") {
		t.Fatal("the transcoded track stream must be excluded from gzip")
	}
	for _, jsonPath := range []string{"/api/v1/music/tracks/42/cover", "/api/v1/music/tracks/42/stream/extra", "/api/v1/music/tracks"} {
		if isExcluded(jsonPath) {
			t.Fatalf("%s must stay gzipped", jsonPath)
		}
	}
}

func TestExcludedByteStreamPathsAreTheRegisteredRoutes(t *testing.T) {
	router := SetUpRouter()
	RegisterRoutes(router, buildRouteContext())
	registeredRoutes := router.Routes()

	alwaysRegisteredByteStreamRoutes := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/files/download/:id"},
		{http.MethodGet, "/api/v1/files/download-zip"},
		{http.MethodGet, "/api/v1/files/blob/:id"},
		{http.MethodPost, "/api/v1/files/upload"},
		{http.MethodPost, "/api/v1/files/upload/chunk"},
		{http.MethodGet, "/api/v1/files/stream/:id"},
		{http.MethodGet, "/api/v1/files/video-stream/:id"},
	}
	for _, byteStreamRoute := range alwaysRegisteredByteStreamRoutes {
		if !routeExists(registeredRoutes, byteStreamRoute.method, byteStreamRoute.path) {
			t.Fatalf("%s %s is no longer registered; update byteStreamPathPrefixes", byteStreamRoute.method, byteStreamRoute.path)
		}
	}
}
