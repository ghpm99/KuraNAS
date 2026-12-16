import { useEffect, useState } from 'react';

const tickIntervalMs = 1000;

const computeSecondsUntil = (targetIso: string | undefined, nowMs: number): number => {
    if (!targetIso) return 0;
    const targetMs = Date.parse(targetIso);
    if (Number.isNaN(targetMs)) return 0;
    return Math.max(0, Math.ceil((targetMs - nowMs) / tickIntervalMs));
};

/**
 * Seconds remaining until `targetIso`, ticking every second and never below zero.
 * Returns 0 when the target is absent or not a valid date.
 */
const useSecondsUntil = (targetIso: string | undefined): number => {
    const [nowMs, setNowMs] = useState(() => Date.now());
    const hasTarget = Boolean(targetIso);

    useEffect(() => {
        if (!hasTarget) return undefined;
        const syncTimeoutId = setTimeout(() => setNowMs(Date.now()), 0);
        const intervalId = setInterval(() => setNowMs(Date.now()), tickIntervalMs);
        return () => {
            clearTimeout(syncTimeoutId);
            clearInterval(intervalId);
        };
    }, [targetIso, hasTarget]);

    return computeSecondsUntil(targetIso, nowMs);
};

export default useSecondsUntil;
