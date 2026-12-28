import { MenuItem, TextField } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import type {
    SystemMonitorFilters,
    SystemMonitorKind,
    SystemMonitorPeriod,
    SystemMonitorSeverity,
} from '@/types/systemMonitor';
import styles from './SystemMonitorSettingsSection.module.css';

const kindLabelKeys: Record<SystemMonitorKind, string> = {
    freeze: 'SYSTEM_MONITOR_KIND_FREEZE',
    link_down: 'SYSTEM_MONITOR_KIND_LINK_DOWN',
    network_isolated: 'SYSTEM_MONITOR_KIND_NETWORK_ISOLATED',
    disk_error: 'SYSTEM_MONITOR_KIND_DISK_ERROR',
    volume_missing: 'SYSTEM_MONITOR_KIND_VOLUME_MISSING',
    slow_request: 'SYSTEM_MONITOR_KIND_SLOW_REQUEST',
    unexpected_shutdown: 'SYSTEM_MONITOR_KIND_UNEXPECTED_SHUTDOWN',
};

const severityLabelKeys: Record<SystemMonitorSeverity, string> = {
    critical: 'SYSTEM_MONITOR_SEVERITY_CRITICAL',
    warning: 'SYSTEM_MONITOR_SEVERITY_WARNING',
    info: 'SYSTEM_MONITOR_SEVERITY_INFO',
};

const periodLabelKeys: Record<SystemMonitorPeriod, string> = {
    day: 'SYSTEM_MONITOR_PERIOD_DAY',
    week: 'SYSTEM_MONITOR_PERIOD_WEEK',
    month: 'SYSTEM_MONITOR_PERIOD_MONTH',
    all: 'SYSTEM_MONITOR_PERIOD_ALL',
};

const allLabelKeys = { '': 'SYSTEM_MONITOR_FILTER_ALL' };

type FilterFieldProps = {
    labelKey: string;
    selected: string;
    optionLabelKeys: Record<string, string>;
    onSelect: (option: string) => void;
};

const FilterField = ({ labelKey, selected, optionLabelKeys, onSelect }: FilterFieldProps) => {
    const { t } = useI18n();
    return (
        <TextField
            select
            size="small"
            id={labelKey}
            label={t(labelKey)}
            value={selected}
            onChange={(event) => onSelect(event.target.value)}
            slotProps={{
                inputLabel: { shrink: true },
                select: { displayEmpty: true },
            }}
        >
            {Object.entries(optionLabelKeys).map(([option, optionLabelKey]) => (
                <MenuItem key={option} value={option}>
                    {t(optionLabelKey)}
                </MenuItem>
            ))}
        </TextField>
    );
};

type SystemMonitorFilterBarProps = {
    filters: SystemMonitorFilters;
    onChange: (filters: SystemMonitorFilters) => void;
};

const SystemMonitorFilterBar = ({ filters, onChange }: SystemMonitorFilterBarProps) => (
    <div className={styles.filters}>
        <FilterField
            labelKey="SYSTEM_MONITOR_FILTER_KIND"
            selected={filters.kind}
            optionLabelKeys={{ ...allLabelKeys, ...kindLabelKeys }}
            onSelect={(kind) =>
                onChange({ ...filters, kind: kind as SystemMonitorFilters['kind'] })
            }
        />
        <FilterField
            labelKey="SYSTEM_MONITOR_FILTER_SEVERITY"
            selected={filters.severity}
            optionLabelKeys={{ ...allLabelKeys, ...severityLabelKeys }}
            onSelect={(severity) =>
                onChange({ ...filters, severity: severity as SystemMonitorFilters['severity'] })
            }
        />
        <FilterField
            labelKey="SYSTEM_MONITOR_FILTER_PERIOD"
            selected={filters.period}
            optionLabelKeys={periodLabelKeys}
            onSelect={(period) => onChange({ ...filters, period: period as SystemMonitorPeriod })}
        />
    </div>
);

export default SystemMonitorFilterBar;
