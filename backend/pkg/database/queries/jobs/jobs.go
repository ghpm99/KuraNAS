package queries

import (
	_ "embed"
)

//go:embed insert_job.sql
var InsertJobQuery string

//go:embed insert_step.sql
var InsertStepQuery string

//go:embed get_job_by_id.sql
var GetJobByIDQuery string

//go:embed list_jobs.sql
var ListJobsQuery string

//go:embed get_steps_by_job_id.sql
var GetStepsByJobIDQuery string

//go:embed list_steps_by_job_ids.sql
var ListStepsByJobIDsQuery string

//go:embed update_job_execution.sql
var UpdateJobExecutionQuery string

//go:embed cancel_job.sql
var CancelJobQuery string

//go:embed update_step_execution.sql
var UpdateStepExecutionQuery string

//go:embed defer_step_timeout.sql
var DeferStepTimeoutQuery string

//go:embed requeue_job.sql
var RequeueJobQuery string

//go:embed recover_interrupted_steps.sql
var RecoverInterruptedStepsQuery string

//go:embed recover_interrupted_jobs.sql
var RecoverInterruptedJobsQuery string

//go:embed has_pending_job_for_path.sql
var HasPendingJobForPathQuery string

//go:embed find_pending_reindex_job.sql
var FindPendingReindexJobQuery string

//go:embed find_pending_job_by_type_and_scope.sql
var FindPendingJobByTypeAndScopeQuery string

//go:embed delete_expired_finished_jobs.sql
var DeleteExpiredFinishedJobsQuery string

//go:embed list_takeout_import_ids_by_job_ids.sql
var ListTakeoutImportIDsByJobIDsQuery string

//go:embed list_ingest_download_ids_by_job_ids.sql
var ListIngestDownloadIDsByJobIDsQuery string

//go:embed claim_job.sql
var ClaimJobQuery string

//go:embed claim_step.sql
var ClaimStepQuery string

//go:embed count_active_jobs.sql
var CountActiveJobsQuery string
