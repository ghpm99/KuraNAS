package diary

import (
	"database/sql"
	"strings"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
)

func TestRecentActivityNamesAreDistinctNewestFirstAndLiteral_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_diary_it"))
	service := &Service{Repository: repository}
	firstStart := time.Date(2034, 5, 6, 8, 0, 0, 0, time.UTC)

	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec(`DELETE FROM activity_diary`); execErr != nil {
			return execErr
		}
		for position, activityName := range []string{"estudo", "Reunião", "100% foco", "Estudo", "100x foco"} {
			startTime := firstStart.Add(time.Duration(position) * time.Hour)
			if _, execErr := tx.Exec(
				`INSERT INTO activity_diary (name, description, start_time, end_time) VALUES ($1, '', $2, $3)`,
				activityName, startTime, startTime.Add(time.Minute),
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
			_, execErr := tx.Exec(`DELETE FROM activity_diary WHERE start_time >= $1`, firstStart)
			return execErr
		})
	})

	allNames, err := service.GetRecentActivityNames("")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(allNames.Names, "|") != "100x foco|Estudo|100% foco|Reunião" {
		t.Fatalf("expected distinct names newest first with the latest spelling, got %v", allNames.Names)
	}

	literalPercent, err := service.GetRecentActivityNames("100%")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(literalPercent.Names, "|") != "100% foco" {
		t.Fatalf("expected %% to match literally, got %v", literalPercent.Names)
	}

	caseInsensitive, err := service.GetRecentActivityNames("REUN")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(caseInsensitive.Names, "|") != "Reunião" {
		t.Fatalf("expected a case-insensitive match, got %v", caseInsensitive.Names)
	}
}
