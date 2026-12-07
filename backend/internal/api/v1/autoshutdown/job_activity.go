package autoshutdown

import "time"

const (
	backupJobType        = "backup_run"
	tierMigrationJobType = "tier_migration"

	postponedBackupKey        = "AUTO_SHUTDOWN_POSTPONED_BACKUP"
	postponedTierMigrationKey = "AUTO_SHUTDOWN_POSTPONED_TIER_MIGRATION"
)

var reasonKeyByJobType = map[string]string{
	backupJobType:        postponedBackupKey,
	tierMigrationJobType: postponedTierMigrationKey,
}

// RunningJobActivity is the ActivitySource that reports a running backup or
// tier migration.
type RunningJobActivity struct {
	repository RepositoryInterface
}

func NewRunningJobActivity(repository RepositoryInterface) *RunningJobActivity {
	return &RunningJobActivity{repository: repository}
}

func (a *RunningJobActivity) ActiveReasonKey(now time.Time) (string, bool, error) {
	jobType, isRunning, err := a.repository.GetRunningJobType()
	if err != nil || !isRunning {
		return "", false, err
	}
	reasonKey, isKnown := reasonKeyByJobType[jobType]
	return reasonKey, isKnown, nil
}
