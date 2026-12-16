import useI18n from '@/components/i18n/provider/i18nContext';
import { summarizeBatch, type UploadBatchSummary } from './uploadBatchProgress';
import type { UploadItem } from './uploadQueueTypes';
import styles from './uploadQueuePanel.module.css';

const summaryKeys: Record<keyof UploadBatchSummary, string> = {
    sent: 'FILES_UPLOAD_SUMMARY_SENT',
    alreadyExisted: 'FILES_UPLOAD_SUMMARY_ALREADY_EXISTED',
    skipped: 'FILES_UPLOAD_SUMMARY_SKIPPED',
    failed: 'FILES_UPLOAD_SUMMARY_FAILED',
    canceled: 'FILES_UPLOAD_SUMMARY_CANCELED',
};

const UploadBatchSummaryLine = ({ items }: { items: UploadItem[] }) => {
    const { t } = useI18n();
    const summary = summarizeBatch(items);
    const categories = (Object.keys(summaryKeys) as Array<keyof UploadBatchSummary>).filter(
        (category) => summary[category] > 0
    );

    if (categories.length === 0) return null;

    return (
        <p className={styles.summary} data-testid="upload-batch-summary">
            {categories
                .map((category) => t(summaryKeys[category], { count: String(summary[category]) }))
                .join(' · ')}
        </p>
    );
};

export default UploadBatchSummaryLine;
