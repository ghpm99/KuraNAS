package notifications

import (
	"database/sql"
	"testing"

	"nas-go/api/internal/testutil"

	"github.com/lib/pq"
)

func TestListNotificationsOrderAndRetentionWindow_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_notifications_it"))
	service := NewService(repository)

	firstID := createNotificationWithReadState(t, service, "tie first", false)
	secondID := createNotificationWithReadState(t, service, "tie second", false)
	expiredID := createNotificationWithReadState(t, service, "expired", false)
	createdIDs := []int{firstID, secondID, expiredID}
	t.Cleanup(func() {
		_ = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(`DELETE FROM notifications WHERE id = ANY($1)`, pq.Array(createdIDs))
			return execErr
		})
	})

	unreadBefore, err := service.GetUnreadCount()
	if err != nil {
		t.Fatal(err)
	}

	err = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec(`UPDATE notifications SET created_at = TIMESTAMP '2030-01-01 00:00:00' WHERE id = ANY($1)`, pq.Array([]int{firstID, secondID})); execErr != nil {
			return execErr
		}
		_, execErr := tx.Exec(`UPDATE notifications SET created_at = NOW() - INTERVAL '31 days' WHERE id = $1`, expiredID)
		return execErr
	})
	if err != nil {
		t.Fatal(err)
	}

	listed, err := service.ListNotifications(NotificationFilter{}, 1, 50)
	if err != nil {
		t.Fatal(err)
	}
	positions := map[int]int{}
	for index, notification := range listed.Items {
		positions[notification.ID] = index
	}
	if _, isPresent := positions[expiredID]; isPresent {
		t.Fatal("notification older than 30 days must not be listed")
	}
	if positions[secondID] != positions[firstID]-1 {
		t.Fatalf("equal created_at must be ordered by id desc, positions=%v", positions)
	}

	unreadAfter, err := service.GetUnreadCount()
	if err != nil {
		t.Fatal(err)
	}
	if unreadAfter.UnreadCount != unreadBefore.UnreadCount-1 {
		t.Fatalf("expired notification must leave unread count: before=%d after=%d", unreadBefore.UnreadCount, unreadAfter.UnreadCount)
	}
}
