package files

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeUploadSessionMeta(t *testing.T, uploadID string, lastActivityAt time.Time) {
	t.Helper()
	sessionDir := uploadSessionDir(uploadID)
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		t.Fatalf("create session dir: %v", err)
	}
	encodedSession, err := json.Marshal(UploadSession{UploadID: uploadID, LastActivityAt: lastActivityAt})
	if err != nil {
		t.Fatalf("encode session: %v", err)
	}
	if err := os.WriteFile(uploadSessionMetaPath(uploadID), encodedSession, 0o644); err != nil {
		t.Fatalf("write session: %v", err)
	}
}

func TestHasUploadActivitySinceMissingRootIsInactive(t *testing.T) {
	setCapturesPathForTest(t, filepath.Join(t.TempDir(), "absent"))

	hasActivity, err := HasUploadActivitySince(time.Now())

	if hasActivity || err != nil {
		t.Fatalf("expected inactive without error, got %v %v", hasActivity, err)
	}
}

func TestHasUploadActivitySinceDetectsRecentSession(t *testing.T) {
	setCapturesPathForTest(t, t.TempDir())
	since := time.Now().Add(-time.Minute)
	writeUploadSessionMeta(t, strings.Repeat("a", 32), since.Add(30*time.Second))

	hasActivity, err := HasUploadActivitySince(since)

	if !hasActivity || err != nil {
		t.Fatalf("expected active, got %v %v", hasActivity, err)
	}
}

func TestHasUploadActivitySinceIgnoresOlderSessions(t *testing.T) {
	setCapturesPathForTest(t, t.TempDir())
	since := time.Now().Add(-time.Minute)
	writeUploadSessionMeta(t, strings.Repeat("a", 32), since.Add(-time.Hour))

	hasActivity, err := HasUploadActivitySince(since)

	if hasActivity || err != nil {
		t.Fatalf("expected inactive, got %v %v", hasActivity, err)
	}
}

func TestHasUploadActivitySinceIgnoresCorruptAndInvalidSessions(t *testing.T) {
	setCapturesPathForTest(t, t.TempDir())
	corruptID := strings.Repeat("b", 32)
	if err := os.MkdirAll(uploadSessionDir(corruptID), 0o755); err != nil {
		t.Fatalf("create session dir: %v", err)
	}
	if err := os.WriteFile(uploadSessionMetaPath(corruptID), []byte("{broken"), 0o644); err != nil {
		t.Fatalf("write corrupt session: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(uploadSessionsRootDir(), "not-an-id"), 0o755); err != nil {
		t.Fatalf("create invalid dir: %v", err)
	}

	hasActivity, err := HasUploadActivitySince(time.Now().Add(-time.Hour))

	if hasActivity || err != nil {
		t.Fatalf("expected inactive, got %v %v", hasActivity, err)
	}
}
