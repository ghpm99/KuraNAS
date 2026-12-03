import { useQueryClient } from '@tanstack/react-query';

export const useRefreshAnalytics = () => {
    const queryClient = useQueryClient();

    return () => queryClient.invalidateQueries({ queryKey: ['analytics'] });
};

export default useRefreshAnalytics;
