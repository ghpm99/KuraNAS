import { Alert, Chip, CircularProgress } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { SystemMonitorState, SystemMonitorStatus } from '@/types/systemMonitor';
import SettingsSectionLoadError from './SettingsSectionLoadError';
import styles from './SystemMonitorSettingsSection.module.css';

const stateAppearance = {
    healthy: { color: 'success', labelKey: 'SYSTEM_MONITOR_STATE_HEALTHY' },
    ongoing_problem: { color: 'error', labelKey: 'SYSTEM_MONITOR_STATE_ONGOING_PROBLEM' },
    recent_problem: { color: 'warning', labelKey: 'SYSTEM_MONITOR_STATE_RECENT_PROBLEM' },
    unavailable: { color: 'default', labelKey: 'SYSTEM_MONITOR_STATE_UNAVAILABLE' },
} as const satisfies Record<SystemMonitorState, { color: string; labelKey: string }>;

type SystemMonitorStatusPanelProps = {
    status?: SystemMonitorStatus;
    isLoading: boolean;
    error: unknown;
    onRetry: () => void;
};

const SystemMonitorStatusPanel = ({
    status,
    isLoading,
    error,
    onRetry,
}: SystemMonitorStatusPanelProps) => {
    const { t } = useI18n();

    if (isLoading) return <CircularProgress size={20} />;
    if (!status?.components) {
        return (
            <SettingsSectionLoadError
                error={error}
                fallbackMessageKey="SYSTEM_MONITOR_STATUS_LOAD_ERROR"
                onRetry={onRetry}
            />
        );
    }

    const unavailableSources = status.sources.filter((source) => !source.is_available);

    return (
        <>
            <ul className={styles.components}>
                {status.components.map((component) => {
                    const appearance = stateAppearance[component.state];
                    return (
                        <li key={component.id} className={styles.component}>
                            <span>{component.label}</span>
                            <Chip
                                size="small"
                                color={appearance.color}
                                label={t(appearance.labelKey)}
                            />
                        </li>
                    );
                })}
            </ul>
            {unavailableSources.map((source) => (
                <Alert key={source.id} severity="info">
                    <strong>{source.label}:</strong> {source.reason}
                </Alert>
            ))}
        </>
    );
};

export default SystemMonitorStatusPanel;
