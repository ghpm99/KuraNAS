package queries

import _ "embed"

//go:embed full_scan_state.sql
var FullScanStateQuery string

//go:embed pending_stage_counts.sql
var PendingStageCountsQuery string
