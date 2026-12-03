package diary

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
	"nas-go/api/pkg/utils"
)

func TestGetDiaryFiltersByStartDay_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_diary_it"))
	day := time.Date(2033, 4, 5, 0, 0, 0, 0, time.UTC)

	insertedIDs := map[string]int{}
	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec(`DELETE FROM activity_diary`); execErr != nil {
			return execErr
		}
		startsByName := map[string]time.Time{
			"previous day late": day.Add(-time.Minute),
			"day midnight":      day,
			"day last minute":   day.Add(24*time.Hour - time.Minute),
			"next day midnight": day.Add(24 * time.Hour),
		}
		for activityName, startTime := range startsByName {
			var insertedID int
			if scanErr := tx.QueryRow(
				`INSERT INTO activity_diary (name, description, start_time, end_time) VALUES ($1, '', $2, $3) RETURNING id`,
				activityName, startTime, startTime.Add(time.Minute),
			).Scan(&insertedID); scanErr != nil {
				return scanErr
			}
			insertedIDs[activityName] = insertedID
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(`DELETE FROM activity_diary WHERE start_time BETWEEN $1 AND $2`, day.Add(-time.Hour), day.Add(25*time.Hour))
			return execErr
		})
	})

	filter := DiaryFilter{
		StartedFrom:   utils.Optional[time.Time]{HasValue: true, Value: day},
		StartedBefore: utils.Optional[time.Time]{HasValue: true, Value: day.Add(24 * time.Hour)},
	}
	listed, err := repository.GetDiary(filter, 1, 50)
	if err != nil {
		t.Fatal(err)
	}

	listedNames := []string{}
	for _, activity := range listed.Items {
		listedNames = append(listedNames, activity.Name)
	}
	if len(listedNames) != 2 || listedNames[0] != "day last minute" || listedNames[1] != "day midnight" {
		t.Fatalf("expected only the day's activities newest first, got %v", listedNames)
	}
}
