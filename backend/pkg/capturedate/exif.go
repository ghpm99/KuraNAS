// Package capturedate reads the instant a photo was taken from its EXIF text
// or from the date written in its file name.
package capturedate

import (
	"strings"
	"time"
	"unicode"
)

const (
	exifTimestampLayout = "2006:01:02 15:04:05"
	earliestYear        = 1900
)

// ParseExif parses an EXIF "YYYY:MM:DD HH:MM:SS" text as UTC. It returns false
// for blank, malformed, out-of-range or pre-1900 values.
func ParseExif(rawTimestamp string) (time.Time, bool) {
	trimmedTimestamp := strings.TrimFunc(rawTimestamp, isBlankOrNul)
	parsedTimestamp, err := time.ParseInLocation(exifTimestampLayout, trimmedTimestamp, time.UTC)
	if err != nil || parsedTimestamp.Year() < earliestYear {
		return time.Time{}, false
	}
	return parsedTimestamp, true
}

// FirstValidExif returns the first of the given EXIF texts that is a valid
// timestamp.
func FirstValidExif(rawTimestamps ...string) (time.Time, bool) {
	for _, rawTimestamp := range rawTimestamps {
		if parsedTimestamp, isValid := ParseExif(rawTimestamp); isValid {
			return parsedTimestamp, true
		}
	}
	return time.Time{}, false
}

func isBlankOrNul(character rune) bool {
	return character == 0 || unicode.IsSpace(character)
}
