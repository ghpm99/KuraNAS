const MILLISECONDS_PER_SECOND = 1000;

export const toTimestampMs = (isoDate?: string): number | null => {
    if (!isoDate) return null;
    const timestampMs = new Date(isoDate).getTime();
    return Number.isNaN(timestampMs) ? null : timestampMs;
};

export const calculateDurationSeconds = (startedAt?: string, endedAt?: string): number | null => {
    const startedAtMs = toTimestampMs(startedAt);
    const endedAtMs = toTimestampMs(endedAt);
    if (startedAtMs === null || endedAtMs === null) return null;
    return Math.max(0, (endedAtMs - startedAtMs) / MILLISECONDS_PER_SECOND);
};

export const calculateElapsedSeconds = (
    startedAt: string | undefined,
    currentTimeMs: number
): number | null => {
    const startedAtMs = toTimestampMs(startedAt);
    if (startedAtMs === null) return null;
    return Math.max(0, (currentTimeMs - startedAtMs) / MILLISECONDS_PER_SECOND);
};
