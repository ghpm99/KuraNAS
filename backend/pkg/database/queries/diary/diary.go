package queries

import (
	_ "embed"
)

//go:embed get_diary.sql
var GetDiaryQuery string

//go:embed insert_diary.sql
var InsertDiaryQuery string

//go:embed get_diary_by_id.sql
var GetDiaryByIDQuery string

//go:embed update_diary.sql
var UpdateDiaryQuery string

//go:embed day_summary.sql
var GetDaySummaryQuery string

//go:embed lock_running_activity.sql
var LockRunningActivityQuery string

//go:embed end_running_activities.sql
var EndRunningActivitiesQuery string

//go:embed find_overlapping_activity.sql
var FindOverlappingActivityQuery string

//go:embed delete_diary.sql
var DeleteDiaryQuery string

//go:embed recent_activity_names.sql
var RecentActivityNamesQuery string
