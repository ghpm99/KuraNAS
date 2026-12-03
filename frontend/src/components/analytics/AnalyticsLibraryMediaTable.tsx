import { Table, TableBody, TableCell, TableHead, TableRow } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import AnalyticsFailureCount from '@/components/analytics/AnalyticsFailureCount';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { getAnalyticsCategoryLabelKey } from '@/components/analytics/analyticsCategoryLabelKey';
import { fetchAnalyticsLibrary } from '@/service/analytics';

const AnalyticsLibraryMediaTable = () => {
    const { t } = useI18n();
    const libraryBlock = useAnalyticsBlockQuery({
        queryKey: ['analytics', 'library'],
        fetchBlock: () => fetchAnalyticsLibrary(),
    });
    const mediaTypes = libraryBlock.data?.by_media_type ?? [];

    return (
        <AnalyticsSection
            title={t('ANALYTICS_LIBRARY_BY_MEDIA_TYPE')}
            loading={libraryBlock.status === 'pending'}
            errorKey={libraryBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined}
            errorMessage={libraryBlock.errorMessage}
            onRetry={libraryBlock.retry}
            empty={libraryBlock.status === 'success' && mediaTypes.length === 0}
            emptyKey="ANALYTICS_EMPTY"
        >
            <Table size="small">
                <TableHead>
                    <TableRow>
                        <TableCell>{t('TYPE')}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_LIBRARY_TOTAL')}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_LIBRARY_WITH_METADATA')}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_PENDING')}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_FAILED')}</TableCell>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {mediaTypes.map((mediaType) => (
                        <TableRow key={mediaType.media_type}>
                            <TableCell>
                                {t(getAnalyticsCategoryLabelKey(mediaType.media_type))}
                            </TableCell>
                            <TableCell align="right">{mediaType.total.toLocaleString()}</TableCell>
                            <TableCell align="right">
                                {mediaType.with_metadata.toLocaleString()}
                            </TableCell>
                            <TableCell align="right">
                                {mediaType.pending.toLocaleString()}
                            </TableCell>
                            <TableCell align="right">
                                <AnalyticsFailureCount count={mediaType.failed} />
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </AnalyticsSection>
    );
};

export default AnalyticsLibraryMediaTable;
