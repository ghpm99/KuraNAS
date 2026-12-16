import { appRoutes } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { formatDate } from '@/utils';
import { useFormatSize } from '@/shared/hooks/useFormatSize';
import { buildSettingsSectionUrl } from '@/shared/navigation/targetRoute';
import { AlertCircle, DatabaseBackup, HardDrive, LibraryBig, ListChecks } from 'lucide-react';
import { Link as RouterLink } from 'react-router-dom';
import { Skeleton } from '@mui/material';
import type { ReactNode } from 'react';
import HomeBlock from './HomeBlock';
import HomeBlockError from './HomeBlockError';
import type { HomeQueryFailure } from './homeQueryFailure';
import styles from './HomeScreen.module.css';
import { hasIndexingProblem, resolveHomeBackupState } from './homeStatusProblems';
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

interface StatusCardLinkProps {
    to: string;
    hasProblem: boolean;
    problemLabel: string;
    children: ReactNode;
}

const StatusCardLink = ({ to, hasProblem, problemLabel, children }: StatusCardLinkProps) => (
    <RouterLink
        to={to}
        className={`${styles.statusCard} ${styles.statusCardLink} ${hasProblem ? styles.statusCardProblem : ''}`}
        aria-label={hasProblem ? problemLabel : undefined}
        data-problem={hasProblem ? 'true' : undefined}
    >
        {children}
    </RouterLink>
);

const HomeStatusBlock = () => {
    const { t } = useI18n();
    const formatSize = useFormatSize();
    const {
        storage,
        health,
        backupStatus,
        activeJobs,
        isStorageLoading,
        isHealthLoading,
        isBackupStatusLoading,
        isActiveJobsLoading,
        storageFailure,
        healthFailure,
        backupStatusFailure,
        activeJobsFailure,
    } = useHomeStatusBlock();
    const indexingUrl = buildSettingsSectionUrl('indexing');
    const backupUrl = buildSettingsSectionUrl('backup');
    const isIndexingProblem = health ? hasIndexingProblem(health) : false;
    const backupState = backupStatus ? resolveHomeBackupState(backupStatus) : null;
    const backupLabelByState = {
        disabled: 'HOME_BACKUP_DISABLED',
        'never-ran': 'HOME_BACKUP_NEVER_RAN',
        running: 'HOME_BACKUP_RUNNING',
        problem: 'HOME_BACKUP_PROBLEM',
        'up-to-date': 'HOME_BACKUP_UP_TO_DATE',
    } as const;

    return (
        <HomeBlock
            title={t('STATUS_SYSTEM_TITLE')}
            description={t('HOME_STATUS_DESCRIPTION')}
            linkLabel={t('ANALYTICS')}
            linkTo={appRoutes.analytics}
            isLoading={
                isStorageLoading && isHealthLoading && isBackupStatusLoading && isActiveJobsLoading
            }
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
                            <StatusCardLink
                                to={indexingUrl}
                                hasProblem={isIndexingProblem}
                                problemLabel={`${t('HOME_PROBLEM_LABEL')}: ${t('HOME_INDEX_LABEL')}`}
                            >
                                <div className={styles.statusLabel}>
                                    <LibraryBig size={16} />
                                    <span>{t('HOME_INDEX_LABEL')}</span>
                                </div>
                                <strong className={styles.statusValue}>
                                    {(health.indexed_files ?? 0).toLocaleString()}
                                </strong>
                                <span className={styles.statusHelp}>
                                    {t(getAnalyticsStatusKey(health.status))}
                                </span>
                            </StatusCardLink>
                            <StatusCardLink
                                to={indexingUrl}
                                hasProblem={isIndexingProblem}
                                problemLabel={`${t('HOME_PROBLEM_LABEL')}: ${t('HOME_ERRORS_LABEL')}`}
                            >
                                <div className={styles.statusLabel}>
                                    <AlertCircle size={16} />
                                    <span>{t('HOME_ERRORS_LABEL')}</span>
                                </div>
                                <strong className={styles.statusValue}>
                                    {(health.errors_last_24h ?? 0).toLocaleString()}
                                </strong>
                                <span className={styles.statusHelp}>
                                    {health.last_scan_at
                                        ? formatDate(health.last_scan_at)
                                        : t('HOME_LAST_SCAN_EMPTY')}
                                </span>
                            </StatusCardLink>
                        </>
                    ) : null}
                </StatusPart>
                <StatusPart
                    sectionName={t('HOME_BACKUP_LABEL')}
                    isLoading={isBackupStatusLoading}
                    failure={backupStatusFailure}
                >
                    {backupStatus && backupState ? (
                        <StatusCardLink
                            to={backupUrl}
                            hasProblem={backupState === 'problem'}
                            problemLabel={`${t('HOME_PROBLEM_LABEL')}: ${t('HOME_BACKUP_LABEL')}`}
                        >
                            <div className={styles.statusLabel}>
                                <DatabaseBackup size={16} />
                                <span>{t('HOME_BACKUP_LABEL')}</span>
                            </div>
                            <strong className={styles.statusValue}>
                                {t(backupLabelByState[backupState])}
                            </strong>
                            <span className={styles.statusHelp}>
                                {backupState === 'problem' && backupStatus.last_error
                                    ? backupStatus.last_error
                                    : backupStatus.ended_at
                                      ? formatDate(backupStatus.ended_at)
                                      : ''}
                            </span>
                        </StatusCardLink>
                    ) : null}
                </StatusPart>
                <StatusPart
                    sectionName={t('HOME_JOBS_LABEL')}
                    isLoading={isActiveJobsLoading}
                    failure={activeJobsFailure}
                >
                    {activeJobs ? (
                        <StatusCardLink to={appRoutes.jobs} hasProblem={false} problemLabel="">
                            <div className={styles.statusLabel}>
                                <ListChecks size={16} />
                                <span>{t('HOME_JOBS_LABEL')}</span>
                            </div>
                            <strong className={styles.statusValue}>
                                {t('HOME_JOBS_IN_PROGRESS', { count: String(activeJobs.total) })}
                            </strong>
                            <span className={styles.statusHelp}>
                                {t('HOME_JOBS_BREAKDOWN', {
                                    running: String(activeJobs.running),
                                    queued: String(activeJobs.queued),
                                })}
                            </span>
                        </StatusCardLink>
                    ) : null}
                </StatusPart>
            </div>
        </HomeBlock>
    );
};

export default HomeStatusBlock;
