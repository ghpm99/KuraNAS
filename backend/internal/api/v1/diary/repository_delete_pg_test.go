package diary

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
)

func TestDeleteActivityRemovesOnlyThatActivity_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_diary_it"))
	service := &Service{Repository: repository}
	startedAt := time.Date(2033, 3, 4, 9, 0, 0, 0, time.UTC)

	var deletedID, keptID int
	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec(`DELETE FROM activity_diary`); execErr != nil {
			return execErr
		}
		if scanErr := tx.QueryRow(
			`INSERT INTO activity_diary (name, description, start_time, end_time) VALUES ('to delete', '', $1, $2) RETURNING id`,
			startedAt, startedAt.Add(time.Hour),
		).Scan(&deletedID); scanErr != nil {
			return scanErr
		}
		return tx.QueryRow(
			`INSERT INTO activity_diary (name, description, start_time) VALUES ('kept', '', $1) RETURNING id`,
			startedAt.Add(2*time.Hour),
		).Scan(&keptID)
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(`DELETE FROM activity_diary WHERE id IN ($1, $2)`, deletedID, keptID)
			return execErr
		})
	})

	if err := service.DeleteActivity(deletedID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := service.DeleteActivity(deletedID); !errors.Is(err, ErrDiaryNotFound) {
		t.Fatalf("expected ErrDiaryNotFound on the second delete, got %v", err)
	}

	err = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		if _, getErr := repository.GetDiaryByID(tx, keptID); getErr != nil {
			return getErr
		}
		if _, getErr := repository.GetDiaryByID(tx, deletedID); !errors.Is(getErr, ErrDiaryNotFound) {
			t.Fatalf("expected the deleted activity to be gone, got %v", getErr)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
