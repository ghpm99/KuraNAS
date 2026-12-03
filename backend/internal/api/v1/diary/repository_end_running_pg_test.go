package diary

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
)

func TestEndRunningActivitiesPreservesExistingEndAndClosesOpenOnes_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_diary_it"))
	startedAt := time.Date(2033, 1, 2, 3, 0, 0, 0, time.UTC)
	originalEnd := startedAt.Add(time.Hour)
	instantToEndAt := startedAt.Add(2 * time.Hour)

	var closedId, openId int
	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec(`DELETE FROM activity_diary`); execErr != nil {
			return execErr
		}
		if scanErr := tx.QueryRow(
			`INSERT INTO activity_diary (name, description, start_time, end_time) VALUES ('closed', '', $1, $2) RETURNING id`,
			startedAt, originalEnd,
		).Scan(&closedId); scanErr != nil {
			return scanErr
		}
		return tx.QueryRow(
			`INSERT INTO activity_diary (name, description, start_time) VALUES ('open', '', $1) RETURNING id`,
			startedAt,
		).Scan(&openId)
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(`DELETE FROM activity_diary WHERE id IN ($1, $2)`, closedId, openId)
			return execErr
		})
	})

	var endedActivities []DiaryModel
	err = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		if lockErr := repository.LockRunningActivity(tx); lockErr != nil {
			return lockErr
		}
		var endErr error
		endedActivities, endErr = repository.EndRunningActivities(tx, instantToEndAt)
		return endErr
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(endedActivities) != 1 || endedActivities[0].ID != openId {
		t.Fatalf("expected only the open activity %d to be ended, got %+v", openId, endedActivities)
	}
	if !endedActivities[0].EndTime.Time.Equal(instantToEndAt) {
		t.Fatalf("expected end %v, got %v", instantToEndAt, endedActivities[0].EndTime.Time)
	}

	var storedClosedEnd time.Time
	err = repository.GetDbContext().QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(`SELECT end_time FROM activity_diary WHERE id = $1`, closedId).Scan(&storedClosedEnd)
	})
	if err != nil {
		t.Fatal(err)
	}
	if !storedClosedEnd.Equal(originalEnd) {
		t.Fatalf("closed activity end was overwritten: want %v, got %v", originalEnd, storedClosedEnd)
	}
}
