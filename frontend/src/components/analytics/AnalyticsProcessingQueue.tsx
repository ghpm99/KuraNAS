import { Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import AnalyticsFailureCount from '@/components/analytics/AnalyticsFailureCount';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { fetchAnalyticsProcessing } from '@/service/analytics';

const AnalyticsProcessingQueue = () => {
    const { t } = useI18n();
    const processingBlock = useAnalyticsBlockQuery({
        queryKey: ['analytics', 'processing'],
        fetchBlock: () => fetchAnalyticsProcessing(),
    });
    const processing = processingBlock.data;

    return (
        <AnalyticsSection
            title={t('ANALYTICS_PROCESSING_QUEUE')}
            loading={processingBlock.status === 'pending'}
            errorKey={processingBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined}
            errorMessage={processingBlock.errorMessage}
            onRetry={processingBlock.retry}
        >
            {processing ? (
                <>
                    <Table size="small">
                        <TableHead>
                            <TableRow>
                                <TableCell>{t('TYPE')}</TableCell>
                                <TableCell align="right">{t('ANALYTICS_PENDING')}</TableCell>
                                <TableCell align="right">{t('ANALYTICS_FAILED')}</TableCell>
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            <TableRow>
                                <TableCell>{t('ANALYTICS_METADATA_LABEL')}</TableCell>
                                <TableCell align="right">
                                    {processing.metadata_pending.toLocaleString()}
                                </TableCell>
                                <TableCell align="right">
                                    <AnalyticsFailureCount
                                        count={processing.metadata_failed}
                                        stage="metadata"
                                    />
                                </TableCell>
                            </TableRow>
                            <TableRow>
                                <TableCell>{t('ANALYTICS_THUMBNAIL_LABEL')}</TableCell>
                                <TableCell align="right">
                                    {processing.thumbnail_pending.toLocaleString()}
                                </TableCell>
                                <TableCell align="right">
                                    <AnalyticsFailureCount
                                        count={processing.thumbnail_failed}
                                        stage="thumbnail"
                                    />
                                </TableCell>
                            </TableRow>
                        </TableBody>
                    </Table>
                    <Typography variant="caption" sx={{ color: 'text.secondary' }}>
                        {t('ANALYTICS_RECURRING_TIMEOUTS')}:{' '}
                        {processing.recurring_timeouts.toLocaleString()}
                    </Typography>
                </>
            ) : null}
        </AnalyticsSection>
    );
};

export default AnalyticsProcessingQueue;
