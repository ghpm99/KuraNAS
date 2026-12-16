import { isActiveItem, type UploadItem, type UploadItemStatus } from './uploadQueueTypes';

const fullySentStatuses: UploadItemStatus[] = [
    'done',
    'renamed',
    'replaced',
    'alreadyExisted',
    'skipped',
];

export const savedStatuses: UploadItemStatus[] = ['done', 'renamed', 'replaced'];

export type UploadBatchProgress = {
    totalBytes: number;
    sentBytes: number;
    percent: number;
};

export type UploadBatchSummary = {
    sent: number;
    alreadyExisted: number;
    skipped: number;
    failed: number;
    canceled: number;
};

const sentBytesOf = (item: UploadItem): number => {
    if (fullySentStatuses.includes(item.status)) return item.size;
    if (isActiveItem(item)) return Math.min(item.sentBytes, item.size);
    return 0;
};

/**
 * Sums the bytes of the whole batch (canceled items excluded) and how many of them were already
 * sent, with the resulting percentage clamped to 0-100.
 */
export const computeBatchProgress = (items: UploadItem[]): UploadBatchProgress => {
    const countedItems = items.filter((item) => item.status !== 'canceled');
    const totalBytes = countedItems.reduce((total, item) => total + item.size, 0);
    const sentBytes = countedItems.reduce((total, item) => total + sentBytesOf(item), 0);
    const percent = totalBytes > 0 ? Math.min(100, Math.floor((sentBytes / totalBytes) * 100)) : 0;
    return { totalBytes, sentBytes, percent };
};

const countWithStatus = (items: UploadItem[], statuses: UploadItemStatus[]): number =>
    items.filter((item) => statuses.includes(item.status)).length;

/** Counts the finished items by outcome category for the end-of-batch summary. */
export const summarizeBatch = (items: UploadItem[]): UploadBatchSummary => ({
    sent: countWithStatus(items, savedStatuses),
    alreadyExisted: countWithStatus(items, ['alreadyExisted']),
    skipped: countWithStatus(items, ['skipped']),
    failed: countWithStatus(items, ['failed']),
    canceled: countWithStatus(items, ['canceled']),
});
