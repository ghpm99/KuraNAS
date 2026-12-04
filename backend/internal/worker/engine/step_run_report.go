package engine

import (
	"nas-go/api/internal/api/v1/storagerunreport"
	"nas-go/api/internal/worker/runfailure"
	"nas-go/api/pkg/applog"
)

func recordRunReport(context *WorkerContext, report storagerunreport.ReportModel) {
	if context.RunReportRecorder == nil {
		return
	}
	if err := context.RunReportRecorder.Insert(report); err != nil {
		applog.ErrorWithStack("storage run report: persist failed", err, "run_kind", report.RunKind, "job_id", report.JobID)
	}
}

func abortedRunFailedItems(runErr error) []runfailure.FailedItem {
	return runfailure.Append(nil, "", runErr)
}
