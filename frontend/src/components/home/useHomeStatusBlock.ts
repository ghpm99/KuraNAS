import { fetchAnalyticsHealth, fetchAnalyticsStorage } from '@/service/analytics';
import { analyticsStaleTimeMs } from '@/components/providers/queryFreshness';
import { useQuery } from '@tanstack/react-query';
import { buildHomeQueryFailure } from './homeQueryFailure';

const homeStoragePeriod = '30d' as const;

export const homeStorageQueryKey = ['home', 'storage', homeStoragePeriod] as const;
export const homeHealthQueryKey = ['home', 'health'] as const;

const useHomeStatusBlock = () => {
    const storageQuery = useQuery({
        queryKey: homeStorageQueryKey,
        queryFn: async () => (await fetchAnalyticsStorage(homeStoragePeriod)).storage,
        staleTime: analyticsStaleTimeMs,
        retry: false,
    });
    const healthQuery = useQuery({
        queryKey: homeHealthQueryKey,
        queryFn: fetchAnalyticsHealth,
        staleTime: analyticsStaleTimeMs,
        retry: false,
    });

    return {
        storage: storageQuery.data ?? null,
        health: healthQuery.data ?? null,
        isStorageLoading: storageQuery.isLoading,
        isHealthLoading: healthQuery.isLoading,
        storageFailure: buildHomeQueryFailure(storageQuery),
        healthFailure: buildHomeQueryFailure(healthQuery),
    };
};

export default useHomeStatusBlock;
