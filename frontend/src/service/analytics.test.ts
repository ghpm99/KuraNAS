jest.mock('./index', () => ({
    apiBase: { get: jest.fn(), post: jest.fn() },
}));

import { apiBase } from './index';
import {
    fetchAnalyticsAIUsage,
    fetchAnalyticsProcessing,
    getAnalyticsTrash,
    getDuplicateGroupsPage,
    listProcessingFailures,
    retryFailedProcessing,
} from './analytics';
import { buildServerPage } from '@/shared/test/buildServerPage';
import type { DuplicateGroupDetail } from '@/types/analytics';

const mockedApi = apiBase as unknown as { get: jest.Mock; post: jest.Mock };

const duplicateGroup: DuplicateGroupDetail = {
    signature: 'abc',
    copies: 2,
    size_bytes: 10,
    reclaimable_size: 10,
    paths: ['/a/x.jpg', '/b/x.jpg'],
    files: [
        { id: 1, path: '/a/x.jpg', updated_at: '2026-01-01T00:00:00Z', tier: 'hot' },
        { id: 2, path: '/b/x.jpg', updated_at: '2026-01-02T00:00:00Z', tier: 'cold' },
    ],
};

describe('getDuplicateGroupsPage', () => {
    beforeEach(() => jest.clearAllMocks());

    it('sends page, page_size and the type filter and returns the envelope as received', async () => {
        const envelope = buildServerPage([duplicateGroup], {
            page: 3,
            pageSize: 50,
            hasNext: true,
        });
        mockedApi.get.mockResolvedValue({ data: envelope });

        const page = await getDuplicateGroupsPage({ page: 3, pageSize: 50, type: 'audio' });

        expect(mockedApi.get).toHaveBeenCalledWith('/analytics/duplicates/groups', {
            params: { page: 3, page_size: 50, type: 'audio' },
        });
        expect(page).toEqual(envelope);
    });

    it('omits type when no filter is chosen', async () => {
        mockedApi.get.mockResolvedValue({
            data: buildServerPage([], { page: 1, pageSize: 50, hasNext: false }),
        });

        await getDuplicateGroupsPage({ page: 1, pageSize: 50 });

        expect(mockedApi.get).toHaveBeenCalledWith('/analytics/duplicates/groups', {
            params: { page: 1, page_size: 50 },
        });
    });
});

describe('analytics processing and trash contract', () => {
    beforeEach(() => jest.clearAllMocks());

    it('lists failures sending page, page_size and stage', async () => {
        const envelope = buildServerPage([], { page: 2, pageSize: 50, hasNext: false });
        mockedApi.get.mockResolvedValue({ data: envelope });

        const page = await listProcessingFailures({ page: 2, pageSize: 50, stage: 'thumbnail' });

        expect(mockedApi.get).toHaveBeenCalledWith('/analytics/processing/failures', {
            params: { page: 2, page_size: 50, stage: 'thumbnail' },
        });
        expect(page).toEqual(envelope);
    });

    it('omits stage when not filtering failures', async () => {
        mockedApi.get.mockResolvedValue({
            data: buildServerPage([], { page: 1, pageSize: 50, hasNext: false }),
        });

        await listProcessingFailures({ page: 1, pageSize: 50 });

        expect(mockedApi.get).toHaveBeenCalledWith('/analytics/processing/failures', {
            params: { page: 1, page_size: 50 },
        });
    });

    it('throws when failures response has no items', async () => {
        mockedApi.get.mockResolvedValue({ data: {} });

        await expect(listProcessingFailures({ page: 1, pageSize: 50 })).rejects.toThrow();
    });

    it('retries failed processing with the stage and returns the job id', async () => {
        mockedApi.post.mockResolvedValue({ data: { job_id: 7 } });

        const result = await retryFailedProcessing('metadata');

        expect(mockedApi.post).toHaveBeenCalledWith('/analytics/processing/retry-failed', {
            stage: 'metadata',
        });
        expect(result).toEqual({ job_id: 7 });
    });

    it('retries without stage and accepts a null job id', async () => {
        mockedApi.post.mockResolvedValue({ data: { job_id: null } });

        const result = await retryFailedProcessing();

        expect(mockedApi.post).toHaveBeenCalledWith('/analytics/processing/retry-failed', {});
        expect(result).toEqual({ job_id: null });
    });

    it('throws when retry response job_id is not a number or null', async () => {
        mockedApi.post.mockResolvedValue({ data: {} });

        await expect(retryFailedProcessing()).rejects.toThrow();
    });

    it('reads trash totals', async () => {
        mockedApi.get.mockResolvedValue({ data: { item_count: 3, size_bytes: 900 } });

        await expect(getAnalyticsTrash()).resolves.toEqual({ item_count: 3, size_bytes: 900 });
        expect(mockedApi.get).toHaveBeenCalledWith('/analytics/trash');
    });

    it('throws on invalid trash shape', async () => {
        mockedApi.get.mockResolvedValue({ data: {} });

        await expect(getAnalyticsTrash()).rejects.toThrow();
    });

    it('sends the period to ai usage and omits it when absent', async () => {
        mockedApi.get.mockResolvedValue({ data: { total: 0, by_provider: [], by_function: [] } });

        await fetchAnalyticsAIUsage('30d');
        expect(mockedApi.get).toHaveBeenLastCalledWith('/analytics/ai-usage', {
            params: { period: '30d' },
        });

        await fetchAnalyticsAIUsage();
        expect(mockedApi.get).toHaveBeenLastCalledWith('/analytics/ai-usage', {
            params: undefined,
        });
    });
});

describe('fetchAnalyticsProcessing', () => {
    beforeEach(() => jest.clearAllMocks());

    it('returns the processing counts when every field is a number', async () => {
        const processingStats = {
            metadata_pending: 1,
            metadata_failed: 2,
            thumbnail_pending: 3,
            thumbnail_failed: 4,
            recurring_timeouts: 5,
        };
        mockedApi.get.mockResolvedValue({ data: processingStats });

        await expect(fetchAnalyticsProcessing()).resolves.toEqual(processingStats);
    });

    it('rejects a partial payload instead of rendering missing counts', async () => {
        mockedApi.get.mockResolvedValue({ data: { metadata_pending: 1 } });

        await expect(fetchAnalyticsProcessing()).rejects.toThrow(
            'invalid analytics processing response'
        );
    });
});
