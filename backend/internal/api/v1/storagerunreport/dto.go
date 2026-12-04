package storagerunreport

import (
	"time"

	"nas-go/api/pkg/i18n"
)

// FailedItemDto is one path a run could not process, with the reason already
// translated for the client.
type FailedItemDto struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// LastRunReportDto is the response of GET /backup/last-run-report and
// GET /tiering/last-run-report.
type LastRunReportDto struct {
	HasReport   bool            `json:"has_report"`
	Outcome     string          `json:"outcome"`
	StartedAt   *time.Time      `json:"started_at"`
	EndedAt     *time.Time      `json:"ended_at"`
	DurationMs  int64           `json:"duration_ms"`
	Copied      int             `json:"copied"`
	Versioned   int             `json:"versioned"`
	Purged      int             `json:"purged"`
	Demoted     int             `json:"demoted"`
	Promoted    int             `json:"promoted"`
	Failures    int             `json:"failures"`
	FailedItems []FailedItemDto `json:"failed_items"`
}

// NewLastRunReportDto converts the latest stored report of a kind; isFound
// false yields the empty report.
func NewLastRunReportDto(report ReportModel, isFound bool) LastRunReportDto {
	if !isFound {
		return LastRunReportDto{FailedItems: []FailedItemDto{}}
	}

	failedItems := make([]FailedItemDto, 0, len(report.FailedItems))
	for _, failedItem := range report.FailedItems {
		failedItems = append(failedItems, FailedItemDto{
			Path:   failedItem.Path,
			Reason: i18n.GetMessage(failedItem.ReasonKey),
		})
	}

	return LastRunReportDto{
		HasReport:   true,
		Outcome:     report.Outcome,
		StartedAt:   &report.StartedAt,
		EndedAt:     &report.EndedAt,
		DurationMs:  report.EndedAt.Sub(report.StartedAt).Milliseconds(),
		Copied:      report.Copied,
		Versioned:   report.Versioned,
		Purged:      report.Purged,
		Demoted:     report.Demoted,
		Promoted:    report.Promoted,
		Failures:    report.Failures,
		FailedItems: failedItems,
	}
}
