import { fetchAnalyticsRecentFiles } from '@/service/analytics';
import { analyticsStaleTimeMs } from '@/components/providers/queryFreshness';
import { useQuery } from '@tanstack/react-query';
import { buildHomeQueryFailure } from './homeQueryFailure';

const homeRecentFilesLimit = 6;

export const homeRecentFilesQueryKey = ['home', 'recent-files'] as const;

const useHomeRecentFilesBlock = () => {
    const recentFilesQuery = useQuery({
        queryKey: homeRecentFilesQueryKey,
        queryFn: () => fetchAnalyticsRecentFiles(homeRecentFilesLimit),
        staleTime: analyticsStaleTimeMs,
        retry: false,
    });

    return {
        recentFiles: recentFilesQuery.data?.slice(0, homeRecentFilesLimit) ?? [],
        isLoading: recentFilesQuery.isLoading,
        failure: buildHomeQueryFailure(recentFilesQuery),
    };
};

export default useHomeRecentFilesBlock;
