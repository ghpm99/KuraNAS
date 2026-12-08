import { appRoutes } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { formatDate, formatSize } from '@/utils';
import { AlertCircle, HardDrive, LibraryBig } from 'lucide-react';
import { Skeleton } from '@mui/material';
import type { ReactNode } from 'react';
import HomeBlock from './HomeBlock';
import HomeBlockError from './HomeBlockError';
import type { HomeQueryFailure } from './homeQueryFailure';
import styles from './HomeScreen.module.css';
import useHomeStatusBlock from './useHomeStatusBlock';

const getAnalyticsStatusKey = (status: 'ok' | 'scanning' | 'error') => {
    switch (status) {
        case 'scanning':
            return 'ANALYTICS_STATUS_SCANNING';
        case 'error':
            return 'ANALYTICS_STATUS_ERROR';
        default:
            return 'ANALYTICS_STATUS_OK';
    }
};

interface StatusPartProps {
    sectionName: string;
    isLoading: boolean;
    failure: HomeQueryFailure | null;
    children: ReactNode;
}

const StatusPart = ({ sectionName, isLoading, failure, children }: StatusPartProps) => {
    if (isLoading) {
        return <Skeleton variant="rounded" height={120} />;
    }
    if (failure) {
        return <HomeBlockError sectionName={sectionName} failure={failure} />;
    }

    return <>{children}</>;
};

const HomeStatusBlock = () => {
    const { t } = useI18n();
    const { storage, health, isStorageLoading, isHealthLoading, storageFailure, healthFailure } =
        useHomeStatusBlock();

    return (
        <HomeBlock
            title={t('STATUS_SYSTEM_TITLE')}
            description={t('HOME_STATUS_DESCRIPTION')}
            linkLabel={t('ANALYTICS')}
            linkTo={appRoutes.analytics}
            isLoading={isStorageLoading && isHealthLoading}
            isEmpty={false}
            emptyMessage={t('HOME_STATUS_DESCRIPTION')}
            skeletonCount={1}
            skeletonVariant="rounded"
            skeletonHeight={180}
            className={styles.statusPanel}
        >
            <div className={styles.statusGrid}>
                <StatusPart
                    sectionName={t('HOME_STORAGE_LABEL')}
                    isLoading={isStorageLoading}
                    failure={storageFailure}
                >
                    {storage ? (
                        <div className={styles.statusCard}>
                            <div className={styles.statusLabel}>
                                <HardDrive size={16} />
                                <span>{t('HOME_STORAGE_LABEL')}</span>
                            </div>
                            <strong className={styles.statusValue}>
                                {`${formatSize(storage.used_bytes)} / ${formatSize(storage.total_bytes)}`}
                            </strong>
                            <span className={styles.statusHelp}>
                                {formatSize(storage.free_bytes)}
                            </span>
                        </div>
                    ) : null}
                </StatusPart>
                <StatusPart
                    sectionName={t('HOME_HEALTH_LABEL')}
                    isLoading={isHealthLoading}
                    failure={healthFailure}
                >
                    {health ? (
                        <>
                            <div className={styles.statusCard}>
                                <div className={styles.statusLabel}>
                                    <LibraryBig size={16} />
                                    <span>{t('HOME_INDEX_LABEL')}</span>
                                </div>
                                <strong className={styles.statusValue}>
                                    {health.indexed_files.toLocaleString()}
                                </strong>
                                <span className={styles.statusHelp}>
                                    {t(getAnalyticsStatusKey(health.status))}
                                </span>
                            </div>
                            <div className={styles.statusCard}>
                                <div className={styles.statusLabel}>
                                    <AlertCircle size={16} />
                                    <span>{t('HOME_ERRORS_LABEL')}</span>
                                </div>
                                <strong className={styles.statusValue}>
                                    {health.errors_last_24h.toLocaleString()}
                                </strong>
                                <span className={styles.statusHelp}>
                                    {health.last_scan_at
                                        ? formatDate(health.last_scan_at)
                                        : t('HOME_LAST_SCAN_EMPTY')}
                                </span>
                            </div>
                        </>
                    ) : null}
                </StatusPart>
            </div>
        </HomeBlock>
    );
};

export default HomeStatusBlock;
