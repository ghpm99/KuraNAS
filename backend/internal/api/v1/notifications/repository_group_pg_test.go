package notifications

import (
	"database/sql"
	"testing"

	"nas-go/api/internal/testutil"
)

func newGroupingFixture(t *testing.T) (ServiceInterface, *Repository) {
	t.Helper()
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_notifications_it"))
	return NewService(repository), repository
}

func deleteNotificationsByGroupKey(t *testing.T, repository *Repository, groupKey string) {
	t.Helper()
	_ = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`DELETE FROM notifications WHERE group_key = $1`, groupKey)
		return execErr
	})
}

func shiftNotificationCreatedAt(t *testing.T, repository *Repository, id int, seconds int) {
	t.Helper()
	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`UPDATE notifications SET created_at = created_at - ($1 || ' seconds')::INTERVAL WHERE id = $2`, seconds, id)
		return execErr
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestGroupedNotificationBecomesUnreadAndMovesToTop_Postgres(t *testing.T) {
	service, repository := newGroupingFixture(t)
	groupKey := "group-unread-top-it"
	deleteNotificationsByGroupKey(t, repository, groupKey)
	t.Cleanup(func() { deleteNotificationsByGroupKey(t, repository, groupKey) })

	event := CreateNotificationDto{Type: "info", Title: "Scan done", Message: "original text", GroupKey: groupKey}
	first, err := service.GroupOrCreate(event)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.MarkAsRead(first.ID); err != nil {
		t.Fatal(err)
	}
	other, err := service.GroupOrCreate(CreateNotificationDto{Type: "info", Title: "Other"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = service.DeleteNotification(other.ID) })

	second, err := service.GroupOrCreate(event)
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID || second.GroupCount != 2 || second.IsRead {
		t.Fatalf("expected same group, count 2, unread: %+v", second)
	}

	stored, err := service.GetNotificationByID(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.IsRead || stored.GroupCount != 2 || stored.Message != "original text" || stored.Title != "Scan done" {
		t.Fatalf("group must be unread with original text and count 2: %+v", stored)
	}

	listed, err := service.ListNotifications(NotificationFilter{}, 1, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Items) == 0 || listed.Items[0].ID != first.ID {
		t.Fatalf("bumped group must be first in the list, got %+v", listed.Items)
	}
}

func TestGroupingWindowSlidesFromLastEvent_Postgres(t *testing.T) {
	service, repository := newGroupingFixture(t)
	groupKey := "group-sliding-window-it"
	deleteNotificationsByGroupKey(t, repository, groupKey)
	t.Cleanup(func() { deleteNotificationsByGroupKey(t, repository, groupKey) })

	event := CreateNotificationDto{Type: "info", Title: "Sliding", Message: "m", GroupKey: groupKey}
	first, err := service.GroupOrCreate(event)
	if err != nil {
		t.Fatal(err)
	}

	shiftNotificationCreatedAt(t, repository, first.ID, groupWindowSeconds-10)
	second, err := service.GroupOrCreate(event)
	if err != nil {
		t.Fatal(err)
	}
	shiftNotificationCreatedAt(t, repository, first.ID, groupWindowSeconds-10)
	third, err := service.GroupOrCreate(event)
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID || third.ID != first.ID || third.GroupCount != 3 {
		t.Fatalf("events within the window of the last event must keep grouping: %+v %+v", second, third)
	}

	shiftNotificationCreatedAt(t, repository, first.ID, groupWindowSeconds+10)
	afterWindow, err := service.GroupOrCreate(event)
	if err != nil {
		t.Fatal(err)
	}
	if afterWindow.ID == first.ID || afterWindow.GroupCount != 1 {
		t.Fatalf("event after the window must create a new notification: %+v", afterWindow)
	}
}

func TestErrorNotificationsAreNeverGrouped_Postgres(t *testing.T) {
	service, repository := newGroupingFixture(t)
	groupKey := "group-error-it"
	deleteNotificationsByGroupKey(t, repository, groupKey)
	t.Cleanup(func() { deleteNotificationsByGroupKey(t, repository, groupKey) })

	event := CreateNotificationDto{Type: "error", Title: "Boom", Message: "m", GroupKey: groupKey}
	first, err := service.GroupOrCreate(event)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.GroupOrCreate(event)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID || second.GroupCount != 1 {
		t.Fatalf("error notifications must not be grouped: %+v %+v", first, second)
	}
}
