import type { BackupSettings } from '@/types/backup';
import { isWholeNumberInRange } from './wholeNumberRange';

export const minRetentionDays = 1;
export const maxRetentionDays = 3650;
export const minIntervalHours = 1;
export const maxIntervalHours = 720;

export const backupNumericFields = ['retention_days', 'interval_hours'] as const;

export type BackupNumericField = (typeof backupNumericFields)[number];

export const isBackupNumericField = (field: string): field is BackupNumericField =>
    (backupNumericFields as readonly string[]).includes(field);

export const isRetentionDaysValid = (days: number): boolean =>
    isWholeNumberInRange(days, minRetentionDays, maxRetentionDays);

export const isIntervalHoursValid = (hours: number): boolean =>
    isWholeNumberInRange(hours, minIntervalHours, maxIntervalHours);

export const isBackupNumbersValid = (settings: BackupSettings): boolean =>
    isRetentionDaysValid(settings.retention_days) && isIntervalHoursValid(settings.interval_hours);
