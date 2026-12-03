import { Link as RouterLink } from 'react-router-dom';
import { Link, Typography } from '@mui/material';
import { getAnalyticsRoute } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsFormatters } from '@/components/hooks/useAnalyticsFormatters/useAnalyticsFormatters';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { fetchAnalyticsDuplicates } from '@/service/analytics';
import styles from './AnalyticsScreen.module.css';

const fetchOverviewDuplicatesSummary = () => fetchAnalyticsDuplicates();

const AnalyticsDuplicatesSummary = () => {
    const { t } = useI18n();
    const { formatBytes } = useAnalyticsFormatters();
    const summaryBlock = useAnalyticsBlockQuery({
        queryKey: ['analytics', 'duplicates-summary-overview'],
        fetchBlock: fetchOverviewDuplicatesSummary,
    });
    const summary = summaryBlock.data;
    const duplicatesRoute = getAnalyticsRoute('duplicates');

    return (
        <AnalyticsSection
            title={t('ANALYTICS_DUPLICATE_FILES')}
            loading={summaryBlock.status === 'pending'}
            errorKey={summaryBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined}
            errorMessage={summaryBlock.errorMessage}
            onRetry={summaryBlock.retry}
            empty={summaryBlock.status === 'success' && summary?.groups === 0}
            emptyKey="ANALYTICS_DUPLICATES_EMPTY"
        >
            <Typography variant="body2" sx={{ color: 'text.secondary' }}>
                {t('ANALYTICS_KPI_DUPLICATES')}
            </Typography>
            <Typography variant="h5">
                <Link component={RouterLink} to={duplicatesRoute}>
                    {(summary?.groups ?? 0).toLocaleString()}
                </Link>
            </Typography>
            <Typography variant="body2" sx={{ color: 'text.secondary', mt: 1 }}>
                {t('FILES')}
            </Typography>
            <Typography variant="h5">{(summary?.files ?? 0).toLocaleString()}</Typography>
            <Typography variant="body2" sx={{ color: 'text.secondary', mt: 1 }}>
                {t('ANALYTICS_WASTED_SPACE')}
            </Typography>
            <Typography variant="h5">{formatBytes(summary?.reclaimable_size ?? 0)}</Typography>
            <Link component={RouterLink} to={duplicatesRoute} className={styles.tableCellAction}>
                {t('ANALYTICS_VIEW_ALL')}
            </Link>
        </AnalyticsSection>
    );
};

export default AnalyticsDuplicatesSummary;
