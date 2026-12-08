import { fetchAnalyticsRecentFiles } from '@/service/analytics';
import { useQuery } from '@tanstack/react-query';
import { buildHomeQueryFailure } from './homeQueryFailure';
import { homeContentQueryFreshness } from './homeContentQueryFreshness';

const homeRecentFilesLimit = 6;

export const homeRecentFilesQueryKey = ['home', 'recent-files'] as const;

const useHomeRecentFilesBlock = () => {
    const recentFilesQuery = useQuery({
        queryKey: homeRecentFilesQueryKey,
        queryFn: () => fetchAnalyticsRecentFiles(homeRecentFilesLimit),
        ...homeContentQueryFreshness,
        retry: false,
    });

    return {
        recentFiles: recentFilesQuery.data?.slice(0, homeRecentFilesLimit) ?? [],
        isLoading: recentFilesQuery.isLoading,
        failure: buildHomeQueryFailure(recentFilesQuery),
    };
};

export default useHomeRecentFilesBlock;
