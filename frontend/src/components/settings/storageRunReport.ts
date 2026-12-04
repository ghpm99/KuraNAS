import type { StorageRunReport } from '@/types/storageRunReport';

export const finishedStorageRunOutcomes = [
    'completed',
    'completed_with_failures',
    'failed',
] as const;

export type FinishedStorageRunOutcome = (typeof finishedStorageRunOutcomes)[number];

const isKnownOutcome = (outcome: unknown): outcome is FinishedStorageRunOutcome =>
    typeof outcome === 'string' &&
    (finishedStorageRunOutcomes as readonly string[]).includes(outcome);

const isFiniteNumber = (candidate: unknown): candidate is number =>
    typeof candidate === 'number' && Number.isFinite(candidate);

const isFailedItem = (failedItem: unknown): boolean => {
    const candidate = failedItem as { path?: unknown; reason?: unknown } | null | undefined;
    return typeof candidate?.path === 'string' && typeof candidate.reason === 'string';
};

export const isStorageRunReport = (report: unknown): report is StorageRunReport => {
    const candidate = report as Partial<StorageRunReport> | null | undefined;
    if (typeof candidate?.has_report !== 'boolean') return false;
    if (!candidate.has_report) return true;
    return (
        isKnownOutcome(candidate.outcome) &&
        isFiniteNumber(candidate.duration_ms) &&
        isFiniteNumber(candidate.copied) &&
        isFiniteNumber(candidate.versioned) &&
        isFiniteNumber(candidate.purged) &&
        isFiniteNumber(candidate.demoted) &&
        isFiniteNumber(candidate.promoted) &&
        isFiniteNumber(candidate.failures) &&
        Array.isArray(candidate.failed_items) &&
        candidate.failed_items.every(isFailedItem)
    );
};
