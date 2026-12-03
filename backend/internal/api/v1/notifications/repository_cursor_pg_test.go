package notifications

import (
	"database/sql"
	"slices"
	"testing"
	"time"

	"nas-go/api/internal/testutil"

	"github.com/lib/pq"
)

var cursorTestCreatedAt = time.Date(2032, 3, 4, 5, 6, 7, 123456000, time.UTC)

type cursorFixture struct {
	service    ServiceInterface
	repository *Repository
	ids        []int
}

func newCursorFixture(t *testing.T, notificationCount int) cursorFixture {
	t.Helper()
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_notifications_it"))
	service := NewService(repository)

	ids := make([]int, 0, notificationCount)
	for range notificationCount {
		ids = append(ids, createNotificationWithReadState(t, service, "cursor", false))
	}
	t.Cleanup(func() {
		_ = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(`DELETE FROM notifications WHERE id = ANY($1)`, pq.Array(ids))
			return execErr
		})
	})

	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`UPDATE notifications SET created_at = $1 WHERE id = ANY($2)`, cursorTestCreatedAt, pq.Array(ids))
		return execErr
	})
	if err != nil {
		t.Fatal(err)
	}

	return cursorFixture{service: service, repository: repository, ids: ids}
}

func (fixture cursorFixture) idsDescending() []int {
	descending := slices.Clone(fixture.ids)
	slices.Sort(descending)
	slices.Reverse(descending)
	return descending
}

func listedIDs(items []NotificationDto) []int {
	ids := make([]int, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	return ids
}

func TestListNotificationsAfterCursorWalksEqualTimestampsWithoutRepeatingOrSkipping_Postgres(t *testing.T) {
	fixture := newCursorFixture(t, 5)

	firstPage, err := fixture.service.ListNotifications(NotificationFilter{}, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	walkedIDs := listedIDs(firstPage.Items)
	nextCursor := toNotificationListDto(firstPage).NextCursor

	for nextCursor != nil && len(walkedIDs) < len(fixture.ids) {
		page, pageErr := fixture.service.ListNotificationsAfterCursor(NotificationFilter{}, *nextCursor, 2)
		if pageErr != nil {
			t.Fatal(pageErr)
		}
		walkedIDs = append(walkedIDs, listedIDs(page.Items)...)
		nextCursor = toNotificationListDto(page).NextCursor
	}

	if !slices.Equal(walkedIDs[:len(fixture.ids)], fixture.idsDescending()) {
		t.Fatalf("cursor walk must follow created_at desc, id desc without repeats or gaps: got %v want %v", walkedIDs, fixture.idsDescending())
	}
}

func TestListNotificationsAfterCursorDoesNotSkipWhenItemsAreMarkedReadBetweenPages_Postgres(t *testing.T) {
	fixture := newCursorFixture(t, 5)
	unreadFilter := NotificationFilter{}
	unreadFilter.IsRead.Set(false)
	descendingIDs := fixture.idsDescending()

	firstPage, err := fixture.service.ListNotifications(unreadFilter, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(listedIDs(firstPage.Items), descendingIDs[:2]) {
		t.Fatalf("unexpected first page: %v", listedIDs(firstPage.Items))
	}
	nextCursor := toNotificationListDto(firstPage).NextCursor

	for _, readID := range descendingIDs[:2] {
		if markErr := fixture.service.MarkAsRead(readID); markErr != nil {
			t.Fatal(markErr)
		}
	}

	secondPage, err := fixture.service.ListNotificationsAfterCursor(unreadFilter, *nextCursor, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(listedIDs(secondPage.Items), descendingIDs[2:4]) {
		t.Fatalf("marking read between pages must not skip: got %v want %v", listedIDs(secondPage.Items), descendingIDs[2:4])
	}
	if !secondPage.Pagination.HasNext {
		t.Fatal("one unread item remains, has_next must be true")
	}

	thirdPage, err := fixture.service.ListNotificationsAfterCursor(unreadFilter, *toNotificationListDto(secondPage).NextCursor, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(listedIDs(thirdPage.Items)[:1], descendingIDs[4:]) {
		t.Fatalf("third page must start with the last item: got %v want %v", listedIDs(thirdPage.Items), descendingIDs[4:])
	}
}

func TestListNotificationsAfterCursorRespectsFiltersAndRetentionWindow_Postgres(t *testing.T) {
	fixture := newCursorFixture(t, 4)
	descendingIDs := fixture.idsDescending()
	readID := descendingIDs[1]
	expiredID := descendingIDs[3]
	if err := fixture.service.MarkAsRead(readID); err != nil {
		t.Fatal(err)
	}
	err := fixture.repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`UPDATE notifications SET created_at = NOW() - INTERVAL '31 days' WHERE id = $1`, expiredID)
		return execErr
	})
	if err != nil {
		t.Fatal(err)
	}
	cursor := NotificationCursor{CreatedAt: cursorTestCreatedAt.Add(time.Microsecond), ID: 1}

	unreadFilter := NotificationFilter{}
	unreadFilter.IsRead.Set(false)
	unreadPage, err := fixture.service.ListNotificationsAfterCursor(unreadFilter, cursor, 50)
	if err != nil {
		t.Fatal(err)
	}
	unreadIDs := listedIDs(unreadPage.Items)
	if slices.Contains(unreadIDs, readID) || slices.Contains(unreadIDs, expiredID) {
		t.Fatalf("read and expired notifications must be filtered out: %v", unreadIDs)
	}
	if !slices.Contains(unreadIDs, descendingIDs[0]) || !slices.Contains(unreadIDs, descendingIDs[2]) {
		t.Fatalf("unread notifications must be listed: %v", unreadIDs)
	}

	readFilter := NotificationFilter{}
	readFilter.IsRead.Set(true)
	readPage, err := fixture.service.ListNotificationsAfterCursor(readFilter, cursor, 50)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(listedIDs(readPage.Items), readID) {
		t.Fatalf("read notification must be listed with is_read=true: %v", listedIDs(readPage.Items))
	}
}
