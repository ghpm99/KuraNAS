import { useAnalyticsOverview } from '@/components/providers/analyticsProvider/analyticsContext';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { fetchAnalyticsTimeSeries } from '@/service/analytics';

export const useAnalyticsTimeSeriesBlock = () => {
    const { period } = useAnalyticsOverview();
    return useAnalyticsBlockQuery({
        queryKey: ['analytics', 'timeseries', period],
        fetchBlock: () => fetchAnalyticsTimeSeries(period),
    });
};

export default useAnalyticsTimeSeriesBlock;
