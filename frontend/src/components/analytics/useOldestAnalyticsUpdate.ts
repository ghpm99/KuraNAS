import { useQueryClient } from '@tanstack/react-query';
import { useCallback, useSyncExternalStore } from 'react';

export const useOldestAnalyticsUpdate = (): Date | undefined => {
    const queryCache = useQueryClient().getQueryCache();

    const readOldestUpdatedAt = useCallback(() => {
        const updatedAtTimestamps = queryCache
            .findAll({ queryKey: ['analytics'], type: 'active' })
            .filter((query) => query.state.status === 'success')
            .map((query) => query.state.dataUpdatedAt);
        return updatedAtTimestamps.length > 0 ? Math.min(...updatedAtTimestamps) : 0;
    }, [queryCache]);

    const oldestUpdatedAt = useSyncExternalStore(
        useCallback((onChange) => queryCache.subscribe(onChange), [queryCache]),
        readOldestUpdatedAt
    );

    return oldestUpdatedAt > 0 ? new Date(oldestUpdatedAt) : undefined;
};
