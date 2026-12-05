import { Chip, CircularProgress } from '@mui/material';
import { useQuery } from '@tanstack/react-query';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { getScanStatus, type LastScanStatus, type ScanState } from '@/service/indexing';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import IndexingBlockError from './IndexingBlockError';
import IndexingScanProgress from './IndexingScanProgress';
import styles from './IndexingStatusPanel.module.css';

const INDEXING_REFETCH_INTERVAL_MS = 5000;
const IDLE_REFETCH_INTERVAL_MS = 60000;

const stateLabelKeys: Record<Exclude<ScanState, 'indexing'>, string> = {
    up_to_date: 'SETTINGS_INDEXING_STATE_UP_TO_DATE',
    error: 'SETTINGS_INDEXING_STATE_ERROR',
    unknown: 'SETTINGS_INDEXING_STATE_UNKNOWN',
};

const lastScanResultKeys: Record<LastScanStatus, string> = {
    completed: 'SETTINGS_INDEXING_LAST_SCAN_RESULT_COMPLETED',
    partial_fail: 'SETTINGS_INDEXING_LAST_SCAN_RESULT_PARTIAL_FAIL',
    failed: 'SETTINGS_INDEXING_LAST_SCAN_RESULT_FAILED',
};

const IndexingScanStatus = () => {
    const { t } = useI18n();
    const appLanguageTag = useAppLanguageTag();
    const scanStatusQuery = useQuery({
        queryKey: ['indexing', 'scan-status'],
        queryFn: getScanStatus,
        retry: false,
        refetchInterval: (query) =>
            query.state.data?.state === 'indexing'
                ? INDEXING_REFETCH_INTERVAL_MS
                : IDLE_REFETCH_INTERVAL_MS,
    });
    const scanStatus = scanStatusQuery.data;

    const renderBody = () => {
        if (scanStatusQuery.isError) {
            return (
                <IndexingBlockError
                    error={scanStatusQuery.error}
                    fallbackMessageKey="SETTINGS_INDEXING_STATUS_ERROR"
                    onRetry={() => void scanStatusQuery.refetch()}
                />
            );
        }
        if (scanStatus === undefined) {
            return (
                <span role="status" className={styles.facts}>
                    <CircularProgress size={16} />
                    {t('SETTINGS_INDEXING_STATUS_LOADING')}
                </span>
            );
        }
        const lastScanDate = scanStatus.lastFullScanAt
            ? formatDateTime(scanStatus.lastFullScanAt, appLanguageTag)
            : t('SETTINGS_INDEXING_NEVER');
        const nextScanDate = scanStatus.nextScanAt
            ? formatDateTime(scanStatus.nextScanAt, appLanguageTag)
            : t('SETTINGS_INDEXING_NOT_SCHEDULED');
        return (
            <>
                {scanStatus.state === 'indexing' ? (
                    <IndexingScanProgress jobId={scanStatus.activeJobId} />
                ) : (
                    <div>
                        <Chip
                            label={t(stateLabelKeys[scanStatus.state])}
                            color={scanStatus.state === 'error' ? 'error' : 'default'}
                            variant="outlined"
                        />
                    </div>
                )}
                <ul className={styles.facts}>
                    <li>
                        {t('SETTINGS_INDEXING_LAST_SCAN', { date: lastScanDate })}
                        {scanStatus.lastFullScanStatus
                            ? ` (${t(lastScanResultKeys[scanStatus.lastFullScanStatus])})`
                            : ''}
                    </li>
                    <li>{t('SETTINGS_INDEXING_NEXT_SCAN', { date: nextScanDate })}</li>
                </ul>
            </>
        );
    };

    return (
        <div className={styles.block}>
            <h3 className={styles.blockTitle}>{t('SETTINGS_INDEXING_STATUS_TITLE')}</h3>
            {renderBody()}
        </div>
    );
};

export default IndexingScanStatus;
