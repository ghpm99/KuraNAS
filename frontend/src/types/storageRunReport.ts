export type StorageRunOutcome = 'completed' | 'completed_with_failures' | 'failed' | '';

export type StorageRunFailedItem = {
    path: string;
    reason: string;
};

export type StorageRunReport = {
    has_report: boolean;
    outcome: StorageRunOutcome;
    started_at: string | null;
    ended_at: string | null;
    duration_ms: number;
    copied: number;
    versioned: number;
    purged: number;
    demoted: number;
    promoted: number;
    failures: number;
    failed_items: StorageRunFailedItem[];
};
