package notifications

import (
	"database/sql"
	"testing"

	"nas-go/api/internal/testutil"

	"github.com/lib/pq"
)

func TestNotificationTargetRoundTrip_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_notifications_it"))
	service := NewService(repository)

	fileTarget, err := NewEntityTarget(NotificationTargetFile, "42")
	if err != nil {
		t.Fatal(err)
	}
	screenTarget, err := NewScreenTarget(NotificationScreenTiering)
	if err != nil {
		t.Fatal(err)
	}

	withFile, err := service.GroupOrCreate(CreateNotificationDto{Type: "info", Title: "with file", Target: &fileTarget})
	if err != nil {
		t.Fatalf("create with file target: %v", err)
	}
	withScreen, err := service.GroupOrCreate(CreateNotificationDto{Type: "info", Title: "with screen", Target: &screenTarget})
	if err != nil {
		t.Fatalf("create with screen target: %v", err)
	}
	withoutTarget, err := service.GroupOrCreate(CreateNotificationDto{Type: "info", Title: "without target"})
	if err != nil {
		t.Fatalf("create without target: %v", err)
	}
	createdIDs := []int{withFile.ID, withScreen.ID, withoutTarget.ID}
	t.Cleanup(func() {
		_ = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(`DELETE FROM notifications WHERE id = ANY($1)`, pq.Array(createdIDs))
			return execErr
		})
	})

	assertTarget := func(id int, wantType string, wantID string) {
		t.Helper()
		stored, getErr := service.GetNotificationByID(id)
		if getErr != nil {
			t.Fatalf("get %d: %v", id, getErr)
		}
		if wantType == "" {
			if stored.TargetType != nil || stored.TargetID != nil {
				t.Fatalf("expected no target, got %v %v", stored.TargetType, stored.TargetID)
			}
			return
		}
		if stored.TargetType == nil || *stored.TargetType != wantType || stored.TargetID == nil || *stored.TargetID != wantID {
			t.Fatalf("expected %s/%s, got %v/%v", wantType, wantID, stored.TargetType, stored.TargetID)
		}
	}
	assertTarget(withFile.ID, "file", "42")
	assertTarget(withScreen.ID, "screen", "tiering")
	assertTarget(withoutTarget.ID, "", "")

	listed, err := service.ListNotifications(NotificationFilter{}, 1, 100)
	if err != nil {
		t.Fatal(err)
	}
	listedWithFile := false
	for _, item := range listed.Items {
		if item.ID == withFile.ID && item.TargetType != nil && *item.TargetType == "file" {
			listedWithFile = true
		}
	}
	if !listedWithFile {
		t.Fatal("list did not return the target of the file notification")
	}
}

func TestGroupIncrementKeepsTarget_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_notifications_it"))
	service := NewService(repository)

	firstTarget, _ := NewEntityTarget(NotificationTargetJob, "1")
	secondTarget, _ := NewEntityTarget(NotificationTargetJob, "2")
	groupKey := "target-group-test"

	first, err := service.GroupOrCreate(CreateNotificationDto{Type: "info", Title: "grouped", GroupKey: groupKey, Target: &firstTarget})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(`DELETE FROM notifications WHERE group_key = $1`, groupKey)
			return execErr
		})
	})
	if _, err := service.GroupOrCreate(CreateNotificationDto{Type: "info", Title: "grouped", GroupKey: groupKey, Target: &secondTarget}); err != nil {
		t.Fatal(err)
	}

	stored, err := service.GetNotificationByID(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.GroupCount != 2 || stored.TargetID == nil || *stored.TargetID != "1" {
		t.Fatalf("expected count 2 and original target 1, got %+v", stored)
	}
}
