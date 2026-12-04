package storagerunreport

import (
	"testing"
	"time"

	"nas-go/api/internal/worker/runfailure"
	"nas-go/api/pkg/i18n"
)

func TestNewLastRunReportDtoWithoutReportIsEmpty(t *testing.T) {
	dto := NewLastRunReportDto(ReportModel{}, false)
	if dto.HasReport || dto.Outcome != "" || dto.StartedAt != nil || dto.FailedItems == nil || len(dto.FailedItems) != 0 {
		t.Fatalf("unexpected empty dto: %+v", dto)
	}
}

func TestNewLastRunReportDtoTranslatesReasonsAndMeasuresDuration(t *testing.T) {
	startedAt := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	report := ReportModel{
		Outcome:     OutcomeCompletedWithFailures,
		StartedAt:   startedAt,
		EndedAt:     startedAt.Add(90 * time.Second),
		Copied:      4,
		Failures:    1,
		FailedItems: []runfailure.FailedItem{{Path: "/a.txt", ReasonKey: runfailure.ReasonPermissionDenied}},
	}

	dto := NewLastRunReportDto(report, true)

	if !dto.HasReport || dto.DurationMs != 90000 || dto.Copied != 4 || dto.Failures != 1 {
		t.Fatalf("unexpected dto: %+v", dto)
	}
	if len(dto.FailedItems) != 1 || dto.FailedItems[0].Path != "/a.txt" {
		t.Fatalf("failed items = %+v", dto.FailedItems)
	}
	if dto.FailedItems[0].Reason != i18n.GetMessage(runfailure.ReasonPermissionDenied) {
		t.Fatalf("reason = %q", dto.FailedItems[0].Reason)
	}
}

func TestOutcomeFor(t *testing.T) {
	if OutcomeFor(true, 0) != OutcomeFailed || OutcomeFor(false, 2) != OutcomeCompletedWithFailures || OutcomeFor(false, 0) != OutcomeCompleted {
		t.Fatalf("unexpected outcome classification")
	}
}
