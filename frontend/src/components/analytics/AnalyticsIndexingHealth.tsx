import {
    Box,
    Chip,
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableRow,
    Typography,
} from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsFormatters } from '@/components/hooks/useAnalyticsFormatters/useAnalyticsFormatters';
import AnalyticsReindexAction from '@/components/analytics/AnalyticsReindexAction';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import {
    indexingHealthChipColor,
    indexingHealthLabelKey,
} from '@/components/analytics/indexingHealthStatus';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { fetchAnalyticsHealth } from '@/service/analytics';
import styles from './AnalyticsScreen.module.css';

const AnalyticsIndexingHealth = () => {
    const { t } = useI18n();
    const { formatDate } = useAnalyticsFormatters();
    const healthBlock = useAnalyticsBlockQuery({
        queryKey: ['analytics', 'health'],
        fetchBlock: () => fetchAnalyticsHealth(),
    });
    const health = healthBlock.data;

    return (
        <AnalyticsSection
            title={t('ANALYTICS_INDEX_HEALTH')}
            loading={healthBlock.status === 'pending'}
            errorKey={healthBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined}
            errorMessage={healthBlock.errorMessage}
            onRetry={healthBlock.retry}
        >
            {health ? (
                <>
                    <Box className={styles.statusHeader}>
                        <Chip
                            label={t(indexingHealthLabelKey(health.status))}
                            color={indexingHealthChipColor(health.status)}
                        />
                        <Typography sx={{ color: 'text.secondary' }}>
                            {t('ANALYTICS_LAST_SCAN')}: {formatDate(health.last_scan_at)}
                        </Typography>
                        <Typography sx={{ color: 'text.secondary' }}>
                            {t('ANALYTICS_ERRORS_24H')}: {health.errors_last_24h.toLocaleString()}
                        </Typography>
                        <AnalyticsReindexAction onFinished={healthBlock.retry} />
                    </Box>
                    <Table size="small">
                        <TableHead>
                            <TableRow>
                                <TableCell>{t('ANALYTICS_RECENT_ERRORS')}</TableCell>
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {health.recent_errors.length === 0 ? (
                                <TableRow>
                                    <TableCell>{t('ANALYTICS_NO_ERRORS')}</TableCell>
                                </TableRow>
                            ) : (
                                health.recent_errors.map((recentError, errorIndex) => (
                                    <TableRow key={`${errorIndex}-${recentError}`}>
                                        <TableCell>{recentError}</TableCell>
                                    </TableRow>
                                ))
                            )}
                        </TableBody>
                    </Table>
                </>
            ) : null}
        </AnalyticsSection>
    );
};

export default AnalyticsIndexingHealth;
