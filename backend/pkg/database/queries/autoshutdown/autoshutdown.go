package queries

import (
	_ "embed"
)

//go:embed get_settings.sql
var GetSettingsQuery string

//go:embed upsert_settings.sql
var UpsertSettingsQuery string

//go:embed get_shutdown_time_median.sql
var GetShutdownTimeMedianQuery string

//go:embed get_running_job_type.sql
var GetRunningJobTypeQuery string

//go:embed has_active_video_playback.sql
var HasActiveVideoPlaybackQuery string

//go:embed has_active_music_playback.sql
var HasActiveMusicPlaybackQuery string

//go:embed get_last_fired_day.sql
var GetLastFiredDayQuery string

//go:embed upsert_last_fired_day.sql
var UpsertLastFiredDayQuery string

//go:embed upsert_run.sql
var UpsertRunQuery string

//go:embed insert_run_if_absent.sql
var InsertRunIfAbsentQuery string

//go:embed get_run.sql
var GetRunQuery string

//go:embed get_last_concluded_run.sql
var GetLastConcludedRunQuery string

//go:embed mark_run_failure_notified.sql
var MarkRunFailureNotifiedQuery string
