import { Link as RouterLink } from 'react-router-dom';
import { Link, Table, TableBody, TableCell, TableHead, TableRow } from '@mui/material';
import { buildFilesUrl, getAnalyticsRoute } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsFormatters } from '@/components/hooks/useAnalyticsFormatters/useAnalyticsFormatters';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { getAnalyticsCategoryLabelKey } from '@/components/analytics/analyticsCategoryLabelKey';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { getLargestFilesPage } from '@/service/files';
import { getFileTypeInfo } from '@/utils/fileTypeInfo';
import styles from './AnalyticsScreen.module.css';

const overviewLargestFilesCount = 10;

const fetchOverviewLargestFiles = async () => {
    const filesPage = await getLargestFilesPage({
        page: 1,
        pageSize: overviewLargestFilesCount,
    });
    return filesPage?.items ?? [];
};

const AnalyticsLargestFiles = () => {
    const { t } = useI18n();
    const { formatBytes } = useAnalyticsFormatters();
    const largestFilesBlock = useAnalyticsBlockQuery({
        queryKey: ['analytics', 'largest-files-overview'],
        fetchBlock: fetchOverviewLargestFiles,
    });
    const files = largestFilesBlock.data ?? [];

    return (
        <AnalyticsSection
            title={t('ANALYTICS_LARGEST_FILES')}
            loading={largestFilesBlock.status === 'pending'}
            errorKey={
                largestFilesBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined
            }
            errorMessage={largestFilesBlock.errorMessage}
            onRetry={largestFilesBlock.retry}
            empty={largestFilesBlock.status === 'success' && files.length === 0}
            emptyKey="ANALYTICS_EMPTY"
        >
            <Table size="small">
                <TableHead>
                    <TableRow>
                        <TableCell>{t('NAME')}</TableCell>
                        <TableCell>{t('ANALYTICS_COLUMN_FOLDER')}</TableCell>
                        <TableCell align="right">{t('SIZE')}</TableCell>
                        <TableCell>{t('TYPE')}</TableCell>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {files.map((file) => (
                        <TableRow key={file.id} hover>
                            <TableCell>
                                <Link component={RouterLink} to={buildFilesUrl(file.path)}>
                                    {file.name}
                                </Link>
                            </TableCell>
                            <TableCell>
                                <Link component={RouterLink} to={buildFilesUrl(file.parent_path)}>
                                    {file.parent_path}
                                </Link>
                            </TableCell>
                            <TableCell align="right">{formatBytes(file.size)}</TableCell>
                            <TableCell>
                                {t(getAnalyticsCategoryLabelKey(getFileTypeInfo(file.format).type))}
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
            {files.length > 0 ? (
                <Link
                    component={RouterLink}
                    to={getAnalyticsRoute('largest')}
                    className={styles.tableCellAction}
                >
                    {t('ANALYTICS_VIEW_ALL')}
                </Link>
            ) : null}
        </AnalyticsSection>
    );
};

export default AnalyticsLargestFiles;
