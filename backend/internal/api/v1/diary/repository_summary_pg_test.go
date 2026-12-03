package diary

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
)

type seededActivity struct {
	name  string
	start time.Time
	end   *time.Time
}

func seedActivities(t *testing.T, repository *Repository, activities []seededActivity) {
	t.Helper()
	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec(`DELETE FROM activity_diary`); execErr != nil {
			return execErr
		}
		for _, activity := range activities {
			var endTime sql.NullTime
			if activity.end != nil {
				endTime = sql.NullTime{Time: *activity.end, Valid: true}
			}
			if _, execErr := tx.Exec(
				`INSERT INTO activity_diary (name, description, start_time, end_time) VALUES ($1, '', $2, $3)`,
				activity.name, activity.start, endTime,
			); execErr != nil {
				return execErr
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(`DELETE FROM activity_diary`)
			return execErr
		})
	})
}

func TestGetSummaryAggregatesTheRequestedDay_Postgres(t *testing.T) {
	previousLocation := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = previousLocation })

	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_diary_it"))
	dayStart := time.Date(2034, 5, 10, 0, 0, 0, 0, time.Local)
	at := func(hour int) time.Time { return dayStart.Add(time.Duration(hour) * time.Hour) }
	endingAt := func(hour int) *time.Time {
		endTime := at(hour)
		return &endTime
	}
	window := SummaryWindow{DayStart: dayStart, NextDayStart: startOfFollowingDay(dayStart), Now: at(18)}

	t.Run("three activities in the same day are summed", func(t *testing.T) {
		seedActivities(t, repository, []seededActivity{
			{"Reuniao", at(9), endingAt(10)},
			{"Codigo", at(11), endingAt(13)},
			{"Leitura", at(15), endingAt(16)},
		})

		summary, err := repository.GetSummary(window)
		if err != nil {
			t.Fatal(err)
		}
		if summary.TotalActivities != 3 || summary.TotalTimeSpentSeconds != 4*3600 {
			t.Fatalf("unexpected totals %+v", summary)
		}
		if len(summary.Activities) != 3 || summary.Activities[0].Name != "Codigo" {
			t.Fatalf("unexpected activities %+v", summary.Activities)
		}
		if summary.LongestActivity == nil || summary.LongestActivity.Name != "Codigo" || summary.LongestActivity.DurationSeconds != 2*3600 {
			t.Fatalf("unexpected longest activity %+v", summary.LongestActivity)
		}
	})

	t.Run("same name with different casing and spaces becomes one item", func(t *testing.T) {
		seedActivities(t, repository, []seededActivity{
			{"Estudo", at(9), endingAt(10)},
			{" estudo ", at(11), endingAt(13)},
		})

		summary, err := repository.GetSummary(window)
		if err != nil {
			t.Fatal(err)
		}
		if summary.TotalActivities != 2 || len(summary.Activities) != 1 {
			t.Fatalf("unexpected summary %+v", summary)
		}
		grouped := summary.Activities[0]
		if grouped.Occurrences != 2 || grouped.DurationSeconds != 3*3600 || grouped.Name != " estudo " {
			t.Fatalf("unexpected grouped activity %+v", grouped)
		}
	})

	t.Run("activity crossing midnight counts only the part inside the day", func(t *testing.T) {
		previousDayNight := at(0).Add(-1 * time.Hour)
		seedActivities(t, repository, []seededActivity{{"Plantao", previousDayNight, endingAt(1)}})

		summary, err := repository.GetSummary(window)
		if err != nil {
			t.Fatal(err)
		}
		if summary.TotalActivities != 1 || summary.TotalTimeSpentSeconds != 3600 {
			t.Fatalf("unexpected summary %+v", summary)
		}
	})

	t.Run("running activity counts until now", func(t *testing.T) {
		seedActivities(t, repository, []seededActivity{{"Em andamento", at(17), nil}})

		summary, err := repository.GetSummary(window)
		if err != nil {
			t.Fatal(err)
		}
		if summary.TotalActivities != 1 || summary.TotalTimeSpentSeconds != 3600 {
			t.Fatalf("unexpected summary %+v", summary)
		}
	})

	t.Run("empty day returns zero totals and no activities", func(t *testing.T) {
		seedActivities(t, repository, nil)

		summary, err := repository.GetSummary(window)
		if err != nil {
			t.Fatal(err)
		}
		if summary.TotalActivities != 0 || summary.TotalTimeSpentSeconds != 0 ||
			summary.Activities == nil || len(summary.Activities) != 0 || summary.LongestActivity != nil {
			t.Fatalf("unexpected summary %+v", summary)
		}
	})
}
