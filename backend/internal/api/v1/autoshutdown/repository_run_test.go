package autoshutdown

import (
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	queries "nas-go/api/pkg/database/queries/autoshutdown"

	"github.com/DATA-DOG/go-sqlmock"
)

var runColumns = []string{"occurrence_day", "scheduled_at", "outcome", "reason_key", "issued_at", "failure_notified_at"}

func TestRepositoryUpsertRunExecutesWithRecordFields(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()
	scheduledAt := time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	issuedAt := scheduledAt.Add(time.Minute)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(queries.UpsertRunQuery)).
		WithArgs("2026-12-18", scheduledAt, recordedShutdownIssued, "", &issuedAt).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	record := RunRecord{Occurrence: Occurrence{Day: "2026-12-18", ScheduledAt: scheduledAt}, Outcome: recordedShutdownIssued, IssuedAt: &issuedAt}
	if err := repo.UpsertRun(record); err != nil {
		t.Fatalf("UpsertRun: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRepositoryInsertRunIfAbsentWrapsError(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(queries.InsertRunIfAbsentQuery)).WillReturnError(errors.New("boom"))
	mock.ExpectRollback()

	if err := repo.InsertRunIfAbsent(RunRecord{}); err == nil {
		t.Fatal("expected an error")
	}
}

func TestRepositoryGetRunMapsRowAndNullableColumns(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()
	scheduledAt := time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	notifiedAt := scheduledAt.Add(40 * time.Minute)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetRunQuery)).WithArgs("2026-12-18").
		WillReturnRows(sqlmock.NewRows(runColumns).AddRow("2026-12-18", scheduledAt, recordedPostponed, "AUTO_SHUTDOWN_POSTPONED_BACKUP", nil, notifiedAt))
	mock.ExpectRollback()

	record, isFound, err := repo.GetRun("2026-12-18")

	if err != nil || !isFound || record.Outcome != recordedPostponed || record.ReasonKey != "AUTO_SHUTDOWN_POSTPONED_BACKUP" {
		t.Fatalf("unexpected record %+v found=%v err=%v", record, isFound, err)
	}
	if record.IssuedAt != nil || record.FailureNotifiedAt == nil || !record.FailureNotifiedAt.Equal(notifiedAt) {
		t.Fatalf("unexpected nullable columns %+v", record)
	}
}

func TestRepositoryGetRunMissingRow(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetRunQuery)).WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	if _, isFound, err := repo.GetRun("2026-12-18"); err != nil || isFound {
		t.Fatalf("expected a clean miss, got found=%v err=%v", isFound, err)
	}
}

func TestRepositoryGetLastConcludedRunWrapsError(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetLastConcludedRunQuery)).WillReturnError(errors.New("boom"))
	mock.ExpectRollback()

	if _, _, err := repo.GetLastConcludedRun(time.Now()); err == nil {
		t.Fatal("expected an error")
	}
}

func TestRepositoryMarkRunFailureNotifiedExecutes(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()
	notifiedAt := time.Date(2026, 12, 18, 3, 40, 0, 0, time.UTC)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(queries.MarkRunFailureNotifiedQuery)).WithArgs("2026-12-18", notifiedAt).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if err := repo.MarkRunFailureNotified("2026-12-18", notifiedAt); err != nil {
		t.Fatalf("MarkRunFailureNotified: %v", err)
	}
}

func TestRepositoryMarkRunFailureNotifiedWrapsError(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(queries.MarkRunFailureNotifiedQuery)).WillReturnError(errors.New("boom"))
	mock.ExpectRollback()

	if err := repo.MarkRunFailureNotified("2026-12-18", time.Now()); err == nil {
		t.Fatal("expected an error")
	}
}

func TestRepositoryUpsertRunWrapsError(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(queries.UpsertRunQuery)).WillReturnError(errors.New("boom"))
	mock.ExpectRollback()

	if err := repo.UpsertRun(RunRecord{}); err == nil {
		t.Fatal("expected an error")
	}
}
