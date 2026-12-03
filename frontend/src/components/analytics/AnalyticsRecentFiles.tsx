import { Table, TableBody, TableCell, TableHead, TableRow } from '@mui/material';
import { useNavigate } from 'react-router-dom';
import { buildFilesUrl } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsFormatters } from '@/components/hooks/useAnalyticsFormatters/useAnalyticsFormatters';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { fetchAnalyticsRecentFiles } from '@/service/analytics';
import styles from './AnalyticsScreen.module.css';

const recentFilesShown = 10;

const AnalyticsRecentFiles = () => {
    const { t } = useI18n();
    const navigate = useNavigate();
    const { formatDate } = useAnalyticsFormatters();
    const recentFilesBlock = useAnalyticsBlockQuery({
        queryKey: ['analytics', 'recent-files'],
        fetchBlock: () => fetchAnalyticsRecentFiles(),
    });
    const recentFiles = recentFilesBlock.data ?? [];

    return (
        <AnalyticsSection
            title={t('ANALYTICS_RECENT_FILES')}
            loading={recentFilesBlock.status === 'pending'}
            errorKey={
                recentFilesBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined
            }
            errorMessage={recentFilesBlock.errorMessage}
            onRetry={recentFilesBlock.retry}
            empty={recentFilesBlock.status === 'success' && recentFiles.length === 0}
        >
            <Table size="small">
                <TableHead>
                    <TableRow>
                        <TableCell>{t('NAME')}</TableCell>
                        <TableCell>{t('PATH')}</TableCell>
                        <TableCell align="right">{t('CREATED')}</TableCell>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {recentFiles.slice(0, recentFilesShown).map((file) => (
                        <TableRow
                            key={file.id}
                            hover
                            onClick={() => navigate(buildFilesUrl(file.path))}
                            className={styles.tableCellAction}
                        >
                            <TableCell>{file.name}</TableCell>
                            <TableCell>{file.parent_path}</TableCell>
                            <TableCell align="right">{formatDate(file.created_at)}</TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </AnalyticsSection>
    );
};

export default AnalyticsRecentFiles;
