import { useAnalyticsPeriod } from '@/components/analytics/useAnalyticsPeriod';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { fetchAnalyticsAIUsage } from '@/service/analytics';

export const useAnalyticsAIUsageBlock = () => {
    const { period } = useAnalyticsPeriod();
    return useAnalyticsBlockQuery({
        queryKey: ['analytics', 'ai-usage', period],
        fetchBlock: () => fetchAnalyticsAIUsage(period),
    });
};

export default useAnalyticsAIUsageBlock;
