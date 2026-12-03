import { Link as RouterLink } from 'react-router-dom';
import { Link, Table, TableBody, TableCell, TableHead, TableRow } from '@mui/material';
import { buildFilesUrl } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsFormatters } from '@/components/hooks/useAnalyticsFormatters/useAnalyticsFormatters';
import { useAnalyticsOverview } from '@/components/providers/analyticsProvider/analyticsContext';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { fetchAnalyticsHotFolders } from '@/service/analytics';

const AnalyticsHotFolders = () => {
    const { t } = useI18n();
    const { formatBytes } = useAnalyticsFormatters();
    const { period } = useAnalyticsOverview();
    const hotFoldersBlock = useAnalyticsBlockQuery({
        queryKey: ['analytics', 'hot-folders', period],
        fetchBlock: () => fetchAnalyticsHotFolders(period),
    });
    const folders = hotFoldersBlock.data ?? [];

    return (
        <AnalyticsSection
            title={t('ANALYTICS_HOT_FOLDERS_TITLE')}
            loading={hotFoldersBlock.status === 'pending'}
            errorKey={hotFoldersBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined}
            errorMessage={hotFoldersBlock.errorMessage}
            onRetry={hotFoldersBlock.retry}
            empty={hotFoldersBlock.status === 'success' && folders.length === 0}
            emptyKey="ANALYTICS_EMPTY"
        >
            <Table size="small">
                <TableHead>
                    <TableRow>
                        <TableCell>{t('PATH')}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_HOT_FOLDERS_NEW_FILES')}</TableCell>
                        <TableCell align="right">
                            {t('ANALYTICS_HOT_FOLDERS_ADDED_SPACE')}
                        </TableCell>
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
                            <TableCell align="right">{folder.new_files.toLocaleString()}</TableCell>
                            <TableCell align="right">{formatBytes(folder.added_bytes)}</TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </AnalyticsSection>
    );
};

export default AnalyticsHotFolders;
