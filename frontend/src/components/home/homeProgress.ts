const clampProgress = (progressPercent: number) => {
    if (!Number.isFinite(progressPercent)) {
        return 0;
    }

    return Math.max(0, Math.min(100, progressPercent));
};

export const getProgressPercent = (currentTime: number, duration: number, fallback = 0) => {
    if (duration > 0) {
        return clampProgress((currentTime / duration) * 100);
    }

    return clampProgress(fallback);
};
