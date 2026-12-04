package queries

import (
	_ "embed"
)

//go:embed insert_storage_run_report.sql
var InsertStorageRunReportQuery string

//go:embed get_last_storage_run_report.sql
var GetLastStorageRunReportQuery string
