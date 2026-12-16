import { AxiosError, AxiosHeaders } from 'axios';
import { getJob } from '@/service/jobs';
import type { Job, JobStatus } from '@/types/jobs';
import { createUploadProcessingJobsWatcher } from './uploadProcessingJobsWatcher';

jest.mock('@/service/jobs', () => ({ getJob: jest.fn() }));

const jobWithStatus = (status: JobStatus) => ({ status }) as Job;

const httpError = (status: number) =>
    new AxiosError('failed', 'ERR_BAD_REQUEST', undefined, undefined, {
        status,
        statusText: '',
        data: {},
        headers: {},
        config: { headers: new AxiosHeaders() },
    });

const tickOnce = () => jest.advanceTimersByTimeAsync(2000);

describe('createUploadProcessingJobsWatcher', () => {
    beforeEach(() => {
        jest.useFakeTimers();
        jest.resetAllMocks();
    });
    afterEach(() => jest.useRealTimers());

    it('requests one invalidation after the job completes and stops polling', async () => {
        const onJobsFinished = jest.fn();
        jest.mocked(getJob)
            .mockResolvedValueOnce(jobWithStatus('queued'))
            .mockResolvedValueOnce(jobWithStatus('running'))
            .mockResolvedValueOnce(jobWithStatus('completed'));
        const watcher = createUploadProcessingJobsWatcher(onJobsFinished);

        watcher.watch(7);
        await tickOnce();
        await tickOnce();
        expect(onJobsFinished).not.toHaveBeenCalled();
        await tickOnce();
        expect(onJobsFinished).toHaveBeenCalledTimes(1);

        await jest.advanceTimersByTimeAsync(10000);
        expect(getJob).toHaveBeenCalledTimes(3);
        expect(getJob).toHaveBeenCalledWith(7);
        expect(onJobsFinished).toHaveBeenCalledTimes(1);
    });

    it('drops a job that answers 404 without invalidating', async () => {
        const onJobsFinished = jest.fn();
        jest.mocked(getJob).mockRejectedValue(httpError(404));
        const watcher = createUploadProcessingJobsWatcher(onJobsFinished);

        watcher.watch(7);
        await tickOnce();
        await jest.advanceTimersByTimeAsync(10000);

        expect(getJob).toHaveBeenCalledTimes(1);
        expect(onJobsFinished).not.toHaveBeenCalled();
    });

    it('keeps polling after a transient error', async () => {
        const onJobsFinished = jest.fn();
        jest.mocked(getJob)
            .mockRejectedValueOnce(new AxiosError('Network Error', 'ERR_NETWORK'))
            .mockRejectedValueOnce(httpError(500))
            .mockResolvedValueOnce(jobWithStatus('completed'));
        const watcher = createUploadProcessingJobsWatcher(onJobsFinished);

        watcher.watch(7);
        await tickOnce();
        await tickOnce();
        await tickOnce();

        expect(getJob).toHaveBeenCalledTimes(3);
        expect(onJobsFinished).toHaveBeenCalledTimes(1);
    });

    it('keeps polling the pending job after another one finishes', async () => {
        const onJobsFinished = jest.fn();
        jest.mocked(getJob).mockImplementation(async (jobId) =>
            jobWithStatus(jobId === 1 ? 'completed' : 'running')
        );
        const watcher = createUploadProcessingJobsWatcher(onJobsFinished);

        watcher.watch(1);
        watcher.watch(2);
        await tickOnce();
        expect(onJobsFinished).toHaveBeenCalledTimes(1);

        jest.mocked(getJob).mockClear();
        await tickOnce();
        expect(getJob).toHaveBeenCalledTimes(1);
        expect(getJob).toHaveBeenCalledWith(2);
        expect(onJobsFinished).toHaveBeenCalledTimes(1);
        watcher.cancel();
    });

    it('does not start a new tick while the previous one is still waiting', async () => {
        let resolveJob: (job: Job) => void = () => undefined;
        jest.mocked(getJob).mockImplementation(
            () => new Promise<Job>((resolve) => (resolveJob = resolve))
        );
        const watcher = createUploadProcessingJobsWatcher(jest.fn());

        watcher.watch(7);
        watcher.watch(7);
        await jest.advanceTimersByTimeAsync(10000);

        expect(getJob).toHaveBeenCalledTimes(1);
        resolveJob(jobWithStatus('completed'));
        await jest.advanceTimersByTimeAsync(0);
        watcher.cancel();
    });

    it.each([0, undefined, -1])('ignores job id %s', async (jobId) => {
        const watcher = createUploadProcessingJobsWatcher(jest.fn());

        watcher.watch(jobId);
        await jest.advanceTimersByTimeAsync(10000);

        expect(getJob).not.toHaveBeenCalled();
    });

    it('cancel stops polling and drops an in-flight answer', async () => {
        const onJobsFinished = jest.fn();
        let resolveJob: (job: Job) => void = () => undefined;
        jest.mocked(getJob).mockImplementation(
            () => new Promise<Job>((resolve) => (resolveJob = resolve))
        );
        const watcher = createUploadProcessingJobsWatcher(onJobsFinished);

        watcher.watch(7);
        await tickOnce();
        watcher.cancel();
        resolveJob(jobWithStatus('completed'));
        await jest.advanceTimersByTimeAsync(10000);

        expect(getJob).toHaveBeenCalledTimes(1);
        expect(onJobsFinished).not.toHaveBeenCalled();
    });

    it('cancel before the first tick prevents any request', async () => {
        const watcher = createUploadProcessingJobsWatcher(jest.fn());

        watcher.watch(7);
        watcher.cancel();
        await jest.advanceTimersByTimeAsync(10000);

        expect(getJob).not.toHaveBeenCalled();
    });
});
