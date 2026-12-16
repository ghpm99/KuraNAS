const secondsPerMinute = 60;

export const formatCountdown = (totalSeconds: number): string => {
    const safeSeconds = Math.max(0, Math.floor(totalSeconds));
    const minutes = Math.floor(safeSeconds / secondsPerMinute);
    const seconds = safeSeconds % secondsPerMinute;
    return `${minutes}:${String(seconds).padStart(2, '0')}`;
};
