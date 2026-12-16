import { useState } from 'react';
import { Button, IconButton, LinearProgress, Tooltip } from '@mui/material';
import { ChevronDown, ChevronUp, RotateCcw, X } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useFormatSize } from '@/shared/hooks/useFormatSize';
import ConflictPolicySelect from './conflictPolicySelect';
import { formatRemainingTime } from '@/shared/transfer/formatRemainingTime';
import { computeBatchProgress } from './uploadBatchProgress';
import UploadBatchSummaryLine from './uploadBatchSummaryLine';
import UploadItemName from './uploadItemName';
import useUploadQueueContext from './uploadQueueContext';
import {
    isActiveItem,
    isAwaitingDecision,
    isFinishedItem,
    isRetryableItem,
    type UploadItem,
} from './uploadQueueTypes';
import styles from './uploadQueuePanel.module.css';

const statusLabelKeys: Record<UploadItem['status'], string> = {
    queued: 'FILES_UPLOAD_STATUS_QUEUED',
    checking: 'FILES_UPLOAD_STATUS_CHECKING',
    uploading: 'FILES_UPLOAD_STATUS_UPLOADING',
    waitingConnection: 'FILES_UPLOAD_STATUS_WAITING_CONNECTION',
    done: 'FILES_UPLOAD_STATUS_DONE',
    renamed: 'FILES_UPLOAD_STATUS_RENAMED',
    replaced: 'FILES_UPLOAD_STATUS_REPLACED',
    skipped: 'FILES_UPLOAD_STATUS_SKIPPED',
    alreadyExisted: 'FILES_UPLOAD_STATUS_ALREADY_EXISTED',
    awaitingDecision: 'FILES_UPLOAD_STATUS_AWAITING_DECISION',
    failed: 'FILES_UPLOAD_STATUS_FAILED',
    canceled: 'FILES_UPLOAD_STATUS_CANCELED',
};

const describeFailure = (item: UploadItem, t: (key: string) => string): string => {
    if (item.errorKey) return t(item.errorKey);
    return item.error || t('ERROR_UPLOAD_FAILED');
};

const UploadQueuePanel = () => {
    const { t } = useI18n();
    const formatSize = useFormatSize();
    const { items, cancel, cancelAll, retry, retryFailed, clearFinished } = useUploadQueueContext();
    const [isCollapsed, setIsCollapsed] = useState(false);

    if (items.length === 0) return null;

    const activeCount = items.filter(isActiveItem).length;
    const finishedCount = items.filter(isFinishedItem).length;
    const isSettled = activeCount === 0 && !items.some(isAwaitingDecision);
    const batchProgress = computeBatchProgress(items);
    const batchLabel = t('FILES_UPLOAD_BATCH_PROGRESS', {
        finished: String(finishedCount),
        total: String(items.length),
        sent: formatSize(batchProgress.sentBytes),
        size: formatSize(batchProgress.totalBytes),
    });
    const hasFailed = items.some((item) => item.status === 'failed');
    const toggleLabel = t(isCollapsed ? 'FILES_UPLOAD_EXPAND' : 'FILES_UPLOAD_COLLAPSE');

    return (
        <aside className={styles.panel} aria-label={t('FILES_UPLOAD_PANEL_TITLE')}>
            <header className={styles.header}>
                <strong className={styles.title} role="status" aria-live="polite">
                    {`${t('FILES_UPLOAD_PANEL_TITLE')} ${batchLabel}`}
                </strong>
                <Tooltip title={toggleLabel}>
                    <IconButton
                        size="small"
                        aria-label={toggleLabel}
                        onClick={() => setIsCollapsed(!isCollapsed)}
                    >
                        {isCollapsed ? <ChevronUp size={16} /> : <ChevronDown size={16} />}
                    </IconButton>
                </Tooltip>
            </header>

            {isCollapsed ? null : (
                <>
                    {activeCount > 0 ? (
                        <LinearProgress
                            className={styles.batchProgress}
                            variant="determinate"
                            value={batchProgress.percent}
                            aria-label={t('FILES_UPLOAD_PANEL_TITLE')}
                        />
                    ) : null}
                    {isSettled ? <UploadBatchSummaryLine items={items} /> : null}
                    <div className={styles.toolbar}>
                        <ConflictPolicySelect />
                        <div className={styles.toolbarActions}>
                            {activeCount > 0 ? (
                                <Button size="small" onClick={cancelAll}>
                                    {t('FILES_UPLOAD_CANCEL_ALL')}
                                </Button>
                            ) : null}
                            {hasFailed ? (
                                <Button size="small" onClick={retryFailed}>
                                    {t('FILES_UPLOAD_RETRY_FAILED')}
                                </Button>
                            ) : null}
                            {finishedCount > 0 ? (
                                <Button size="small" onClick={clearFinished}>
                                    {t('FILES_UPLOAD_CLEAR_FINISHED')}
                                </Button>
                            ) : null}
                        </div>
                    </div>

                    <ul className={styles.list}>
                        {items.map((item) => (
                            <li key={item.id} className={styles.row}>
                                <div className={styles.rowMain}>
                                    <UploadItemName item={item} />
                                    <span className={styles.fileSize}>{formatSize(item.size)}</span>
                                    <LinearProgress
                                        variant={
                                            item.status === 'checking'
                                                ? 'indeterminate'
                                                : 'determinate'
                                        }
                                        value={item.progress}
                                        aria-label={item.displayName}
                                    />
                                    <span
                                        className={
                                            item.status === 'failed'
                                                ? `${styles.status} ${styles.statusFailed}`
                                                : styles.status
                                        }
                                    >
                                        {t(statusLabelKeys[item.status])}
                                        {item.status === 'failed'
                                            ? `: ${describeFailure(item, t)}`
                                            : ''}
                                        {item.status === 'renamed' && item.savedName
                                            ? `: ${item.savedName}`
                                            : ''}
                                    </span>
                                    {item.status === 'uploading' && item.bytesPerSecond ? (
                                        <span className={styles.status}>
                                            {t('FILES_UPLOAD_SPEED', {
                                                speed: formatSize(item.bytesPerSecond),
                                            })}
                                            {item.remainingSeconds === undefined
                                                ? ''
                                                : ` · ${t('FILES_UPLOAD_REMAINING', {
                                                      time: formatRemainingTime(
                                                          item.remainingSeconds,
                                                          t
                                                      ),
                                                  })}`}
                                        </span>
                                    ) : null}
                                </div>
                                {isActiveItem(item) ? (
                                    <Tooltip title={t('FILES_UPLOAD_CANCEL')}>
                                        <IconButton
                                            size="small"
                                            aria-label={`${t('FILES_UPLOAD_CANCEL')} ${item.displayName}`}
                                            onClick={() => cancel(item.id)}
                                        >
                                            <X size={16} />
                                        </IconButton>
                                    </Tooltip>
                                ) : null}
                                {isRetryableItem(item) ? (
                                    <Tooltip title={t('FILES_UPLOAD_RETRY')}>
                                        <IconButton
                                            size="small"
                                            aria-label={`${t('FILES_UPLOAD_RETRY')} ${item.displayName}`}
                                            onClick={() => retry(item.id)}
                                        >
                                            <RotateCcw size={16} />
                                        </IconButton>
                                    </Tooltip>
                                ) : null}
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </aside>
    );
};

export default UploadQueuePanel;
