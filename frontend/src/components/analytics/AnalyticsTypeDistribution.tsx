import { Table, TableBody, TableCell, TableHead, TableRow } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsFormatters } from '@/components/hooks/useAnalyticsFormatters/useAnalyticsFormatters';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { fetchAnalyticsTypes } from '@/service/analytics';

const OTHER_CATEGORY_LABEL_KEY = 'FILES_SEARCH_KIND_OTHER';

const categoryLabelKeys: Record<string, string> = {
    image: 'FILES_SEARCH_KIND_IMAGE',
    video: 'FILES_SEARCH_KIND_VIDEO',
    audio: 'FILES_SEARCH_KIND_AUDIO',
    document: 'FILES_SEARCH_KIND_DOCUMENT',
    other: OTHER_CATEGORY_LABEL_KEY,
};

const AnalyticsTypeDistribution = () => {
    const { t } = useI18n();
    const { formatBytes } = useAnalyticsFormatters();
    const typesBlock = useAnalyticsBlockQuery({
        queryKey: ['analytics', 'types'],
        fetchBlock: fetchAnalyticsTypes,
    });
    const categories = typesBlock.data ?? [];

    return (
        <AnalyticsSection
            title={t('ANALYTICS_STORAGE_BY_CATEGORY')}
            loading={typesBlock.status === 'pending'}
            errorKey={typesBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined}
            errorMessage={typesBlock.errorMessage}
            onRetry={typesBlock.retry}
            empty={typesBlock.status === 'success' && categories.length === 0}
            emptyKey="ANALYTICS_EMPTY"
        >
            <Table size="small">
                <TableHead>
                    <TableRow>
                        <TableCell>{t('TYPE')}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_FILE_COUNT')}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_TOTAL_SPACE')}</TableCell>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {categories.map((category) => (
                        <TableRow key={category.type}>
                            <TableCell>
                                {t(categoryLabelKeys[category.type] ?? OTHER_CATEGORY_LABEL_KEY)}
                            </TableCell>
                            <TableCell align="right">{category.count.toLocaleString()}</TableCell>
                            <TableCell align="right">{formatBytes(category.bytes)}</TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </AnalyticsSection>
    );
};

export default AnalyticsTypeDistribution;
