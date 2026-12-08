jest.mock('./index', () => ({
	apiBase: {
		get: jest.fn(),
		post: jest.fn(),
	},
}));

import { apiBase } from './index';
import { cancelJob, getActiveJobCount, getJob, getJobSteps, listJobs, retryJob } from './jobs';

const mockedApi = apiBase as unknown as {
	get: jest.Mock;
	post: jest.Mock;
};

describe('service/jobs', () => {
	beforeEach(() => {
		jest.clearAllMocks();
	});

	it('lists jobs sending filters, sort and explicit pagination', async () => {
		const page = { items: [{ id: 1 }], pagination: { page: 2, page_size: 50, has_next: false, has_prev: true } };
		mockedApi.get.mockResolvedValue({ data: page });

		const result = await listJobs({
			status: 'failed',
			sort: 'created_at',
			order: 'desc',
			page: 2,
			pageSize: 50,
		});

		expect(mockedApi.get).toHaveBeenCalledWith('/jobs', {
			params: {
				status: 'failed',
				type: undefined,
				priority: undefined,
				sort: 'created_at',
				order: 'desc',
				page: 2,
				page_size: 50,
			},
		});
		expect(result).toEqual(page);
	});

	it('throws when the jobs page has no items array', async () => {
		mockedApi.get.mockResolvedValue({ data: {} });

		await expect(listJobs({ page: 1, pageSize: 50 })).rejects.toThrow('invalid jobs response');
	});

	it('gets a job and its steps', async () => {
		mockedApi.get.mockResolvedValueOnce({ data: { id: 7 } });
		mockedApi.get.mockResolvedValueOnce({ data: [{ id: 1, job_id: 7 }] });

		expect(await getJob(7)).toEqual({ id: 7 });
		expect(await getJobSteps(7)).toEqual([{ id: 1, job_id: 7 }]);
		expect(mockedApi.get).toHaveBeenNthCalledWith(1, '/jobs/7');
		expect(mockedApi.get).toHaveBeenNthCalledWith(2, '/jobs/7/steps');
	});

	it('throws when steps are not an array', async () => {
		mockedApi.get.mockResolvedValue({ data: {} });

		await expect(getJobSteps(7)).rejects.toThrow('invalid job steps response');
	});

	it('cancels a job through POST', async () => {
		mockedApi.post.mockResolvedValue({});

		await cancelJob(7);

		expect(mockedApi.post).toHaveBeenCalledWith('/jobs/7/cancel');
	});

	it('retries a job through POST and returns the new job', async () => {
		mockedApi.post.mockResolvedValue({ data: { id: 8, status: 'queued' } });

		const result = await retryJob(7);

		expect(mockedApi.post).toHaveBeenCalledWith('/jobs/7/retry');
		expect(result).toEqual({ id: 8, status: 'queued' });
	});

	it('throws when the retried job has no numeric id', async () => {
		mockedApi.post.mockResolvedValue({ data: {} });

		await expect(retryJob(7)).rejects.toThrow('invalid retried job response');
	});

	it('reads the active job count from its own endpoint', async () => {
		mockedApi.get.mockResolvedValue({ data: { queued: 2, running: 1, total: 3 } });

		await expect(getActiveJobCount()).resolves.toEqual({ queued: 2, running: 1, total: 3 });
		expect(mockedApi.get).toHaveBeenCalledWith('/jobs/active-count');
	});

	it('rejects an active job count response without a total', async () => {
		mockedApi.get.mockResolvedValue({ data: {} });

		await expect(getActiveJobCount()).rejects.toThrow('invalid active job count response');
	});
});
