package indexing

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/indexing"

	"github.com/DATA-DOG/go-sqlmock"
)

func newMockedRepository(t *testing.T) (*Repository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return NewRepository(database.NewDbContext(db)), mock
}

func TestGetFullScanStateMapsAllColumns(t *testing.T) {
	repository, mock := newMockedRepository(t)
	finishedAt := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.FullScanStateQuery)).WillReturnRows(
		sqlmock.NewRows([]string{"active_job_id", "last_finished_at", "last_finished_status"}).AddRow(9, finishedAt, "completed"))
	mock.ExpectCommit()

	state, err := repository.GetFullScanState()

	if err != nil {
		t.Fatal(err)
	}
	if *state.ActiveJobID != 9 || !state.LastFinishedAt.Equal(finishedAt) || *state.LastFinishedStatus != "completed" {
		t.Errorf("unexpected state: %+v", state)
	}
}

func TestGetFullScanStateKeepsNullsAsNil(t *testing.T) {
	repository, mock := newMockedRepository(t)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.FullScanStateQuery)).WillReturnRows(
		sqlmock.NewRows([]string{"active_job_id", "last_finished_at", "last_finished_status"}).AddRow(nil, nil, nil))
	mock.ExpectCommit()

	state, err := repository.GetFullScanState()

	if err != nil {
		t.Fatal(err)
	}
	if state.ActiveJobID != nil || state.LastFinishedAt != nil || state.LastFinishedStatus != nil {
		t.Errorf("expected all nil: %+v", state)
	}
}

func TestGetFullScanStateWrapsQueryError(t *testing.T) {
	repository, mock := newMockedRepository(t)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.FullScanStateQuery)).WillReturnError(errors.New("boom"))
	mock.ExpectRollback()

	if _, err := repository.GetFullScanState(); err == nil {
		t.Error("expected error")
	}
}

func TestCountPendingStagesMapsAllColumns(t *testing.T) {
	repository, mock := newMockedRepository(t)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.PendingStageCountsQuery)).WillReturnRows(
		sqlmock.NewRows([]string{"checksum", "metadata", "thumbnail", "document_text"}).AddRow(1, 2, 3, 4))
	mock.ExpectCommit()

	pendingStages, err := repository.CountPendingStages()

	if err != nil {
		t.Fatal(err)
	}
	if pendingStages != (PendingStagesDto{Checksum: 1, Metadata: 2, Thumbnail: 3, DocumentText: 4}) {
		t.Errorf("unexpected counts: %+v", pendingStages)
	}
}

func TestCountPendingStagesWrapsQueryError(t *testing.T) {
	repository, mock := newMockedRepository(t)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.PendingStageCountsQuery)).WillReturnError(errors.New("boom"))
	mock.ExpectRollback()

	if _, err := repository.CountPendingStages(); err == nil {
		t.Error("expected error")
	}
}
