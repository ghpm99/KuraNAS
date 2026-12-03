import { useEffect, useState } from 'react';

const CURRENT_TIME_REFRESH_INTERVAL_MS = 30_000;

export const useCurrentTime = (): Date => {
    const [currentTime, setCurrentTime] = useState(() => new Date());

    useEffect(() => {
        const intervalId = setInterval(
            () => setCurrentTime(new Date()),
            CURRENT_TIME_REFRESH_INTERVAL_MS
        );
        return () => clearInterval(intervalId);
    }, []);

    return currentTime;
};
