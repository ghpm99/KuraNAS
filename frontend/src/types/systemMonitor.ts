import type { Pagination } from '@/types/pagination';

export type SystemMonitorState = 'healthy' | 'ongoing_problem' | 'recent_problem' | 'unavailable';

export type SystemMonitorSeverity = 'info' | 'warning' | 'critical';

export type SystemMonitorKind =
    | 'freeze'
    | 'link_down'
    | 'network_isolated'
    | 'disk_error'
    | 'volume_missing'
    | 'slow_request'
    | 'unexpected_shutdown';

export type SystemMonitorStatus = {
    monitoring_since: string | null;
    components: {
        id: string;
        label: string;
        state: SystemMonitorState;
        last_incident_at: string | null;
    }[];
    sources: { id: string; label: string; is_available: boolean; reason: string }[];
};

export type SystemMonitorIncident = {
    id: number;
    kind: SystemMonitorKind;
    kind_label: string;
    severity: SystemMonitorSeverity;
    severity_label: string;
    component: string;
    title: string;
    started_at: string;
    ended_at: string | null;
    duration_ms: number;
    duration_label: string;
    occurrence_count: number;
};

export type SystemMonitorIncidentsPage = Pagination<SystemMonitorIncident>;

export type SystemMonitorEvidence = {
    observed_at: string;
    source: string;
    description: string;
    raw_text: string;
};

export type SystemMonitorSummary = {
    kinds: { kind: SystemMonitorKind; kind_label: string; incident_count: number }[];
    downtime_ms: number;
    downtime_label: string;
};

export type SystemMonitorPeriod = 'day' | 'week' | 'month' | 'all';

export type SystemMonitorFilters = {
    kind: SystemMonitorKind | '';
    severity: SystemMonitorSeverity | '';
    period: SystemMonitorPeriod;
};
