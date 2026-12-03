import type { Job } from '@/types/jobs';

export const JOBS_LIST_QUERY_KEY = 'jobs-list';
export const JOB_DETAIL_QUERY_KEY = 'job-detail';
export const JOB_STEPS_QUERY_KEY = 'job-steps';
export const JOBS_REFRESH_INTERVAL_MS = 3000;

const IN_PROGRESS_STATUSES: readonly string[] = ['queued', 'running'];

export const isJobInProgress = (job: Job): boolean => IN_PROGRESS_STATUSES.includes(job.status);

export const buildJobStatusKey = (status: string): string => `JOB_STATUS_${status.toUpperCase()}`;

const KNOWN_STEP_TYPES: readonly string[] = [
    'scan_filesystem',
    'diff_against_db',
    'metadata',
    'checksum',
    'persist',
    'thumbnail',
    'playlist_index',
    'mark_deleted',
    'takeout_extract',
    'ollama_model_pull',
    'ai_playlist_cluster',
    'backup_run',
    'tier_migration',
    'email_fetch',
    'email_prefilter',
    'email_analyze',
    'remote_fetch',
    'capture_promote',
    'image_classify_enumerate',
    'image_classify_batch',
    'image_metadata_reconcile',
    'audio_metadata_reconcile',
    'document_text_index',
    'video_metadata_reconcile',
    'video_playlist_rebuild',
    'fill_missing_stages',
];

export const buildJobStepTypeKey = (stepType: string): string =>
    KNOWN_STEP_TYPES.includes(stepType)
        ? `JOB_STEP_TYPE_${stepType.toUpperCase()}`
        : 'JOB_STEP_TYPE_UNKNOWN';
