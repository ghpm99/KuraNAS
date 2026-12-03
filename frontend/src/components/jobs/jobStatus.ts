import type { Job } from '@/types/jobs';

export const JOBS_LIST_QUERY_KEY = 'jobs-list';

const IN_PROGRESS_STATUSES: readonly string[] = ['queued', 'running'];

export const isJobInProgress = (job: Job): boolean => IN_PROGRESS_STATUSES.includes(job.status);

export const buildJobStatusKey = (status: string): string => `JOB_STATUS_${status.toUpperCase()}`;
