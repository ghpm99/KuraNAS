package notifications

import (
	"database/sql"
	"testing"

	"nas-go/api/internal/testutil"

	"github.com/lib/pq"
)

func createNotificationWithReadState(t *testing.T, service ServiceInterface, title string, isRead bool) int {
	t.Helper()
	created, err := service.GroupOrCreate(CreateNotificationDto{Type: "info", Title: title})
	if err != nil {
		t.Fatalf("create %s: %v", title, err)
	}
	if isRead {
		if markErr := service.MarkAsRead(created.ID); markErr != nil {
			t.Fatalf("mark read %s: %v", title, markErr)
		}
	}
	return created.ID
}

func TestDeleteAndUnreadNotifications_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_notifications_it"))
	service := NewService(repository)

	readOne := createNotificationWithReadState(t, service, "read one", true)
	readTwo := createNotificationWithReadState(t, service, "read two", true)
	unreadOne := createNotificationWithReadState(t, service, "unread one", false)
	createdIDs := []int{readOne, readTwo, unreadOne}
	t.Cleanup(func() {
		_ = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(`DELETE FROM notifications WHERE id = ANY($1)`, pq.Array(createdIDs))
			return execErr
		})
	})

	t.Run("unread flips is_read", func(t *testing.T) {
		if err := service.MarkAsUnread(readOne); err != nil {
			t.Fatal(err)
		}
		stored, err := service.GetNotificationByID(readOne)
		if err != nil {
			t.Fatal(err)
		}
		if stored.IsRead {
			t.Fatal("expected notification to be unread")
		}
		if err := service.MarkAsRead(readOne); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("delete one removes only that notification", func(t *testing.T) {
		if err := service.DeleteNotification(readTwo); err != nil {
			t.Fatal(err)
		}
		if _, err := service.GetNotificationByID(readTwo); err != ErrNotificationNotFound {
			t.Fatalf("expected not found, got %v", err)
		}
		if _, err := service.GetNotificationByID(unreadOne); err != nil {
			t.Fatalf("unrelated notification must remain: %v", err)
		}
	})

	t.Run("delete missing returns not found", func(t *testing.T) {
		if err := service.DeleteNotification(readTwo); err != ErrNotificationNotFound {
			t.Fatalf("expected not found, got %v", err)
		}
		if err := service.MarkAsUnread(readTwo); err != ErrNotificationNotFound {
			t.Fatalf("expected not found, got %v", err)
		}
	})

	t.Run("delete read removes only read ones", func(t *testing.T) {
		deletedCount, err := service.DeleteReadNotifications()
		if err != nil {
			t.Fatal(err)
		}
		if deletedCount < 1 {
			t.Fatalf("expected at least the read notification deleted, got %d", deletedCount)
		}
		if _, err := service.GetNotificationByID(readOne); err != ErrNotificationNotFound {
			t.Fatalf("read notification must be gone, got %v", err)
		}
		if _, err := service.GetNotificationByID(unreadOne); err != nil {
			t.Fatalf("unread notification must remain: %v", err)
		}
	})
}
