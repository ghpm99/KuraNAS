import { Table, TableBody, TableCell, TableHead, TableRow } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsFormatters } from '@/components/hooks/useAnalyticsFormatters/useAnalyticsFormatters';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { fetchAnalyticsExtensions } from '@/service/analytics';

const NO_EXTENSION_SENTINEL = '<none>';

const AnalyticsExtensionDistribution = () => {
    const { t } = useI18n();
    const { formatBytes } = useAnalyticsFormatters();
    const extensionsBlock = useAnalyticsBlockQuery({
        queryKey: ['analytics', 'extensions'],
        fetchBlock: () => fetchAnalyticsExtensions(),
    });
    const extensions = extensionsBlock.data ?? [];

    const extensionLabel = (extension: string) =>
        extension === NO_EXTENSION_SENTINEL
            ? t('ANALYTICS_NO_EXTENSION')
            : `.${extension.replace(/^\./, '').toLowerCase()}`;

    return (
        <AnalyticsSection
            title={t('ANALYTICS_EXTENSIONS')}
            loading={extensionsBlock.status === 'pending'}
            errorKey={extensionsBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined}
            errorMessage={extensionsBlock.errorMessage}
            onRetry={extensionsBlock.retry}
            empty={extensionsBlock.status === 'success' && extensions.length === 0}
            emptyKey="ANALYTICS_EMPTY"
        >
            <Table size="small">
                <TableHead>
                    <TableRow>
                        <TableCell>{t('ANALYTICS_EXTENSION')}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_FILE_COUNT')}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_TOTAL_SPACE')}</TableCell>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {extensions.map((extension) => (
                        <TableRow key={extension.ext}>
                            <TableCell>{extensionLabel(extension.ext)}</TableCell>
                            <TableCell align="right">{extension.count.toLocaleString()}</TableCell>
                            <TableCell align="right">{formatBytes(extension.bytes)}</TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </AnalyticsSection>
    );
};

export default AnalyticsExtensionDistribution;
