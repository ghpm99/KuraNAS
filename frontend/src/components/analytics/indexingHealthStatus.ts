import type { HealthStatus } from '@/types/analytics';

export type IndexingHealthChipColor = 'error' | 'warning' | 'success';

const statusLabelKeys: Record<HealthStatus['status'], string> = {
    ok: 'ANALYTICS_STATUS_OK',
    scanning: 'ANALYTICS_STATUS_SCANNING',
    error: 'ANALYTICS_STATUS_ERROR',
};

const statusChipColors: Record<HealthStatus['status'], IndexingHealthChipColor> = {
    ok: 'success',
    scanning: 'warning',
    error: 'error',
};

export const indexingHealthLabelKey = (status: HealthStatus['status'] | undefined): string =>
    statusLabelKeys[status ?? 'ok'] ?? statusLabelKeys.ok;

export const indexingHealthChipColor = (
    status: HealthStatus['status'] | undefined
): IndexingHealthChipColor => statusChipColors[status ?? 'ok'] ?? statusChipColors.ok;
