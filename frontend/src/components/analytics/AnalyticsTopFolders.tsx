import { Link as RouterLink } from 'react-router-dom';
import { Link, Table, TableBody, TableCell, TableHead, TableRow } from '@mui/material';
import { buildFilesUrl } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsFormatters } from '@/components/hooks/useAnalyticsFormatters/useAnalyticsFormatters';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { fetchAnalyticsTopFolders } from '@/service/analytics';

const AnalyticsTopFolders = () => {
    const { t } = useI18n();
    const { formatBytes, formatDate } = useAnalyticsFormatters();
    const topFoldersBlock = useAnalyticsBlockQuery({
        queryKey: ['analytics', 'top-folders'],
        fetchBlock: () => fetchAnalyticsTopFolders(),
    });
    const folders = topFoldersBlock.data ?? [];

    return (
        <AnalyticsSection
            title={t('ANALYTICS_TOP_FOLDERS')}
            loading={topFoldersBlock.status === 'pending'}
            errorKey={topFoldersBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined}
            errorMessage={topFoldersBlock.errorMessage}
            onRetry={topFoldersBlock.retry}
            empty={topFoldersBlock.status === 'success' && folders.length === 0}
            emptyKey="ANALYTICS_EMPTY"
        >
            <Table size="small">
                <TableHead>
                    <TableRow>
                        <TableCell>{t('PATH')}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_TOTAL_SPACE')}</TableCell>
                        <TableCell align="right">{t('MODIFIED')}</TableCell>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {folders.map((folder) => (
                        <TableRow key={folder.path} hover>
                            <TableCell>
                                <Link component={RouterLink} to={buildFilesUrl(folder.path)}>
                                    {folder.path}
                                </Link>
                            </TableCell>
                            <TableCell align="right">{formatBytes(folder.bytes)}</TableCell>
                            <TableCell align="right">{formatDate(folder.last_modified)}</TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </AnalyticsSection>
    );
};

export default AnalyticsTopFolders;
