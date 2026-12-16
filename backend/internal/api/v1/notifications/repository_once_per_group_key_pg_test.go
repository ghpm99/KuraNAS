package notifications

import "testing"

func TestOncePerGroupKeyDoesNotDuplicateAcrossWindowButNewKeyCreates_Postgres(t *testing.T) {
	service, repository := newGroupingFixture(t)
	versionOneKey := "once-update-1.0-it"
	versionTwoKey := "once-update-2.0-it"
	for _, key := range []string{versionOneKey, versionTwoKey} {
		deleteNotificationsByGroupKey(t, repository, key)
		key := key
		t.Cleanup(func() { deleteNotificationsByGroupKey(t, repository, key) })
	}

	event := CreateNotificationDto{Type: "info", Title: "Update", Message: "m", GroupKey: versionOneKey, OncePerGroupKey: true}
	first, err := service.GroupOrCreate(event)
	if err != nil {
		t.Fatal(err)
	}

	shiftNotificationCreatedAt(t, repository, first.ID, groupWindowSeconds+3600)
	recheck, err := service.GroupOrCreate(event)
	if err != nil {
		t.Fatal(err)
	}
	if recheck.ID != first.ID || recheck.GroupCount != 1 {
		t.Fatalf("re-check long after the grouping window must not duplicate: %+v", recheck)
	}

	event.GroupKey = versionTwoKey
	newVersion, err := service.GroupOrCreate(event)
	if err != nil {
		t.Fatal(err)
	}
	if newVersion.ID == first.ID {
		t.Fatalf("a new version must create a new notification")
	}
}
