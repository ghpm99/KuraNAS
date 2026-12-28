import { apiBase } from '@/service';
import type {
    SystemMonitorEvidence,
    SystemMonitorFilters,
    SystemMonitorIncidentsPage,
    SystemMonitorPeriod,
    SystemMonitorStatus,
    SystemMonitorSummary,
} from '@/types/systemMonitor';

const hourInMilliseconds = 60 * 60 * 1000;

const periodHours: Record<SystemMonitorPeriod, number | null> = {
    day: 24,
    week: 7 * 24,
    month: 30 * 24,
    all: null,
};

const periodStart = (period: SystemMonitorPeriod): string | undefined => {
    const hours = periodHours[period];
    return hours === null
        ? undefined
        : new Date(Date.now() - hours * hourInMilliseconds).toISOString();
};

export const getSystemMonitorStatus = async (): Promise<SystemMonitorStatus> => {
    const response = await apiBase.get<SystemMonitorStatus>('/system-monitor/status');
    return response.data;
};

export const getSystemMonitorSummary = async (
    period: SystemMonitorPeriod
): Promise<SystemMonitorSummary> => {
    const response = await apiBase.get<SystemMonitorSummary>('/system-monitor/summary', {
        params: { from: periodStart(period) },
    });
    return response.data;
};

export const listSystemMonitorIncidents = async (
    filters: SystemMonitorFilters,
    page: number,
    pageSize: number
): Promise<SystemMonitorIncidentsPage> => {
    const response = await apiBase.get<SystemMonitorIncidentsPage>('/system-monitor/incidents', {
        params: {
            kind: filters.kind || undefined,
            severity: filters.severity || undefined,
            from: periodStart(filters.period),
            page,
            page_size: pageSize,
        },
    });
    return response.data;
};

export const listSystemMonitorEvidence = async (
    incidentId: number
): Promise<SystemMonitorEvidence[]> => {
    const response = await apiBase.get<SystemMonitorEvidence[]>(
        `/system-monitor/incidents/${incidentId}/evidence`
    );
    return response.data;
};
