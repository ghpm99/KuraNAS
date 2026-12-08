import { fetchAnalyticsHealth, fetchAnalyticsStorage } from '@/service/analytics';
import { getBackupStatus } from '@/service/backup';
import { getActiveJobCount } from '@/service/jobs';
import { analyticsStaleTimeMs } from '@/components/providers/queryFreshness';
import { useQuery } from '@tanstack/react-query';
import { buildHomeQueryFailure } from './homeQueryFailure';

const homeStoragePeriod = '30d' as const;

export const homeStorageQueryKey = ['home', 'storage', homeStoragePeriod] as const;
export const homeHealthQueryKey = ['home', 'health'] as const;
export const homeBackupStatusQueryKey = ['home', 'backup-status'] as const;
export const homeActiveJobsQueryKey = ['home', 'active-jobs'] as const;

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
    const backupStatusQuery = useQuery({
        queryKey: homeBackupStatusQueryKey,
        queryFn: getBackupStatus,
        staleTime: analyticsStaleTimeMs,
        retry: false,
    });
    const activeJobsQuery = useQuery({
        queryKey: homeActiveJobsQueryKey,
        queryFn: getActiveJobCount,
        staleTime: analyticsStaleTimeMs,
        retry: false,
    });

    return {
        storage: storageQuery.data ?? null,
        health: healthQuery.data ?? null,
        backupStatus: backupStatusQuery.data ?? null,
        activeJobs: activeJobsQuery.data ?? null,
        isStorageLoading: storageQuery.isLoading,
        isHealthLoading: healthQuery.isLoading,
        storageFailure: buildHomeQueryFailure(storageQuery),
        healthFailure: buildHomeQueryFailure(healthQuery),
        isBackupStatusLoading: backupStatusQuery.isLoading,
        isActiveJobsLoading: activeJobsQuery.isLoading,
        backupStatusFailure: buildHomeQueryFailure(backupStatusQuery),
        activeJobsFailure: buildHomeQueryFailure(activeJobsQuery),
    };
};

export default useHomeStatusBlock;
