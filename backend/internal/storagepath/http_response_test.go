package storagepath

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"nas-go/api/pkg/i18n"
)

func loadTranslationsForTest(t *testing.T) {
	t.Helper()
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("load translations: %v", err)
	}
}

func TestResponseForMapsEachReasonToItsOwnMessage(t *testing.T) {
	loadTranslationsForTest(t)

	cases := []struct {
		err        error
		messageKey string
	}{
		{ErrPathEmpty, "STORAGE_PATH_EMPTY"},
		{ErrPathRelative, "STORAGE_PATH_RELATIVE"},
		{ErrPathMissing, "STORAGE_PATH_MISSING"},
		{ErrPathNotDirectory, "STORAGE_PATH_NOT_DIRECTORY"},
		{ErrPathNotReadable, "STORAGE_PATH_NOT_READABLE"},
		{ErrPathNotWritable, "STORAGE_PATH_NOT_WRITABLE"},
	}
	seenMessages := map[string]bool{}
	for _, testCase := range cases {
		status, message, isStoragePathError := ResponseFor(testCase.err)
		if !isStoragePathError || status != http.StatusBadRequest {
			t.Fatalf("%v: expected 400 storage path error, got %d (%v)", testCase.err, status, isStoragePathError)
		}
		if message == testCase.messageKey || seenMessages[message] {
			t.Fatalf("%v: message must be translated and distinct, got %q", testCase.err, message)
		}
		seenMessages[message] = true
	}
}

func TestResponseForOverlapIsConflictNamingTheArea(t *testing.T) {
	loadTranslationsForTest(t)

	rootOverlap := &OverlapError{Area: Area{Kind: AreaStorageRoot, Path: "/srv/secret-path", Label: "Media"}}
	status, message, isStoragePathError := ResponseFor(rootOverlap)
	if !isStoragePathError || status != http.StatusConflict {
		t.Fatalf("expected 409, got %d", status)
	}
	if !strings.Contains(message, "Media") || strings.Contains(message, "/srv/secret-path") {
		t.Fatalf("message must name the label and hide the path, got %q", message)
	}

	for _, kind := range []AreaKind{AreaColdTier, AreaBackupDestination, AreaWatchFolder} {
		status, message, _ := ResponseFor(&OverlapError{Area: Area{Kind: kind, Path: "/x"}})
		if status != http.StatusConflict || strings.HasPrefix(message, "STORAGE_PATH_") {
			t.Fatalf("%s: expected translated 409, got %d %q", kind, status, message)
		}
	}
}

func TestResponseForIgnoresUnrelatedErrors(t *testing.T) {
	if _, _, isStoragePathError := ResponseFor(errors.New("other")); isStoragePathError {
		t.Fatalf("unrelated error must not be handled")
	}
}
