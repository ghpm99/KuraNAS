package captures

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"nas-go/api/internal/config"
)

func useCapturesPathForTest(t *testing.T, capturesPath string) {
	t.Helper()
	previousCapturesPath := config.AppConfig.CapturesPath
	config.AppConfig.CapturesPath = capturesPath
	t.Cleanup(func() { config.AppConfig.CapturesPath = previousCapturesPath })
}

func writeCaptureSessionMeta(t *testing.T, service *Service, uploadID string, lastUpdatedAt time.Time) {
	t.Helper()
	if err := os.MkdirAll(service.captureUploadSessionDir(uploadID), 0o755); err != nil {
		t.Fatalf("create session dir: %v", err)
	}
	encodedSession, err := json.Marshal(captureUploadSession{UploadID: uploadID, LastUpdatedAt: lastUpdatedAt})
	if err != nil {
		t.Fatalf("encode session: %v", err)
	}
	if err := os.WriteFile(service.captureUploadSessionMetaPath(uploadID), encodedSession, 0o644); err != nil {
		t.Fatalf("write session: %v", err)
	}
}

func TestHasUploadActivitySinceMissingRootIsInactive(t *testing.T) {
	useCapturesPathForTest(t, t.TempDir())

	hasActivity, err := (&Service{}).HasUploadActivitySince(time.Now())

	if hasActivity || err != nil {
		t.Fatalf("expected inactive without error, got %v %v", hasActivity, err)
	}
}

func TestHasUploadActivitySinceDetectsRecentSession(t *testing.T) {
	useCapturesPathForTest(t, t.TempDir())
	service := &Service{}
	since := time.Now().Add(-time.Minute)
	writeCaptureSessionMeta(t, service, strings.Repeat("a", 32), since.Add(30*time.Second))

	hasActivity, err := service.HasUploadActivitySince(since)

	if !hasActivity || err != nil {
		t.Fatalf("expected active, got %v %v", hasActivity, err)
	}
}

func TestHasUploadActivitySinceIgnoresOlderSessions(t *testing.T) {
	useCapturesPathForTest(t, t.TempDir())
	service := &Service{}
	since := time.Now().Add(-time.Minute)
	writeCaptureSessionMeta(t, service, strings.Repeat("a", 32), since.Add(-time.Hour))

	hasActivity, err := service.HasUploadActivitySince(since)

	if hasActivity || err != nil {
		t.Fatalf("expected inactive, got %v %v", hasActivity, err)
	}
}

func TestHasUploadActivitySinceIgnoresCorruptAndInvalidSessions(t *testing.T) {
	useCapturesPathForTest(t, t.TempDir())
	service := &Service{}
	corruptID := strings.Repeat("b", 32)
	if err := os.MkdirAll(service.captureUploadSessionDir(corruptID), 0o755); err != nil {
		t.Fatalf("create session dir: %v", err)
	}
	if err := os.WriteFile(service.captureUploadSessionMetaPath(corruptID), []byte("{broken"), 0o644); err != nil {
		t.Fatalf("write corrupt session: %v", err)
	}
	if err := os.MkdirAll(service.captureUploadSessionDir("not-an-id"), 0o755); err != nil {
		t.Fatalf("create invalid dir: %v", err)
	}

	hasActivity, err := service.HasUploadActivitySince(time.Now().Add(-time.Hour))

	if hasActivity || err != nil {
		t.Fatalf("expected inactive, got %v %v", hasActivity, err)
	}
}
