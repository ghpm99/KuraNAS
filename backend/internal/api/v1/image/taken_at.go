package image

import (
	"strings"
	"time"

	"nas-go/api/pkg/capturedate"
)

// ResolveTakenAt picks the capture instant from EXIF DateTimeOriginal, then
// DateTime, then the date written in the file name. It returns nil when none is
// valid; the persistence query then falls back to the file modification time.
func ResolveTakenAt(metadata MetadataModel) *time.Time {
	if exifTimestamp, isValid := capturedate.FirstValidExif(metadata.DateTimeOriginal, metadata.DateTime); isValid {
		return &exifTimestamp
	}
	if fileNameDate, isValid := capturedate.ParseFileName(fileNameOf(metadata.Path), time.Now()); isValid {
		return &fileNameDate
	}
	return nil
}

func fileNameOf(path string) string {
	return path[strings.LastIndexAny(path, `/\`)+1:]
}
