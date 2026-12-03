package diary

import (
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/diary"

	"github.com/DATA-DOG/go-sqlmock"
)

func newDiaryRepoWithMock(t *testing.T) (*Repository, sqlmock.Sqlmock, *sql.DB) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	return NewRepository(database.NewDbContext(db)), mock, db
}

func TestDiaryRepositoryBasics(t *testing.T) {
	repo, mock, db := newDiaryRepoWithMock(t)
	defer db.Close()
	now := time.Now()

	if repo.GetDbContext() == nil {
		t.Fatalf("expected db context")
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetDiaryQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "start_time", "end_time"}).
			AddRow(1, "d", "desc", now, nil))
	mock.ExpectRollback()
	out, err := repo.GetDiary(DiaryFilter{}, 1, 10)
	if err != nil || len(out.Items) != 1 {
		t.Fatalf("GetDiary failed len=%d err=%v", len(out.Items), err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestDiaryRepositoryCreateAndUpdate(t *testing.T) {
	repo, mock, db := newDiaryRepoWithMock(t)
	defer db.Close()
	now := time.Now()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.InsertDiaryQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(10))
	mock.ExpectCommit()
	err := repo.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		created, err := repo.CreateDiary(tx, DiaryModel{Name: "d", Description: "x", StartTime: now})
		if err != nil {
			return err
		}
		if created.ID != 10 {
			t.Fatalf("expected ID 10")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("CreateDiary failed: %v", err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(queries.UpdateDiaryQuery)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	err = repo.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		_, err := repo.UpdateDiary(tx, DiaryModel{ID: 10, Name: "d2", Description: "x2", StartTime: now})
		return err
	})
	if err != nil {
		t.Fatalf("UpdateDiary failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestDiaryRepositoryUpdateDiaryErrorBranches(t *testing.T) {
	repo, mock, db := newDiaryRepoWithMock(t)
	defer db.Close()
	now := time.Now()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(queries.UpdateDiaryQuery)).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectRollback()

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("failed to begin tx: %v", err)
	}
	_, err = repo.UpdateDiary(tx, DiaryModel{ID: 1, Name: "x", Description: "y", StartTime: now})
	if err == nil || !strings.Contains(err.Error(), "multiple rows affected") {
		t.Fatalf("expected multiple rows affected error, got %v", err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(queries.UpdateDiaryQuery)).
		WillReturnResult(sqlmock.NewErrorResult(errors.New("rows affected failed")))

	tx2, err := db.Begin()
	if err != nil {
		t.Fatalf("failed to begin tx2: %v", err)
	}
	defer tx2.Rollback()
	_, err = repo.UpdateDiary(tx2, DiaryModel{ID: 1, Name: "x", Description: "y", StartTime: now})
	if err == nil || !strings.Contains(err.Error(), "rows affected failed") {
		t.Fatalf("expected rows affected error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

var summaryColumns = []string{
	"name", "duration_seconds", "occurrences", "total_activities",
	"total_time_spent_seconds", "longest_activity_name", "longest_activity_duration_seconds",
}

func TestDiaryRepositoryGetSummaryScansActivitiesAndTotals(t *testing.T) {
	repo, mock, db := newDiaryRepoWithMock(t)
	defer db.Close()
	dayStart := time.Date(2034, 3, 5, 0, 0, 0, 0, time.Local)
	window := SummaryWindow{DayStart: dayStart, NextDayStart: dayStart.AddDate(0, 0, 1), Now: dayStart.Add(18 * time.Hour)}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetDaySummaryQuery)).
		WithArgs(window.DayStart, window.NextDayStart, window.Now).
		WillReturnRows(sqlmock.NewRows(summaryColumns).
			AddRow("Estudo", 7200, 2, 3, 10800, "Estudo", 3600).
			AddRow("Leitura", 3600, 1, 3, 10800, "Estudo", 3600))
	mock.ExpectRollback()

	summary, err := repo.GetSummary(window)
	if err != nil {
		t.Fatalf("GetSummary failed: %v", err)
	}
	if summary.TotalActivities != 3 || summary.TotalTimeSpentSeconds != 10800 {
		t.Fatalf("unexpected totals %+v", summary)
	}
	if len(summary.Activities) != 2 || summary.Activities[0] != (ActivityTimeSpent{Name: "Estudo", DurationSeconds: 7200, Occurrences: 2}) {
		t.Fatalf("unexpected activities %+v", summary.Activities)
	}
	if summary.LongestActivity == nil || summary.LongestActivity.Name != "Estudo" || summary.LongestActivity.DurationSeconds != 3600 {
		t.Fatalf("unexpected longest activity %+v", summary.LongestActivity)
	}
}

func TestDiaryRepositoryGetSummaryWithoutRowsReturnsEmptyDay(t *testing.T) {
	repo, mock, db := newDiaryRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetDaySummaryQuery)).
		WillReturnRows(sqlmock.NewRows(summaryColumns))
	mock.ExpectRollback()

	summary, err := repo.GetSummary(SummaryWindow{})
	if err != nil {
		t.Fatalf("expected empty day to succeed, got %v", err)
	}
	if summary.Activities == nil || len(summary.Activities) != 0 || summary.TotalActivities != 0 ||
		summary.TotalTimeSpentSeconds != 0 || summary.LongestActivity != nil {
		t.Fatalf("unexpected summary for empty day %+v", summary)
	}
}

func TestDiaryRepositoryGetSummaryQueryError(t *testing.T) {
	repo, mock, db := newDiaryRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetDaySummaryQuery)).WillReturnError(errors.New("query failed"))
	mock.ExpectRollback()

	if _, err := repo.GetSummary(SummaryWindow{}); err == nil {
		t.Fatalf("expected query error")
	}
}

func TestDiaryRepositoryGetDiaryErrorBranch(t *testing.T) {
	repo, mock, db := newDiaryRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetDiaryQuery)).
		WillReturnError(errors.New("query failed"))
	mock.ExpectRollback()

	_, err := repo.GetDiary(DiaryFilter{}, 1, 10)
	if err == nil || !strings.Contains(err.Error(), "falha ao obter diário") {
		t.Fatalf("expected wrapped get diary error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestDiaryRepositoryLockRunningActivity(t *testing.T) {
	repo, mock, db := newDiaryRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(queries.LockRunningActivityQuery)).
		WithArgs(diaryRunningActivityLockKey).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()

	err := repo.GetDbContext().QueryTx(func(tx *sql.Tx) error {
		return repo.LockRunningActivity(tx)
	})
	if err != nil {
		t.Fatalf("expected lock to succeed, got %v", err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(queries.LockRunningActivityQuery)).
		WillReturnError(errors.New("lock boom"))
	mock.ExpectRollback()
	err = repo.GetDbContext().QueryTx(func(tx *sql.Tx) error {
		return repo.LockRunningActivity(tx)
	})
	if err == nil {
		t.Fatalf("expected lock error")
	}
}

func TestDiaryRepositoryEndRunningActivities(t *testing.T) {
	repo, mock, db := newDiaryRepoWithMock(t)
	defer db.Close()
	endTime := time.Now()
	startTime := endTime.Add(-time.Hour)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.EndRunningActivitiesQuery)).
		WithArgs(endTime).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "start_time", "end_time"}).
			AddRow(4, "open", "desc", startTime, endTime))
	mock.ExpectRollback()

	var endedActivities []DiaryModel
	err := repo.GetDbContext().QueryTx(func(tx *sql.Tx) error {
		var endErr error
		endedActivities, endErr = repo.EndRunningActivities(tx, endTime)
		return endErr
	})
	if err != nil {
		t.Fatalf("expected end running to succeed, got %v", err)
	}
	if len(endedActivities) != 1 || endedActivities[0].ID != 4 || !endedActivities[0].EndTime.Valid || !endedActivities[0].EndTime.Time.Equal(endTime) {
		t.Fatalf("unexpected ended activities %+v", endedActivities)
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.EndRunningActivitiesQuery)).
		WillReturnError(errors.New("end boom"))
	mock.ExpectRollback()
	err = repo.GetDbContext().QueryTx(func(tx *sql.Tx) error {
		_, endErr := repo.EndRunningActivities(tx, endTime)
		return endErr
	})
	if err == nil {
		t.Fatalf("expected end running error")
	}
}

func TestDiaryRepositoryGetDiaryByID(t *testing.T) {
	repo, mock, db := newDiaryRepoWithMock(t)
	defer db.Close()
	startedAt := time.Date(2033, 1, 2, 3, 0, 0, 0, time.UTC)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetDiaryByIDQuery)).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "start_time", "end_time"}).
			AddRow(7, "found", "text", startedAt, nil))
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetDiaryByIDQuery)).
		WithArgs(8).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetDiaryByIDQuery)).
		WithArgs(9).
		WillReturnError(errors.New("query failed"))
	mock.ExpectRollback()

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer tx.Rollback()

	found, err := repo.GetDiaryByID(tx, 7)
	if err != nil || found.ID != 7 || found.Name != "found" || found.EndTime.Valid || !found.StartTime.Equal(startedAt) {
		t.Fatalf("unexpected found activity %+v err=%v", found, err)
	}
	if _, err := repo.GetDiaryByID(tx, 8); !errors.Is(err, ErrDiaryNotFound) {
		t.Fatalf("expected ErrDiaryNotFound, got %v", err)
	}
	if _, err := repo.GetDiaryByID(tx, 9); err == nil || errors.Is(err, ErrDiaryNotFound) {
		t.Fatalf("expected a plain repository error, got %v", err)
	}
}
