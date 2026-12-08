package autoshutdown

import (
	"database/sql"
	"regexp"
	"testing"

	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/autoshutdown"

	"github.com/DATA-DOG/go-sqlmock"
)

func newRepoWithMock(t *testing.T) (*Repository, sqlmock.Sqlmock, *sql.DB) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	return NewRepository(database.NewDbContext(db)), mock, db
}

func TestRepositoryGetSettingsDocumentFound(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetSettingsQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"setting_value"}).AddRow(`{"enabled":true}`))
	mock.ExpectRollback()

	document, found, err := repo.GetSettingsDocument()
	if err != nil || !found || document != `{"enabled":true}` {
		t.Fatalf("unexpected result: %q %v %v", document, found, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRepositoryGetSettingsDocumentMissing(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetSettingsQuery)).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	_, found, err := repo.GetSettingsDocument()
	if err != nil || found {
		t.Fatalf("expected clean miss, got found=%v err=%v", found, err)
	}
}

func TestRepositoryUpsertSettingsDocumentCommits(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(queries.UpsertSettingsQuery)).
		WithArgs(`{"enabled":true}`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	if err := repo.UpsertSettingsDocument(`{"enabled":true}`); err != nil {
		t.Fatalf("UpsertSettingsDocument: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRepositoryGetShutdownTimeMedian(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetShutdownTimeMedianQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"median_seconds", "sample_size"}).AddRow(10800.0, 5))
	mock.ExpectRollback()

	median, sample, err := repo.GetShutdownTimeMedian()
	if err != nil || median != 10800.0 || sample != 5 {
		t.Fatalf("unexpected median result: %v %v %v", median, sample, err)
	}
}

func TestRepositoryGetShutdownTimeMedianNullNoSamples(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetShutdownTimeMedianQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"median_seconds", "sample_size"}).AddRow(nil, 0))
	mock.ExpectRollback()

	median, sample, err := repo.GetShutdownTimeMedian()
	if err != nil || median != 0 || sample != 0 {
		t.Fatalf("expected zero median/sample, got %v %v %v", median, sample, err)
	}
}

func TestRepositoryGetRunningJobTypeFound(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetRunningJobTypeQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"type"}).AddRow("backup_run"))
	mock.ExpectRollback()

	jobType, isFound, err := repo.GetRunningJobType()
	if err != nil || !isFound || jobType != "backup_run" {
		t.Fatalf("unexpected result: %q %v %v", jobType, isFound, err)
	}
}

func TestRepositoryGetRunningJobTypeNone(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetRunningJobTypeQuery)).WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	_, isFound, err := repo.GetRunningJobType()
	if err != nil || isFound {
		t.Fatalf("expected not found without error, got %v %v", isFound, err)
	}
}

func TestRepositoryGetRunningJobTypeError(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetRunningJobTypeQuery)).WillReturnError(sql.ErrConnDone)
	mock.ExpectRollback()

	if _, _, err := repo.GetRunningJobType(); err == nil {
		t.Fatal("expected an error")
	}
}

func TestRepositoryHasActiveVideoPlayback(t *testing.T) {
	for _, expected := range []bool{true, false} {
		repo, mock, db := newRepoWithMock(t)

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(queries.HasActiveVideoPlaybackQuery)).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(expected))
		mock.ExpectRollback()

		isPlaying, err := repo.HasActiveVideoPlayback()
		db.Close()
		if err != nil || isPlaying != expected {
			t.Fatalf("expected %v, got %v %v", expected, isPlaying, err)
		}
	}
}

func TestRepositoryHasActiveVideoPlaybackError(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.HasActiveVideoPlaybackQuery)).WillReturnError(sql.ErrConnDone)
	mock.ExpectRollback()

	if _, err := repo.HasActiveVideoPlayback(); err == nil {
		t.Fatal("expected an error")
	}
}

func TestRepositoryHasActiveMusicPlayback(t *testing.T) {
	for _, expected := range []bool{true, false} {
		repo, mock, db := newRepoWithMock(t)

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(queries.HasActiveMusicPlaybackQuery)).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(expected))
		mock.ExpectRollback()

		isPlaying, err := repo.HasActiveMusicPlayback()
		db.Close()
		if err != nil || isPlaying != expected {
			t.Fatalf("expected %v, got %v %v", expected, isPlaying, err)
		}
	}
}

func TestRepositoryHasActiveMusicPlaybackError(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.HasActiveMusicPlaybackQuery)).WillReturnError(sql.ErrConnDone)
	mock.ExpectRollback()

	if _, err := repo.HasActiveMusicPlayback(); err == nil {
		t.Fatal("expected an error")
	}
}

func TestRepositoryGetLastFiredDayFound(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetLastFiredDayQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"setting_value"}).AddRow("2026-06-15"))
	mock.ExpectRollback()

	day, isFound, err := repo.GetLastFiredDay()
	if err != nil || !isFound || day != "2026-06-15" {
		t.Fatalf("unexpected result: %q %v %v", day, isFound, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRepositoryGetLastFiredDayNotFound(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetLastFiredDayQuery)).WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	_, isFound, err := repo.GetLastFiredDay()
	if err != nil || isFound {
		t.Fatalf("expected clean miss, got found=%v err=%v", isFound, err)
	}
}

func TestRepositoryGetLastFiredDayError(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetLastFiredDayQuery)).WillReturnError(sql.ErrConnDone)
	mock.ExpectRollback()

	if _, _, err := repo.GetLastFiredDay(); err == nil {
		t.Fatal("expected error")
	}
}

func TestRepositoryUpsertLastFiredDayCommits(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(queries.UpsertLastFiredDayQuery)).
		WithArgs("2026-06-15").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	if err := repo.UpsertLastFiredDay("2026-06-15"); err != nil {
		t.Fatalf("UpsertLastFiredDay: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRepositoryUpsertLastFiredDayError(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(queries.UpsertLastFiredDayQuery)).
		WithArgs("2026-06-15").
		WillReturnError(sql.ErrConnDone)
	mock.ExpectRollback()

	if err := repo.UpsertLastFiredDay("2026-06-15"); err == nil {
		t.Fatal("expected error")
	}
}
