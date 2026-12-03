package diary

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
)

func TestFindOverlappingActivityBoundaries_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_diary_it"))
	dayStart := time.Date(2033, 2, 3, 0, 0, 0, 0, time.UTC)
	at := func(hour int, minute int) time.Time {
		return dayStart.Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute)
	}
	now := at(18, 0)

	var endedID, runningID int
	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec(`DELETE FROM activity_diary`); execErr != nil {
			return execErr
		}
		if scanErr := tx.QueryRow(
			`INSERT INTO activity_diary (name, description, start_time, end_time) VALUES ('ended', '', $1, $2) RETURNING id`,
			at(9, 0), at(10, 0),
		).Scan(&endedID); scanErr != nil {
			return scanErr
		}
		return tx.QueryRow(
			`INSERT INTO activity_diary (name, description, start_time) VALUES ('running', '', $1) RETURNING id`,
			at(11, 0),
		).Scan(&runningID)
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(`DELETE FROM activity_diary WHERE id IN ($1, $2)`, endedID, runningID)
			return execErr
		})
	})

	cases := []struct {
		name               string
		period             ActivityPeriod
		expectedConflictID int
	}{
		{"inside the ended activity", ActivityPeriod{ActivityID: 0, StartTime: at(9, 30), EffectiveEnd: at(9, 45), Now: now}, endedID},
		{"touching both boundaries", ActivityPeriod{ActivityID: 0, StartTime: at(10, 0), EffectiveEnd: at(11, 0), Now: now}, 0},
		{"after the running activity started", ActivityPeriod{ActivityID: 0, StartTime: at(12, 0), EffectiveEnd: at(12, 30), Now: now}, runningID},
		{"second running activity", ActivityPeriod{ActivityID: 0, StartTime: at(17, 0), EffectiveEnd: now, Now: now}, runningID},
		{"the edited activity itself", ActivityPeriod{ActivityID: endedID, StartTime: at(9, 0), EffectiveEnd: at(10, 0), Now: now}, 0},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var conflictingActivity DiaryModel
			var hasConflict bool
			err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
				var findErr error
				conflictingActivity, hasConflict, findErr = repository.FindOverlappingActivity(tx, testCase.period)
				return findErr
			})
			if err != nil {
				t.Fatal(err)
			}
			if testCase.expectedConflictID == 0 && hasConflict {
				t.Fatalf("expected no conflict, got %+v", conflictingActivity)
			}
			if testCase.expectedConflictID != 0 && conflictingActivity.ID != testCase.expectedConflictID {
				t.Fatalf("expected conflict with %d, got %+v (has=%v)", testCase.expectedConflictID, conflictingActivity, hasConflict)
			}
		})
	}
}
