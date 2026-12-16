import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import type { UseQueryResult } from '@tanstack/react-query';
import { useState } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { formatElapsedDuration } from '@/shared/utils/formatElapsedDuration';
import { useFormatRelativeDate } from '@/shared/hooks/useFormatRelativeDate';
import type { StorageRunReport } from '@/types/storageRunReport';
import SettingsFactSlot from './SettingsFactSlot';
import styles from './StorageRunReportBlock.module.css';
import { isStorageRunReport, type FinishedStorageRunOutcome } from './storageRunReport';

export type StorageRunKind = 'tiering' | 'backup';

type StorageRunReportBlockProps = {
    query: UseQueryResult<StorageRunReport>;
    kind: StorageRunKind;
};

const outcomeKeyByValue: Record<FinishedStorageRunOutcome, string> = {
    completed: 'SETTINGS_RUN_REPORT_OUTCOME_COMPLETED',
    completed_with_failures: 'SETTINGS_RUN_REPORT_OUTCOME_COMPLETED_WITH_FAILURES',
    failed: 'SETTINGS_RUN_REPORT_OUTCOME_FAILED',
};

const MILLISECONDS_PER_SECOND = 1000;

const StorageRunReportBlock = ({ query, kind }: StorageRunReportBlockProps) => {
    const { t } = useI18n();
    const formatRelativeDate = useFormatRelativeDate();
    const [isFailureListOpen, setIsFailureListOpen] = useState(false);

    const counterLabels = (report: StorageRunReport): string[] => {
        const failuresLabel = t('SETTINGS_RUN_REPORT_FAILURES', {
            count: String(report.failures),
        });
        if (kind === 'tiering') {
            return [
                t('SETTINGS_RUN_REPORT_DEMOTED', { count: String(report.demoted) }),
                t('SETTINGS_RUN_REPORT_PROMOTED', { count: String(report.promoted) }),
                failuresLabel,
            ];
        }
        return [
            t('SETTINGS_RUN_REPORT_COPIED', { count: String(report.copied) }),
            t('SETTINGS_RUN_REPORT_VERSIONED', { count: String(report.versioned) }),
            t('SETTINGS_RUN_REPORT_PURGED', { count: String(report.purged) }),
            failuresLabel,
        ];
    };

    const renderFailedItems = (report: StorageRunReport) => {
        if (report.failed_items.length === 0) return null;
        return (
            <>
                <Button
                    size="small"
                    variant="text"
                    aria-expanded={isFailureListOpen}
                    onClick={() => setIsFailureListOpen((wasOpen) => !wasOpen)}
                >
                    {t('SETTINGS_RUN_REPORT_VIEW_FAILURES', {
                        count: String(report.failed_items.length),
                    })}
                </Button>
                {isFailureListOpen ? (
                    <ul className={styles.failedList}>
                        {report.failed_items.map((failedItem, position) => (
                            <li
                                key={`${failedItem.path}-${position}`}
                                className={styles.failedItem}
                            >
                                <span className={styles.failedPath} title={failedItem.path}>
                                    {failedItem.path}
                                </span>
                                <span className={styles.failedReason}>{failedItem.reason}</span>
                            </li>
                        ))}
                    </ul>
                ) : null}
            </>
        );
    };

    return (
        <SettingsFactSlot
            query={query}
            isValid={isStorageRunReport}
            fallbackErrorKey="SETTINGS_RUN_REPORT_ERROR"
            isRetryable
        >
            {(report) => {
                if (!report.has_report) return null;
                const endedAtLabel = formatRelativeDate(report.ended_at ?? undefined);
                const durationLabel = formatElapsedDuration(
                    report.duration_ms / MILLISECONDS_PER_SECOND
                );
                return (
                    <div className={styles.report}>
                        <div className={styles.counters}>
                            <Chip
                                variant="outlined"
                                label={`${t(outcomeKeyByValue[report.outcome as FinishedStorageRunOutcome])}${
                                    endedAtLabel ? ` · ${endedAtLabel}` : ''
                                }`}
                            />
                            <Chip
                                variant="outlined"
                                label={t('SETTINGS_RUN_REPORT_DURATION', {
                                    duration: durationLabel,
                                })}
                            />
                        </div>
                        <div className={styles.counters}>
                            {counterLabels(report).map((counterLabel) => (
                                <Chip key={counterLabel} variant="outlined" label={counterLabel} />
                            ))}
                        </div>
                        {renderFailedItems(report)}
                    </div>
                );
            }}
        </SettingsFactSlot>
    );
};

export default StorageRunReportBlock;
