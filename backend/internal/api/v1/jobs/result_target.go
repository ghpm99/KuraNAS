package jobs

import (
	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/internal/worker/job"
	"nas-go/api/pkg/applog"
)

type resultEntityIDs struct {
	takeoutImportsByJobID  map[int]int
	ingestDownloadsByJobID map[int]int
}

var screenByJobType = map[job.JobType]notifications.NotificationScreenID{
	job.JobTypeBackupRun:     notifications.NotificationScreenBackup,
	job.JobTypeTierMigration: notifications.NotificationScreenTiering,
	job.JobTypeStartupScan:   notifications.NotificationScreenIndexing,
	job.JobTypeReindexFolder: notifications.NotificationScreenIndexing,
}

func jobResultTarget(jobModel JobModel, scope JobScopeDto, entityIDs resultEntityIDs) *notifications.NotificationTarget {
	jobType := job.JobType(jobModel.Type)
	if screenID, isScreenJob := screenByJobType[jobType]; isScreenJob {
		return notifications.ScreenTargetOrNil(screenID)
	}
	switch jobType {
	case job.JobTypeTakeoutImport:
		return notifications.EntityTargetForID(notifications.NotificationTargetTakeoutImport, entityIDs.takeoutImportsByJobID[jobModel.ID])
	case job.JobTypeRemoteFetch:
		return notifications.EntityTargetForID(notifications.NotificationTargetIngestDownload, entityIDs.ingestDownloadsByJobID[jobModel.ID])
	case job.JobTypeCaptureProcess:
		return notifications.EntityTargetForID(notifications.NotificationTargetCapture, scopeNumber(scope, "capture_id"))
	}
	return nil
}

func scopeNumber(scope JobScopeDto, key string) int {
	number, isNumber := scope[key].(float64)
	if !isNumber {
		return 0
	}
	return int(number)
}

func (s *Service) resolveResultEntityIDs(jobModels []JobModel) resultEntityIDs {
	entityIDs := resultEntityIDs{}
	if s.ResultEntities == nil {
		return entityIDs
	}

	takeoutJobIDs := jobIDsOfType(jobModels, job.JobTypeTakeoutImport)
	if len(takeoutJobIDs) > 0 {
		importIDs, err := s.ResultEntities.GetTakeoutImportIDsByJobIDs(takeoutJobIDs)
		if err != nil {
			applog.Warn("jobs: takeout import result targets unresolved", "job_ids", takeoutJobIDs, "error", err)
		}
		entityIDs.takeoutImportsByJobID = importIDs
	}

	remoteFetchJobIDs := jobIDsOfType(jobModels, job.JobTypeRemoteFetch)
	if len(remoteFetchJobIDs) > 0 {
		downloadIDs, err := s.ResultEntities.GetIngestDownloadIDsByJobIDs(remoteFetchJobIDs)
		if err != nil {
			applog.Warn("jobs: ingest download result targets unresolved", "job_ids", remoteFetchJobIDs, "error", err)
		}
		entityIDs.ingestDownloadsByJobID = downloadIDs
	}

	return entityIDs
}

func jobIDsOfType(jobModels []JobModel, jobType job.JobType) []int {
	jobIDs := []int{}
	for _, jobModel := range jobModels {
		if job.JobType(jobModel.Type) == jobType {
			jobIDs = append(jobIDs, jobModel.ID)
		}
	}
	return jobIDs
}
