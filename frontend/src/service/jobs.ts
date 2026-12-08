import { apiBase } from '@/service';
import type { ActiveJobCount, Job, JobStep, ListJobsParams } from '@/types/jobs';
import type { Pagination } from '@/types/pagination';

export const getJob = async (id: number): Promise<Job> => {
	const response = await apiBase.get<Job>(`/jobs/${id}`);
	return response.data;
};

export const listJobs = async ({
	status,
	type,
	priority,
	sort,
	order,
	page,
	pageSize,
}: ListJobsParams): Promise<Pagination<Job>> => {
	const response = await apiBase.get<Pagination<Job>>('/jobs', {
		params: { status, type, priority, sort, order, page, page_size: pageSize },
	});
	if (!Array.isArray(response.data?.items)) {
		throw new Error('invalid jobs response');
	}
	return response.data;
};

export const getJobSteps = async (id: number): Promise<JobStep[]> => {
	const response = await apiBase.get<JobStep[]>(`/jobs/${id}/steps`);
	if (!Array.isArray(response.data)) {
		throw new Error('invalid job steps response');
	}
	return response.data;
};

export const cancelJob = async (id: number): Promise<void> => {
	await apiBase.post(`/jobs/${id}/cancel`);
};

export const retryJob = async (id: number): Promise<Job> => {
	const response = await apiBase.post<Job>(`/jobs/${id}/retry`);
	if (typeof response.data?.id !== 'number') {
		throw new Error('invalid retried job response');
	}
	return response.data;
};

export const getActiveJobCount = async (): Promise<ActiveJobCount> => {
	const response = await apiBase.get<ActiveJobCount>('/jobs/active-count');
	if (typeof response.data?.total !== 'number') {
		throw new Error('invalid active job count response');
	}
	return response.data;
};
