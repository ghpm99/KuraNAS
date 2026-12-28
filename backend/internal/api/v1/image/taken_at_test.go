package image

import (
	"testing"
	"time"
)

func TestResolveTakenAtPrefersOriginalThenDateTimeThenNil(t *testing.T) {
	original := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	fallback := time.Date(2021, 1, 2, 3, 4, 5, 0, time.UTC)

	withBoth := ResolveTakenAt(MetadataModel{DateTimeOriginal: "2020:01:02 03:04:05", DateTime: "2021:01:02 03:04:05"})
	if withBoth == nil || !withBoth.Equal(original) {
		t.Fatalf("expected original %v, got %v", original, withBoth)
	}

	withInvalidOriginal := ResolveTakenAt(MetadataModel{DateTimeOriginal: "0000:00:00 00:00:00", DateTime: "2021:01:02 03:04:05"})
	if withInvalidOriginal == nil || !withInvalidOriginal.Equal(fallback) {
		t.Fatalf("expected datetime fallback %v, got %v", fallback, withInvalidOriginal)
	}

	if ResolveTakenAt(MetadataModel{}) != nil {
		t.Fatal("expected nil when no EXIF timestamp is valid")
	}
}

func TestResolveTakenAtUsesFileNameOnlyWithoutExif(t *testing.T) {
	fromName := ResolveTakenAt(MetadataModel{Path: `C:\shared\Imagens\IMG-20221126-WA0001.jpg`})
	if fromName == nil || !fromName.Equal(time.Date(2022, 11, 26, 12, 0, 0, 0, time.UTC)) {
		t.Fatalf("expected the day of the file name, got %v", fromName)
	}

	fromExif := ResolveTakenAt(MetadataModel{Path: "/lib/IMG-20221126-WA0001.jpg", DateTimeOriginal: "2020:01:02 03:04:05"})
	if fromExif == nil || !fromExif.Equal(time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Fatalf("expected EXIF to win over the file name, got %v", fromExif)
	}

	if fromFolder := ResolveTakenAt(MetadataModel{Path: "/2022-11-26/photo.jpg"}); fromFolder != nil {
		t.Fatalf("expected folder names to be ignored, got %v", fromFolder)
	}
}
