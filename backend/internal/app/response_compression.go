package app

import (
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

var byteStreamPathPrefixes = []string{
	"/api/v1/files/download",
	"/api/v1/files/blob/",
	"/api/v1/files/upload",
	"/api/v1/files/stream/",
	"/api/v1/files/video-stream/",
	"/api/v1/video/stream/",
}

var byteStreamPathPatterns = []string{
	`^/api/v1/music/tracks/[^/]+/stream$`,
}

func newResponseCompressionMiddleware() gin.HandlerFunc {
	return gzip.Gzip(
		gzip.DefaultCompression,
		gzip.WithExcludedPaths(byteStreamPathPrefixes),
		gzip.WithExcludedPathsRegexs(byteStreamPathPatterns),
	)
}
