import { useAnalyticsOverview } from '@/components/providers/analyticsProvider/analyticsContext';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { fetchAnalyticsStorage } from '@/service/analytics';

export const useAnalyticsStorageBlock = () => {
    const { period } = useAnalyticsOverview();
    return useAnalyticsBlockQuery({
        queryKey: ['analytics', 'storage', period],
        fetchBlock: () => fetchAnalyticsStorage(period),
    });
};

export default useAnalyticsStorageBlock;
