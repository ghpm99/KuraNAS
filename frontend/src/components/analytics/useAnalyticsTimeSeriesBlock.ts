import { useAnalyticsPeriod } from '@/components/analytics/useAnalyticsPeriod';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { fetchAnalyticsTimeSeries } from '@/service/analytics';

export const useAnalyticsTimeSeriesBlock = () => {
    const { period } = useAnalyticsPeriod();
    return useAnalyticsBlockQuery({
        queryKey: ['analytics', 'timeseries', period],
        fetchBlock: () => fetchAnalyticsTimeSeries(period),
    });
};

export default useAnalyticsTimeSeriesBlock;
