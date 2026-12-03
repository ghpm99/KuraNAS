import { Typography } from '@mui/material';
import { LineChart } from '@mui/x-charts/LineChart';
import { useTheme } from '@mui/material/styles';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsFormatters } from '@/components/hooks/useAnalyticsFormatters/useAnalyticsFormatters';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { useAnalyticsTimeSeriesBlock } from '@/components/analytics/useAnalyticsTimeSeriesBlock';
import { formatShortDate } from '@/shared/utils/formatShortDate';

const CHART_HEIGHT = 260;

const AnalyticsUsageOverTimeChart = () => {
    const { t } = useI18n();
    const theme = useTheme();
    const { formatBytes } = useAnalyticsFormatters();
    const timeSeriesBlock = useAnalyticsTimeSeriesBlock();

    const points = timeSeriesBlock.data ?? [];
    const latestPoint = points[points.length - 1];
    const dateLabels = points.map((point) => formatShortDate(`${point.date}T00:00:00`));
    const chartLabel = t('ANALYTICS_TIMESERIES_CHART_LABEL');

    return (
        <AnalyticsSection
            title={t('ANALYTICS_STORAGE_TREND')}
            loading={timeSeriesBlock.status === 'pending'}
            errorKey={timeSeriesBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined}
            errorMessage={timeSeriesBlock.errorMessage}
            onRetry={timeSeriesBlock.retry}
            empty={timeSeriesBlock.status === 'success' && points.length === 0}
            emptyKey="ANALYTICS_EMPTY"
        >
            {latestPoint ? (
                <>
                    <Typography variant="body2" sx={{ color: 'text.secondary' }}>
                        {t('ANALYTICS_TIMESERIES_LATEST')}: {formatBytes(latestPoint.used_bytes)}
                    </Typography>
                    <LineChart
                        height={CHART_HEIGHT}
                        aria-label={chartLabel}
                        hideLegend
                        xAxis={[{ scaleType: 'point', data: dateLabels }]}
                        yAxis={[{ valueFormatter: (usedBytes: number) => formatBytes(usedBytes) }]}
                        series={[
                            {
                                id: 'used-space',
                                label: t('ANALYTICS_SPACE_USED'),
                                data: points.map((point) => point.used_bytes),
                                color: theme.palette.primary.main,
                                valueFormatter: (usedBytes: number | null) =>
                                    usedBytes === null ? '' : formatBytes(usedBytes),
                                showMark: points.length < 2,
                            },
                        ]}
                    />
                </>
            ) : null}
        </AnalyticsSection>
    );
};

export default AnalyticsUsageOverTimeChart;
