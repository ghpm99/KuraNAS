import { useIsFetching, useQueryClient } from '@tanstack/react-query';

export const useRefreshAnalytics = () => {
    const queryClient = useQueryClient();
    const isRefreshing = useIsFetching({ queryKey: ['analytics'] }) > 0;

    const refresh = () =>
        queryClient.invalidateQueries({ queryKey: ['analytics'], refetchType: 'active' });

    return { refresh, isRefreshing };
};

export default useRefreshAnalytics;
