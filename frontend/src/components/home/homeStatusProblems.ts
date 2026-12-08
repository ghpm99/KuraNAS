import type { BackupStatus } from '@/types/backup';

export type HomeBackupState = 'disabled' | 'never-ran' | 'running' | 'problem' | 'up-to-date';

const inFlightBackupStatuses = ['queued', 'running'];
const failedBackupStatuses = ['failed', 'partial_fail'];

export const hasIndexingProblem = (health: { status: string; errors_last_24h: number }): boolean =>
    health.status === 'error' || health.errors_last_24h > 0;

export const resolveHomeBackupState = (backup: BackupStatus): HomeBackupState => {
    if (!backup.enabled) {
        return 'disabled';
    }
    if (failedBackupStatuses.includes(backup.status) || Boolean(backup.last_error)) {
        return 'problem';
    }
    if (!backup.has_run) {
        return 'never-ran';
    }
    if (inFlightBackupStatuses.includes(backup.status)) {
        return 'running';
    }
    return 'up-to-date';
};
