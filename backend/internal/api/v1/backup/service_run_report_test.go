package backup

import (
	"errors"
	"testing"
	"time"

	"nas-go/api/internal/api/v1/storagerunreport"
	"nas-go/api/internal/worker/runfailure"
	"nas-go/api/pkg/i18n"
)

type fakeReportReader struct {
	report  storagerunreport.ReportModel
	isFound bool
	err     error
	kinds   []string
}

func (f *fakeReportReader) GetLastByKind(runKind string) (storagerunreport.ReportModel, bool, error) {
	f.kinds = append(f.kinds, runKind)
	return f.report, f.isFound, f.err
}

func TestLastRunReportWithoutReaderOrReportHasNoReport(t *testing.T) {
	withoutReader, err := newTestService(&fakeRepo{}).LastRunReport()
	if err != nil || withoutReader.HasReport {
		t.Fatalf("without reader: %+v %v", withoutReader, err)
	}

	service := newTestService(&fakeRepo{})
	service.SetRunReportReader(&fakeReportReader{})
	withoutReport, err := service.LastRunReport()
	if err != nil || withoutReport.HasReport || len(withoutReport.FailedItems) != 0 {
		t.Fatalf("without report: %+v %v", withoutReport, err)
	}
}

func TestLastRunReportTranslatesReasonsForTheRunKind(t *testing.T) {
	reader := &fakeReportReader{isFound: true, report: storagerunreport.ReportModel{
		Outcome:     storagerunreport.OutcomeCompletedWithFailures,
		Failures:    1,
		FailedItems: []runfailure.FailedItem{{Path: "/a.txt", ReasonKey: runfailure.ReasonNoSpace}},
	}}
	service := newTestService(&fakeRepo{})
	service.SetRunReportReader(reader)

	report, err := service.LastRunReport()

	if err != nil || !report.HasReport || len(report.FailedItems) != 1 {
		t.Fatalf("unexpected report: %+v %v", report, err)
	}
	if report.FailedItems[0].Reason != i18n.GetMessage(runfailure.ReasonNoSpace) {
		t.Fatalf("reason = %q", report.FailedItems[0].Reason)
	}
	if len(reader.kinds) != 1 || reader.kinds[0] != storagerunreport.RunKindBackup {
		t.Fatalf("kinds = %v", reader.kinds)
	}
}

func TestLastRunReportPropagatesReaderError(t *testing.T) {
	service := newTestService(&fakeRepo{})
	service.SetRunReportReader(&fakeReportReader{err: errors.New("boom")})

	if _, err := service.LastRunReport(); err == nil {
		t.Fatalf("expected error")
	}
}

func TestStatusNextRunAtIsNilWhenDisabled(t *testing.T) {
	status, err := newTestService(&fakeRepo{document: `{"enabled":false}`, hasDoc: true}).Status()
	if err != nil || status.NextRunAt != nil {
		t.Fatalf("expected nil next_run_at, got %v %v", status.NextRunAt, err)
	}
}

func TestStatusNextRunAtIsLastRunEndPlusInterval(t *testing.T) {
	endedAt := time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC)
	repo := &fakeRepo{
		document:   `{"enabled":true,"destination_path":"/mnt/backup","interval_hours":6}`,
		hasDoc:     true,
		hasLastRun: true,
		lastRun:    LastRunModel{JobID: 1, Status: "completed", CreatedAt: endedAt.Add(-time.Hour), EndedAt: &endedAt},
	}

	status, err := newTestService(repo).Status()

	if err != nil || status.NextRunAt == nil || !status.NextRunAt.Equal(endedAt.Add(6*time.Hour)) {
		t.Fatalf("next_run_at = %v err=%v", status.NextRunAt, err)
	}
}

func TestStatusNextRunAtIsNowWhenEnabledAndNeverRan(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	service := newTestService(&fakeRepo{document: `{"enabled":true,"destination_path":"/mnt/backup"}`, hasDoc: true})
	service.clock = func() time.Time { return now }

	status, err := service.Status()

	if err != nil || status.NextRunAt == nil || !status.NextRunAt.Equal(now) {
		t.Fatalf("next_run_at = %v err=%v", status.NextRunAt, err)
	}
}
