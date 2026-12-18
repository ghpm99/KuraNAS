package autoshutdown

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
)

func newRunRepository(t *testing.T) *Repository {
	t.Helper()
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_autoshutdown_it"))
	clearRuns(t, repository)
	t.Cleanup(func() { clearRuns(t, repository) })
	return repository
}

func clearRuns(t *testing.T, repository *Repository) {
	t.Helper()
	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`DELETE FROM auto_shutdown_run`)
		return execErr
	})
	if err != nil {
		t.Fatal(err)
	}
}

func runOn(day string, scheduledAt time.Time, outcome string) RunRecord {
	return RunRecord{Occurrence: Occurrence{Day: day, ScheduledAt: scheduledAt}, Outcome: outcome}
}

func TestUpsertRunKeepsFailureNotificationAndLastOutcomeWins_Postgres(t *testing.T) {
	repository := newRunRepository(t)
	scheduledAt := time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	issuedAt := scheduledAt.Add(time.Minute)

	first := runOn("2026-12-18", scheduledAt, recordedPostponed)
	first.ReasonKey = "AUTO_SHUTDOWN_POSTPONED_BACKUP"
	if err := repository.UpsertRun(first); err != nil {
		t.Fatal(err)
	}
	notifiedAt := scheduledAt.Add(40 * time.Minute)
	if err := repository.MarkRunFailureNotified("2026-12-18", notifiedAt); err != nil {
		t.Fatal(err)
	}
	second := runOn("2026-12-18", scheduledAt, recordedShutdownIssued)
	second.IssuedAt = &issuedAt
	if err := repository.UpsertRun(second); err != nil {
		t.Fatal(err)
	}

	record, isFound, err := repository.GetRun("2026-12-18")
	if err != nil || !isFound {
		t.Fatalf("expected the row, got found=%v err=%v", isFound, err)
	}
	if record.Outcome != recordedShutdownIssued || record.ReasonKey != "" || record.IssuedAt == nil || !record.IssuedAt.Equal(issuedAt) {
		t.Fatalf("expected the last outcome to win, got %+v", record)
	}
	if record.FailureNotifiedAt == nil || !record.FailureNotifiedAt.Equal(notifiedAt) || record.Occurrence.Day != "2026-12-18" {
		t.Fatalf("expected the notification mark kept, got %+v", record)
	}
}

func TestInsertRunIfAbsentDoesNotOverwrite_Postgres(t *testing.T) {
	repository := newRunRepository(t)
	scheduledAt := time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)

	if err := repository.UpsertRun(runOn("2026-12-18", scheduledAt, recordedCommandFailed)); err != nil {
		t.Fatal(err)
	}
	if err := repository.InsertRunIfAbsent(runOn("2026-12-18", scheduledAt, recordedNotEvaluated)); err != nil {
		t.Fatal(err)
	}
	if err := repository.InsertRunIfAbsent(runOn("2026-12-19", scheduledAt.AddDate(0, 0, 1), recordedNotEvaluated)); err != nil {
		t.Fatal(err)
	}

	kept, _, _ := repository.GetRun("2026-12-18")
	inserted, isInserted, _ := repository.GetRun("2026-12-19")
	if kept.Outcome != recordedCommandFailed || !isInserted || inserted.Outcome != recordedNotEvaluated {
		t.Fatalf("unexpected rows kept=%+v inserted=%+v found=%v", kept, inserted, isInserted)
	}
}

func TestGetLastConcludedRunIgnoresNotYetConcluded_Postgres(t *testing.T) {
	repository := newRunRepository(t)
	older := time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	_ = repository.UpsertRun(runOn("2026-12-10", older, recordedCancelled))
	_ = repository.UpsertRun(runOn("2026-12-18", newer, recordedCommandFailed))

	concluded, isFound, err := repository.GetLastConcludedRun(newer.Add(-time.Second))
	if err != nil || !isFound || concluded.Occurrence.Day != "2026-12-10" {
		t.Fatalf("expected the older row, got %+v found=%v err=%v", concluded, isFound, err)
	}
	latest, _, _ := repository.GetLastConcludedRun(newer)
	if latest.Occurrence.Day != "2026-12-18" {
		t.Fatalf("expected the newer row at the boundary, got %+v", latest)
	}
	if _, isFound, _ := repository.GetLastConcludedRun(older.Add(-time.Hour)); isFound {
		t.Fatal("expected nothing before the first row")
	}
}

func TestRunOutcomeCheckConstraintRejectsUnknownOutcome_Postgres(t *testing.T) {
	repository := newRunRepository(t)

	err := repository.UpsertRun(runOn("2026-12-18", time.Now(), "exploded"))

	if err == nil {
		t.Fatal("expected the CHECK constraint to reject the outcome")
	}
}
