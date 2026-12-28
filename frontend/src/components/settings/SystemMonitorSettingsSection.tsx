import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { getSystemMonitorStatus } from '@/service/systemMonitor';
import type { SystemMonitorFilters } from '@/types/systemMonitor';
import SystemMonitorFilterBar from './SystemMonitorFilterBar';
import SystemMonitorIncidentList from './SystemMonitorIncidentList';
import SystemMonitorStatusPanel from './SystemMonitorStatusPanel';
import SystemMonitorSummaryPanel from './SystemMonitorSummaryPanel';
import { formatIncidentInstant } from './systemMonitorInstant';
import styles from './SystemMonitorSettingsSection.module.css';

const statusRefreshInterval = 30_000;
const initialFilters: SystemMonitorFilters = { kind: '', severity: '', period: 'week' };

const SystemMonitorSettingsSection = ({ className = '' }: { className?: string }) => {
    const { t } = useI18n();
    const languageTag = useAppLanguageTag();
    const [filters, setFilters] = useState(initialFilters);
    const statusQuery = useQuery({
        queryKey: ['system-monitor', 'status'],
        queryFn: getSystemMonitorStatus,
        refetchInterval: statusRefreshInterval,
        retry: false,
    });

    const emptyMessage = (): string => {
        if (filters.kind || filters.severity || filters.period !== 'all') {
            return t('SYSTEM_MONITOR_EMPTY_FILTERED');
        }
        const monitoringSince = statusQuery.data?.monitoring_since;
        return monitoringSince
            ? t('SYSTEM_MONITOR_EMPTY_SINCE', {
                  date: formatIncidentInstant(monitoringSince, languageTag),
              })
            : t('SYSTEM_MONITOR_EMPTY');
    };

    return (
        <section className={`${className} ${styles.section}`.trim()}>
            <div className={styles.header}>
                <h2 className={styles.title}>{t('SETTINGS_SYSTEM_MONITOR_TITLE')}</h2>
                <p className={styles.muted}>{t('SETTINGS_SYSTEM_MONITOR_DESCRIPTION')}</p>
            </div>
            <SystemMonitorStatusPanel
                status={statusQuery.data}
                isLoading={statusQuery.isPending}
                error={statusQuery.error}
                onRetry={() => void statusQuery.refetch()}
            />
            <SystemMonitorFilterBar filters={filters} onChange={setFilters} />
            <SystemMonitorSummaryPanel period={filters.period} />
            <SystemMonitorIncidentList filters={filters} emptyMessage={emptyMessage()} />
        </section>
    );
};

export default SystemMonitorSettingsSection;
