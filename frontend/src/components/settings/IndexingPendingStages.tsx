import { CircularProgress } from '@mui/material';
import { useQuery } from '@tanstack/react-query';
import useI18n from '@/components/i18n/provider/i18nContext';
import { getPendingStages, type PendingStages } from '@/service/indexing';
import IndexingBlockError from './IndexingBlockError';
import styles from './IndexingStatusPanel.module.css';

const PENDING_REFETCH_INTERVAL_MS = 30000;

const pendingStageRows: { stage: keyof PendingStages; labelKey: string }[] = [
    { stage: 'checksum', labelKey: 'SETTINGS_INDEXING_PENDING_CHECKSUM' },
    { stage: 'metadata', labelKey: 'SETTINGS_INDEXING_PENDING_METADATA' },
    { stage: 'thumbnail', labelKey: 'SETTINGS_INDEXING_PENDING_THUMBNAIL' },
    { stage: 'documentText', labelKey: 'SETTINGS_INDEXING_PENDING_DOCUMENT_TEXT' },
];

const IndexingPendingStages = () => {
    const { t } = useI18n();
    const pendingStagesQuery = useQuery({
        queryKey: ['indexing', 'pending-stages'],
        queryFn: getPendingStages,
        retry: false,
        refetchInterval: PENDING_REFETCH_INTERVAL_MS,
    });
    const pendingStages = pendingStagesQuery.data;

    const renderBody = () => {
        if (pendingStagesQuery.isError) {
            return (
                <IndexingBlockError
                    error={pendingStagesQuery.error}
                    fallbackMessageKey="SETTINGS_INDEXING_PENDING_ERROR"
                    onRetry={() => void pendingStagesQuery.refetch()}
                />
            );
        }
        if (pendingStages === undefined) {
            return (
                <span role="status" className={styles.facts}>
                    <CircularProgress size={16} />
                    {t('SETTINGS_INDEXING_PENDING_LOADING')}
                </span>
            );
        }
        return (
            <ul className={styles.facts}>
                {pendingStageRows.map(({ stage, labelKey }) => (
                    <li key={stage}>
                        {t(labelKey)}: {pendingStages[stage]}
                    </li>
                ))}
            </ul>
        );
    };

    return (
        <div className={styles.block}>
            <h3 className={styles.blockTitle}>{t('SETTINGS_INDEXING_PENDING_TITLE')}</h3>
            {renderBody()}
        </div>
    );
};

export default IndexingPendingStages;
