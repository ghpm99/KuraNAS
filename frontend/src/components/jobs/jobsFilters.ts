export const JOB_STATUS_FILTER_VALUES = [
    'queued',
    'running',
    'completed',
    'partial_fail',
    'failed',
    'canceled',
] as const;

export const JOB_TYPE_FILTER_VALUES = [
    'startup_scan',
    'upload_process',
    'fs_event',
    'reindex_folder',
    'takeout_import',
    'ollama_pull',
    'ai_playlist_cluster',
    'backup_run',
    'tier_migration',
    'email_sync',
    'remote_fetch',
    'capture_process',
    'image_classify_backfill',
    'image_metadata_reconcile',
    'audio_metadata_reconcile',
    'document_text_index',
    'video_metadata_reconcile',
    'video_playlist_rebuild',
    'processing_retry',
] as const;

export type JobsFilters = {
    status: string;
    type: string;
};

export const emptyJobsFilters: JobsFilters = { status: '', type: '' };

const STATUS_PARAM = 'status';
const TYPE_PARAM = 'type';

const keepKnownValue = (rawValue: string | null, knownValues: readonly string[]): string =>
    rawValue !== null && knownValues.includes(rawValue) ? rawValue : '';

export const parseJobsFilters = (searchParams: URLSearchParams): JobsFilters => ({
    status: keepKnownValue(searchParams.get(STATUS_PARAM), JOB_STATUS_FILTER_VALUES),
    type: keepKnownValue(searchParams.get(TYPE_PARAM), JOB_TYPE_FILTER_VALUES),
});

export const writeJobsFilters = (
    currentParams: URLSearchParams,
    filters: JobsFilters
): URLSearchParams => {
    const nextParams = new URLSearchParams(currentParams);
    nextParams.delete(STATUS_PARAM);
    nextParams.delete(TYPE_PARAM);
    if (filters.status) nextParams.set(STATUS_PARAM, filters.status);
    if (filters.type) nextParams.set(TYPE_PARAM, filters.type);
    return nextParams;
};

export const hasActiveJobsFilters = (filters: JobsFilters): boolean =>
    filters.status !== '' || filters.type !== '';
