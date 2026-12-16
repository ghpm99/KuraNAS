import { isAxiosError } from 'axios';
import { getJob } from '@/service/jobs';
import { isJobFinished } from '@/types/jobs';

const jobPollIntervalMs = 2000;

export type UploadProcessingJobsWatcher = {
    watch: (jobId: number | undefined) => void;
    cancel: () => void;
};

const isJobGone = (error: unknown): boolean =>
    isAxiosError(error) && error.response?.status === 404;

type JobPollOutcome = 'pending' | 'finished' | 'gone';

const pollJob = async (jobId: number): Promise<JobPollOutcome> => {
    try {
        const job = await getJob(jobId);
        return isJobFinished(job.status) ? 'finished' : 'pending';
    } catch (error) {
        return isJobGone(error) ? 'gone' : 'pending';
    }
};

/**
 * Polls the processing jobs created by uploads every 2 seconds until they finish or disappear
 * (404), calling `onJobsFinished` once per tick in which at least one job finished. Jobs with an
 * id that is not positive are ignored. Polling stops while no job is pending.
 */
export const createUploadProcessingJobsWatcher = (
    onJobsFinished: () => void,
    intervalMs: number = jobPollIntervalMs
): UploadProcessingJobsWatcher => {
    const pendingJobIds = new Set<number>();
    let pollTimer: ReturnType<typeof setTimeout> | null = null;
    let isPolling = false;
    let cancelCount = 0;

    const scheduleNextTick = () => {
        if (pollTimer !== null || isPolling || pendingJobIds.size === 0) return;
        pollTimer = setTimeout(tick, intervalMs);
    };

    const tick = async () => {
        pollTimer = null;
        isPolling = true;
        const cancelCountAtStart = cancelCount;
        const polledJobIds = [...pendingJobIds];
        const outcomes = await Promise.all(polledJobIds.map(pollJob));
        if (cancelCount !== cancelCountAtStart) return;
        isPolling = false;
        let hasFinishedJob = false;
        outcomes.forEach((outcome, position) => {
            if (outcome === 'pending') return;
            pendingJobIds.delete(polledJobIds[position]!);
            if (outcome === 'finished') hasFinishedJob = true;
        });
        if (hasFinishedJob) onJobsFinished();
        scheduleNextTick();
    };

    return {
        watch: (jobId) => {
            if (jobId === undefined || jobId <= 0) return;
            pendingJobIds.add(jobId);
            scheduleNextTick();
        },
        cancel: () => {
            cancelCount += 1;
            isPolling = false;
            pendingJobIds.clear();
            if (pollTimer === null) return;
            clearTimeout(pollTimer);
            pollTimer = null;
        },
    };
};
