import useI18n from '@/components/i18n/provider/i18nContext';
import { formatRemainingTime } from '@/shared/transfer/formatRemainingTime';
import { useFormatSize } from '@/shared/hooks/useFormatSize';
import ErrorState from '@/components/errorState/errorState';
import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import LinearProgress from '@mui/material/LinearProgress';
import Typography from '@mui/material/Typography';
import TakeoutImportProgress from './TakeoutImportProgress';
import type { TakeoutQueueEntry } from './takeoutUploadQueue';

type TakeoutQueueItemProps = {
    entry: TakeoutQueueEntry;
    onCancel: (entryId: string) => void;
    onRetry: (entryId: string) => void;
};

const isCancelable = (entry: TakeoutQueueEntry): boolean =>
    entry.state === 'queued' || entry.state === 'uploading' || entry.state === 'waitingConnection';

const uploadPercentage = (entry: TakeoutQueueEntry): number =>
    entry.file.size === 0
        ? 100
        : Math.min(100, Math.round((entry.uploadedBytes / entry.file.size) * 100));

const describeTransferRate = (
    entry: TakeoutQueueEntry,
    t: (key: string, params?: Record<string, string>) => string,
    formatSize: (size: number) => string
): string => {
    const speedText = t('FILES_UPLOAD_SPEED', { speed: formatSize(entry.bytesPerSecond ?? 0) });
    if (entry.remainingSeconds === undefined) return speedText;
    const remainingText = t('FILES_UPLOAD_REMAINING', {
        time: formatRemainingTime(entry.remainingSeconds, t),
    });
    return `${speedText} · ${remainingText}`;
};

const TakeoutQueueItem = ({ entry, onCancel, onRetry }: TakeoutQueueItemProps) => {
    const { t } = useI18n();
    const formatSize = useFormatSize();
    const uploadErrorTitle = t('TAKEOUT_UPLOAD_ERROR');
    const uploadErrorDetail =
        entry.errorMessage === uploadErrorTitle ? undefined : entry.errorMessage;

    return (
        <div>
            <Typography variant="body2">
                {entry.file.name} ({formatSize(entry.file.size)})
            </Typography>

            {entry.state === 'queued' ? (
                <Typography variant="body2">{t('TAKEOUT_QUEUE_WAITING')}</Typography>
            ) : null}

            {entry.state === 'uploading' ? (
                <>
                    <LinearProgress variant="determinate" value={uploadPercentage(entry)} />
                    <Typography variant="body2">
                        {t('TAKEOUT_UPLOAD_PROGRESS', {
                            sent: formatSize(entry.uploadedBytes),
                            total: formatSize(entry.file.size),
                        })}
                    </Typography>
                    {entry.bytesPerSecond ? (
                        <Typography variant="body2">
                            {describeTransferRate(entry, t, formatSize)}
                        </Typography>
                    ) : null}
                </>
            ) : null}

            {entry.state === 'waitingConnection' ? (
                <>
                    <LinearProgress variant="determinate" value={uploadPercentage(entry)} />
                    <Typography variant="body2">
                        {t('TAKEOUT_UPLOAD_WAITING_CONNECTION')}
                    </Typography>
                </>
            ) : null}

            {entry.state === 'completing' ? (
                <>
                    <LinearProgress variant="determinate" value={100} />
                    <Typography variant="body2">{t('TAKEOUT_PROCESSING')}</Typography>
                </>
            ) : null}

            {isCancelable(entry) ? (
                <Button size="small" onClick={() => onCancel(entry.id)}>
                    {t('TAKEOUT_CANCEL')}
                </Button>
            ) : null}

            {entry.state === 'canceled' ? (
                <Typography variant="body2">{t('TAKEOUT_CANCELED')}</Typography>
            ) : null}

            {entry.state === 'canceled' && entry.errorMessage !== '' ? (
                <Alert severity="error">{entry.errorMessage}</Alert>
            ) : null}

            {entry.state === 'done' ? (
                <Alert severity="success">{t('TAKEOUT_UPLOAD_COMPLETE')}</Alert>
            ) : null}

            {entry.state === 'done' && entry.importId !== null ? (
                <TakeoutImportProgress
                    importId={entry.importId}
                    onRetry={() => onRetry(entry.id)}
                />
            ) : null}

            {entry.state === 'error' ? (
                <ErrorState
                    title={uploadErrorTitle}
                    backendMessage={uploadErrorDetail}
                    onRetry={() => onRetry(entry.id)}
                />
            ) : null}

            {entry.state === 'rejected' ? (
                <Alert severity="error">{entry.errorMessage}</Alert>
            ) : null}
        </div>
    );
};

export default TakeoutQueueItem;
