import { computeBatchProgress, summarizeBatch } from './uploadBatchProgress';
import type { UploadItem } from './uploadQueueTypes';

const buildItem = (overrides: Partial<UploadItem>): UploadItem => ({
    id: 'upload-1',
    file: new File(['x'], 'a.txt'),
    displayName: 'a.txt',
    onConflict: 'rename',
    status: 'queued',
    size: 100,
    sentBytes: 0,
    progress: 0,
    ...overrides,
});

describe('computeBatchProgress', () => {
    it('returns zeros for an empty batch', () => {
        expect(computeBatchProgress([])).toEqual({ totalBytes: 0, sentBytes: 0, percent: 0 });
    });

    it('mixes completed, active and pending items and excludes canceled ones', () => {
        const progress = computeBatchProgress([
            buildItem({ status: 'done', size: 100, sentBytes: 100 }),
            buildItem({ status: 'alreadyExisted', size: 100 }),
            buildItem({ status: 'uploading', size: 200, sentBytes: 50 }),
            buildItem({ status: 'queued', size: 100 }),
            buildItem({ status: 'failed', size: 100, sentBytes: 90 }),
            buildItem({ status: 'canceled', size: 1000 }),
        ]);

        expect(progress.totalBytes).toBe(600);
        expect(progress.sentBytes).toBe(250);
        expect(progress.percent).toBe(41);
    });

    it('counts every completed status as fully sent', () => {
        const progress = computeBatchProgress(
            (['done', 'renamed', 'replaced', 'alreadyExisted', 'skipped'] as const).map((status) =>
                buildItem({ status, size: 10 })
            )
        );

        expect(progress).toEqual({ totalBytes: 50, sentBytes: 50, percent: 100 });
    });
});

describe('summarizeBatch', () => {
    it('groups items by outcome category', () => {
        const summary = summarizeBatch([
            buildItem({ status: 'done' }),
            buildItem({ status: 'renamed' }),
            buildItem({ status: 'replaced' }),
            buildItem({ status: 'alreadyExisted' }),
            buildItem({ status: 'skipped' }),
            buildItem({ status: 'failed' }),
            buildItem({ status: 'failed' }),
            buildItem({ status: 'canceled' }),
        ]);

        expect(summary).toEqual({
            sent: 3,
            alreadyExisted: 1,
            skipped: 1,
            failed: 2,
            canceled: 1,
        });
    });
});
