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

export type Job = {
	id: number;
	type: string;
	status: JobStatus;
	progress: JobProgress;
	last_error?: string;
};

const TERMINAL_JOB_STATUSES: readonly JobStatus[] = ['completed', 'failed', 'canceled', 'partial_fail'];

export const isJobFinished = (status: JobStatus): boolean =>
	TERMINAL_JOB_STATUSES.includes(status);
