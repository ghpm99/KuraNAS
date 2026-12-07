package takeout

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func writeTakeoutSessionMeta(t *testing.T, service *Service, session TakeoutUploadSession) {
	t.Helper()
	if err := os.MkdirAll(service.takeoutUploadSessionDir(session.UploadID), 0o755); err != nil {
		t.Fatalf("create session dir: %v", err)
	}
	encodedSession, err := json.Marshal(session)
	if err != nil {
		t.Fatalf("encode session: %v", err)
	}
	if err := os.WriteFile(service.takeoutUploadSessionMetaPath(session.UploadID), encodedSession, 0o644); err != nil {
		t.Fatalf("write session: %v", err)
	}
}

func TestHasUploadActivitySinceMissingRootIsInactive(t *testing.T) {
	setEntryPoint(t, t.TempDir())

	hasActivity, err := (&Service{}).HasUploadActivitySince(time.Now())

	if hasActivity || err != nil {
		t.Fatalf("expected inactive without error, got %v %v", hasActivity, err)
	}
}

func TestHasUploadActivitySinceDetectsRecentSession(t *testing.T) {
	setEntryPoint(t, t.TempDir())
	service := &Service{}
	since := time.Now().Add(-time.Minute)
	writeTakeoutSessionMeta(t, service, TakeoutUploadSession{UploadID: strings.Repeat("a", 32), LastUpdatedAt: since.Add(30 * time.Second)})

	hasActivity, err := service.HasUploadActivitySince(since)

	if !hasActivity || err != nil {
		t.Fatalf("expected active, got %v %v", hasActivity, err)
	}
}

func TestHasUploadActivitySinceIgnoresOlderSessions(t *testing.T) {
	setEntryPoint(t, t.TempDir())
	service := &Service{}
	since := time.Now().Add(-time.Minute)
	writeTakeoutSessionMeta(t, service, TakeoutUploadSession{UploadID: strings.Repeat("a", 32), LastUpdatedAt: since.Add(-time.Hour)})

	hasActivity, err := service.HasUploadActivitySince(since)

	if hasActivity || err != nil {
		t.Fatalf("expected inactive, got %v %v", hasActivity, err)
	}
}

func TestHasUploadActivitySinceIgnoresCompletedSessions(t *testing.T) {
	setEntryPoint(t, t.TempDir())
	service := &Service{}
	since := time.Now().Add(-time.Minute)
	completedAt := since.Add(30 * time.Second)
	writeTakeoutSessionMeta(t, service, TakeoutUploadSession{UploadID: strings.Repeat("a", 32), LastUpdatedAt: completedAt, CompletedAt: &completedAt})

	hasActivity, err := service.HasUploadActivitySince(since)

	if hasActivity || err != nil {
		t.Fatalf("expected inactive, got %v %v", hasActivity, err)
	}
}

func TestHasUploadActivitySinceIgnoresCorruptSessions(t *testing.T) {
	setEntryPoint(t, t.TempDir())
	service := &Service{}
	corruptID := strings.Repeat("b", 32)
	if err := os.MkdirAll(service.takeoutUploadSessionDir(corruptID), 0o755); err != nil {
		t.Fatalf("create session dir: %v", err)
	}
	if err := os.WriteFile(service.takeoutUploadSessionMetaPath(corruptID), []byte("{broken"), 0o644); err != nil {
		t.Fatalf("write corrupt session: %v", err)
	}

	hasActivity, err := service.HasUploadActivitySince(time.Now().Add(-time.Hour))

	if hasActivity || err != nil {
		t.Fatalf("expected inactive, got %v %v", hasActivity, err)
	}
}
