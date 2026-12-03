import { useAnalyticsOverview } from '@/components/providers/analyticsProvider/analyticsContext';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { fetchAnalyticsAIUsage } from '@/service/analytics';

export const useAnalyticsAIUsageBlock = () => {
    const { period } = useAnalyticsOverview();
    return useAnalyticsBlockQuery({
        queryKey: ['analytics', 'ai-usage', period],
        fetchBlock: () => fetchAnalyticsAIUsage(period),
    });
};

export default useAnalyticsAIUsageBlock;
