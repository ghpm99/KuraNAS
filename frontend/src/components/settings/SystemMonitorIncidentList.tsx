import { CircularProgress } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import ListFeedback from '@/components/listFeedback/ListFeedback';
import type { SystemMonitorFilters } from '@/types/systemMonitor';
import SystemMonitorIncidentRow from './SystemMonitorIncidentRow';
import useSystemMonitorIncidents from './useSystemMonitorIncidents';
import styles from './SystemMonitorSettingsSection.module.css';

type SystemMonitorIncidentListProps = {
    filters: SystemMonitorFilters;
    emptyMessage: string;
};

const SystemMonitorIncidentList = ({ filters, emptyMessage }: SystemMonitorIncidentListProps) => {
    const { t } = useI18n();
    const incidentList = useSystemMonitorIncidents(filters);

    if (incidentList.isLoading) return <CircularProgress size={20} />;

    return (
        <div className={styles.incidentsViewport}>
            <ListFeedback
                isEmpty={incidentList.incidents.length === 0}
                isError={incidentList.isError}
                isNextPageError={incidentList.isNextPageError}
                errorTitle={t('SYSTEM_MONITOR_INCIDENTS_LOAD_ERROR')}
                errorMessage={incidentList.errorMessage}
                onRetry={incidentList.retryFailedPage}
                hasNextPage={incidentList.hasNextPage}
                isFetchingNextPage={incidentList.isFetchingNextPage}
                onLoadMore={incidentList.loadMore}
                emptyState={<p className={styles.muted}>{emptyMessage}</p>}
            >
                <ul className={styles.incidents}>
                    {incidentList.incidents.map((incident) => (
                        <SystemMonitorIncidentRow key={incident.id} incident={incident} />
                    ))}
                </ul>
            </ListFeedback>
        </div>
    );
};

export default SystemMonitorIncidentList;
