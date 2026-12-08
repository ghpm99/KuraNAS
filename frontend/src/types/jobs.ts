import type { NotificationTargetType } from './notification';

export type JobStatus =
	| 'queued'
	| 'running'
	| 'completed'
	| 'failed'
	| 'canceled'
	| 'partial_fail'
	| string;

export type JobProgress = {
	total_steps: number;
	completed_steps: number;
	running_steps: number;
	failed_steps: number;
	skipped_steps: number;
	canceled_steps: number;
	progress: number;
};

export type JobPriority = 'low' | 'normal' | 'high';

export type Job = {
	id: number;
	type: string;
	type_label: string;
	priority: JobPriority;
	scope?: Record<string, unknown>;
	target_label: string;
	retryable: boolean;
	status: JobStatus;
	progress: JobProgress;
	created_at: string;
	started_at?: string;
	ended_at?: string;
	cancel_requested: boolean;
	last_error?: string;
	result_target_type: NotificationTargetType | null;
	result_target_id: string | null;
};

export type JobStep = {
	id: number;
	job_id: number;
	type: string;
	status: JobStatus;
	depends_on?: number[];
	attempts: number;
	max_attempts: number;
	last_error?: string;
	progress: number;
	payload?: unknown;
	created_at: string;
	started_at?: string;
	ended_at?: string;
};

export type ListJobsParams = {
	status?: JobStatus;
	type?: string;
	priority?: JobPriority;
	sort?: 'created_at';
	order?: 'asc' | 'desc';
	page: number;
	pageSize: number;
};

const TERMINAL_JOB_STATUSES: readonly JobStatus[] = ['completed', 'failed', 'canceled', 'partial_fail'];

export const isJobFinished = (status: JobStatus): boolean =>
	TERMINAL_JOB_STATUSES.includes(status);

export type ActiveJobCount = {
	queued: number;
	running: number;
	total: number;
};
