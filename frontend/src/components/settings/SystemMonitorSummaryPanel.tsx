import { Chip, CircularProgress } from '@mui/material';
import { useQuery } from '@tanstack/react-query';
import useI18n from '@/components/i18n/provider/i18nContext';
import { getSystemMonitorSummary } from '@/service/systemMonitor';
import type { SystemMonitorPeriod } from '@/types/systemMonitor';
import SettingsSectionLoadError from './SettingsSectionLoadError';
import styles from './SystemMonitorSettingsSection.module.css';

const SystemMonitorSummaryPanel = ({ period }: { period: SystemMonitorPeriod }) => {
    const { t } = useI18n();
    const summaryQuery = useQuery({
        queryKey: ['system-monitor', 'summary', period],
        queryFn: () => getSystemMonitorSummary(period),
        retry: false,
    });

    if (summaryQuery.isPending) return <CircularProgress size={20} />;
    if (!summaryQuery.data?.kinds) {
        return (
            <SettingsSectionLoadError
                error={summaryQuery.error}
                fallbackMessageKey="SYSTEM_MONITOR_SUMMARY_LOAD_ERROR"
                onRetry={() => void summaryQuery.refetch()}
            />
        );
    }
    if (summaryQuery.data.kinds.length === 0) return null;

    return (
        <div className={styles.summary}>
            <strong>
                {t('SYSTEM_MONITOR_SUMMARY_DOWNTIME', {
                    duration: summaryQuery.data.downtime_label,
                })}
            </strong>
            {summaryQuery.data.kinds.map((kindSummary) => (
                <Chip
                    key={kindSummary.kind}
                    size="small"
                    variant="outlined"
                    label={t('SYSTEM_MONITOR_SUMMARY_KIND', {
                        kind: kindSummary.kind_label,
                        count: String(kindSummary.incident_count),
                    })}
                />
            ))}
        </div>
    );
};

export default SystemMonitorSummaryPanel;
