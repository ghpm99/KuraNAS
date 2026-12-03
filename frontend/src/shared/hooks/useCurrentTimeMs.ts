import { useEffect, useState } from 'react';

export const CURRENT_TIME_TICK_MS = 1000;

export default function useCurrentTimeMs(isTicking: boolean): number {
    const [currentTimeMs, setCurrentTimeMs] = useState(() => Date.now());

    useEffect(() => {
        if (!isTicking) return;
        const intervalId = setInterval(() => setCurrentTimeMs(Date.now()), CURRENT_TIME_TICK_MS);
        return () => clearInterval(intervalId);
    }, [isTicking]);

    return currentTimeMs;
}
