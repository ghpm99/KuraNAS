package notifications

import (
	"database/sql"
	"testing"
	"time"
)

func TestGroupOrCreateOncePerGroupKeyUsesRetentionWindowAndKeepsExisting(t *testing.T) {
	var usedWindowSeconds int
	updated := false
	mock := &repoMock{
		findActiveGroupFn: func(tx *sql.Tx, groupKey string, notifType string, windowSeconds int) (NotificationModel, error) {
			usedWindowSeconds = windowSeconds
			return NotificationModel{ID: 7, Type: "info", GroupCount: 1, IsRead: true}, nil
		},
		updateGroupCountFn: func(tx *sql.Tx, id int, count int) error {
			updated = true
			return nil
		},
	}
	service, sqlMock := newTestService(t, mock)
	sqlMock.ExpectBegin()
	sqlMock.ExpectCommit()

	result, err := service.GroupOrCreate(CreateNotificationDto{
		Type: "info", Title: "t", Message: "m", GroupKey: "system-update-1.0", OncePerGroupKey: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.ID != 7 || result.GroupCount != 1 || !result.IsRead {
		t.Fatalf("existing notification must be returned untouched: %+v", result)
	}
	if updated {
		t.Fatalf("once-per-key must not bump the count")
	}
	if usedWindowSeconds != retentionWindowSeconds {
		t.Fatalf("expected retention window, got %d", usedWindowSeconds)
	}
}

func TestGroupOrCreateOncePerGroupKeyCreatesWhenAbsent(t *testing.T) {
	created := false
	mock := &repoMock{
		findActiveGroupFn: func(tx *sql.Tx, groupKey string, notifType string, windowSeconds int) (NotificationModel, error) {
			return NotificationModel{}, sql.ErrNoRows
		},
		createNotificationFn: func(tx *sql.Tx, model NotificationModel) (NotificationModel, error) {
			created = true
			model.ID = 9
			model.CreatedAt = time.Now()
			return model, nil
		},
	}
	service, sqlMock := newTestService(t, mock)
	sqlMock.ExpectBegin()
	sqlMock.ExpectCommit()

	result, err := service.GroupOrCreate(CreateNotificationDto{
		Type: "info", Title: "t", Message: "m", GroupKey: "system-update-1.1", OncePerGroupKey: true,
	})
	if err != nil || !created || result.ID != 9 {
		t.Fatalf("expected creation, got %+v err=%v created=%v", result, err, created)
	}
}
