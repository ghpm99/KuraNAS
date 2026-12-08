package jobs

import (
	"database/sql"
	"time"

	"nas-go/api/pkg/database"
	"nas-go/api/pkg/utils"
)

type RepositoryInterface interface {
	GetDbContext() *database.DbContext
	CreateJob(tx *sql.Tx, job JobModel) (JobModel, error)
	CreateStep(tx *sql.Tx, step StepModel) (StepModel, error)
	GetJobByID(id int) (JobModel, error)
	ListJobs(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobModel], error)
	GetStepsByJobID(jobID int) ([]StepModel, error)
	GetStepsByJobIDs(jobIDs []int) (map[int][]StepModel, error)
	UpdateJobExecution(tx *sql.Tx, jobID int, status string, startedAt *time.Time, endedAt *time.Time, cancelRequested *bool, lastError *string) (bool, error)
	CancelActiveJob(jobID int) (bool, error)
	UpdateStepExecution(tx *sql.Tx, stepID int, status string, progress int, attempts int, startedAt *time.Time, endedAt *time.Time, lastError *string) (bool, error)
	ClaimJob(tx *sql.Tx, jobID int, expectedStatus string, startedAt time.Time) (bool, error)
	ClaimStep(tx *sql.Tx, stepID int, expectedStatus string, attempts int, startedAt time.Time) (bool, error)
	DeferStepForTimeout(tx *sql.Tx, stepID int, attempts int, lastError string) (bool, error)
	RequeueJob(tx *sql.Tx, jobID int) (bool, error)
	RecoverInterruptedWork(tx *sql.Tx) (int64, int64, error)
	DeleteExpiredFinishedJobs() (int64, error)
	HasPendingJobForPath(path string) (bool, error)
	FindPendingReindexJobID(reindexKey string) (int, bool, error)
	CountActiveJobs() (ActiveJobsCountModel, error)
}

// FolderPathResolver resolves the absolute paths of folders by id in one
// query. Ids that do not exist or are deleted are absent from the result.
type FolderPathResolver interface {
	GetPathsByFileIDs(fileIDs []int) (map[int]string, error)
}

// ResultEntityResolver resolves, in one query each, the entities created for
// jobs by id. Jobs without an entity are absent from the result.
type ResultEntityResolver interface {
	GetTakeoutImportIDsByJobIDs(jobIDs []int) (map[int]int, error)
	GetIngestDownloadIDsByJobIDs(jobIDs []int) (map[int]int, error)
}

// PendingJobFinder locates a queued or running job of the given type and scope.
type PendingJobFinder interface {
	FindPendingJobIDByTypeAndScope(jobType string, scope []byte) (int, bool, error)
}

// JobRetryLauncher queues a new job repeating the work of a failed one and
// returns its id. When an identical job is already queued or running, it
// returns that job's id instead of creating another.
type JobRetryLauncher interface {
	LaunchRetry(failedJob JobModel, failedSteps []StepModel) (newJobID int, err error)
}

type ServiceInterface interface {
	GetJobByID(id int) (JobDto, error)
	ListJobs(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobDto], error)
	GetStepsByJobID(jobID int) ([]StepDto, error)
	CancelJob(jobID int) error
	RetryJob(jobID int) (JobDto, error)
	CountActiveJobs() (ActiveJobsCountDto, error)
}

type JobFilter struct {
	Status   utils.Optional[string]
	Type     utils.Optional[string]
	Priority utils.Optional[string]

	IsChronological bool
	IsAscending     bool
}
