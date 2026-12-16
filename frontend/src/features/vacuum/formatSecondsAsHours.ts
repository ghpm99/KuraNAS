import { formatDecimalNumber } from '@/shared/utils/formatDecimalNumber';

const secondsPerHour = 3600;
const hoursFractionDigits = 1;

const toNonNegativeSeconds = (totalSeconds: number | undefined): number => {
    if (typeof totalSeconds !== 'number' || !Number.isFinite(totalSeconds)) return 0;
    return Math.max(0, totalSeconds);
};

export const formatSecondsAsHours = (
    totalSeconds: number | undefined,
    languageTag: string
): string =>
    formatDecimalNumber(
        toNonNegativeSeconds(totalSeconds) / secondsPerHour,
        languageTag,
        hoursFractionDigits
    );
