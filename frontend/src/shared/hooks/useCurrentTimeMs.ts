import { useEffect, useState } from 'react';

export const CURRENT_TIME_TICK_MS = 1000;

type CurrentTimeOptions = {
    isTicking?: boolean;
    tickMs?: number;
};

/**
 * Returns the current time in milliseconds, refreshed every `tickMs` while
 * `isTicking` is true.
 */
export default function useCurrentTimeMs({
    isTicking = true,
    tickMs = CURRENT_TIME_TICK_MS,
}: CurrentTimeOptions = {}): number {
    const [currentTimeMs, setCurrentTimeMs] = useState(() => Date.now());

    useEffect(() => {
        if (!isTicking) return;
        const intervalId = setInterval(() => setCurrentTimeMs(Date.now()), tickMs);
        return () => clearInterval(intervalId);
    }, [isTicking, tickMs]);

    return currentTimeMs;
}
