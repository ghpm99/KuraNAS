package analytics

import (
	"database/sql"
	"errors"
	"fmt"

	"nas-go/api/pkg/database/queries/analytics"
)

var ErrInvalidProcessingStage = errors.New("invalid processing stage")

var ErrProcessingRetryUnavailable = errors.New("processing retry launcher is not configured")

type FailedFileStageModel struct {
	FileID int
	Stage  ProcessingStage
}

type ProcessingRetryDto struct {
	JobID *int `json:"job_id"`
}

type ProcessingRetryRequestDto struct {
	Stage string `json:"stage"`
}

// ProcessingRetryLauncher queues one job that reprocesses exactly the given
// files for each stage and returns the job id.
type ProcessingRetryLauncher interface {
	LaunchProcessingRetry(stage string, fileIDsByStage map[string][]int) (jobID int, err error)
}

func (r *Repository) GetFailedFileStages(stage ProcessingStage) ([]FailedFileStageModel, error) {
	failedFileStages := []FailedFileStageModel{}
	var stageFilter any
	if stage != "" {
		stageFilter = string(stage)
	}
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.ProcessingFailedFileStagesQuery, stageFilter)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var failedFileStage FailedFileStageModel
			if err := rows.Scan(&failedFileStage.FileID, &failedFileStage.Stage); err != nil {
				return err
			}
			failedFileStages = append(failedFileStages, failedFileStage)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("analytics failed file stages failed: %w", err)
	}
	return failedFileStages, nil
}

func (s *Service) RetryFailedProcessing(stage ProcessingStage) (ProcessingRetryDto, error) {
	if _, isKnownStage := ParseProcessingStage(string(stage)); !isKnownStage {
		return ProcessingRetryDto{}, ErrInvalidProcessingStage
	}
	if s.RetryLauncher == nil {
		return ProcessingRetryDto{}, ErrProcessingRetryUnavailable
	}
	failedFileStages, err := s.Repository.GetFailedFileStages(stage)
	if err != nil {
		return ProcessingRetryDto{}, err
	}
	if len(failedFileStages) == 0 {
		return ProcessingRetryDto{}, nil
	}
	jobID, err := s.RetryLauncher.LaunchProcessingRetry(string(stage), groupFileIDsByStage(failedFileStages))
	if err != nil {
		return ProcessingRetryDto{}, err
	}
	return ProcessingRetryDto{JobID: &jobID}, nil
}

func groupFileIDsByStage(failedFileStages []FailedFileStageModel) map[string][]int {
	fileIDsByStage := map[string][]int{}
	for _, failedFileStage := range failedFileStages {
		stageName := string(failedFileStage.Stage)
		fileIDsByStage[stageName] = append(fileIDsByStage[stageName], failedFileStage.FileID)
	}
	return fileIDsByStage
}
