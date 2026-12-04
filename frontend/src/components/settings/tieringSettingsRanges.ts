import type { TieringSettings } from '@/types/tiering';
import { isWholeNumberInRange } from './wholeNumberRange';

export const BYTES_PER_MIB = 1024 * 1024;

export const minMinAgeDays = 1;
export const maxMinAgeDays = 3650;
export const minMinSizeMib = 1;
export const maxMinSizeMib = 1048576;
export const minIntervalHours = 1;
export const maxIntervalHours = 720;

export const tieringNumericFields = ['min_age_days', 'min_size_bytes', 'interval_hours'] as const;

export type TieringNumericField = (typeof tieringNumericFields)[number];

export const isTieringNumericField = (field: string): field is TieringNumericField =>
    (tieringNumericFields as readonly string[]).includes(field);

export const bytesToMib = (bytes: number): number => bytes / BYTES_PER_MIB;

export const isMinAgeDaysValid = (days: number): boolean =>
    isWholeNumberInRange(days, minMinAgeDays, maxMinAgeDays);

export const isMinSizeMibValid = (mib: number): boolean =>
    isWholeNumberInRange(mib, minMinSizeMib, maxMinSizeMib);

export const isIntervalHoursValid = (hours: number): boolean =>
    isWholeNumberInRange(hours, minIntervalHours, maxIntervalHours);

export const isTieringNumbersValid = (settings: TieringSettings): boolean =>
    isMinAgeDaysValid(settings.min_age_days) &&
    isMinSizeMibValid(bytesToMib(settings.min_size_bytes)) &&
    isIntervalHoursValid(settings.interval_hours);
