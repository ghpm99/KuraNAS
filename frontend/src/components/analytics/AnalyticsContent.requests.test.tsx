import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsContent from './AnalyticsContent';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;

const responsesByUrl: Record<string, unknown> = {
    '/analytics/processing': {
        metadata_pending: 0,
        metadata_failed: 0,
        thumbnail_pending: 0,
        thumbnail_failed: 0,
        recurring_timeouts: 0,
    },
    '/analytics/library': { by_media_type: [] },
    '/analytics/health': {
        status: 'ok',
        last_scan_at: '2026-03-16T10:00:00Z',
        last_scan_seconds: 1,
        indexed_files: 0,
        errors_last_24h: 0,
        recent_errors: [],
    },
};

const requestedUrls = () => mockedGet.mock.calls.map(([url]) => url as string);

const countRequestsTo = (url: string) =>
    requestedUrls().filter((requestedUrl) => requestedUrl === url).length;

describe('AnalyticsContent requests', () => {
    beforeEach(() => {
        mockedGet.mockReset();
        mockedGet.mockImplementation((url: string) =>
            Promise.resolve({ data: responsesByUrl[url] ?? [] })
        );
    });

    it.each([
        ['/analytics/largest', '/files/top-files-by-size'],
        ['/analytics/duplicates', '/analytics/duplicates/groups'],
    ])('on %s requests only its own list', async (route, ownUrl) => {
        renderWithoutBackend(<AnalyticsContent />, [route]);

        await waitFor(() => expect(requestedUrls()).toContain(ownUrl));

        const blockUrls = requestedUrls().filter((url) =>
            [
                '/analytics/storage',
                '/analytics/timeseries',
                '/analytics/types',
                '/analytics/extensions',
                '/analytics/recent-files',
                '/analytics/top-folders',
                '/analytics/hot-folders',
                '/analytics/duplicates',
                '/analytics/library',
                '/analytics/processing',
                '/analytics/health',
                '/analytics/ai-usage',
            ].includes(url)
        );
        expect(blockUrls).toEqual([]);
    });

    it('refetches the mounted blocks when Atualizar is clicked', async () => {
        renderWithoutBackend(<AnalyticsContent />, ['/analytics/library']);
        await waitFor(() => expect(countRequestsTo('/analytics/processing')).toBe(1));
        await waitFor(() => expect(countRequestsTo('/analytics/library')).toBe(1));
        await waitFor(() => expect(countRequestsTo('/analytics/health')).toBe(1));

        fireEvent.click(screen.getByRole('button', { name: 'ANALYTICS_REFRESH' }));

        await waitFor(() => expect(countRequestsTo('/analytics/processing')).toBe(2));
        expect(countRequestsTo('/analytics/library')).toBe(2);
        expect(countRequestsTo('/analytics/health')).toBe(2);
        expect(countRequestsTo('/analytics/recent-files')).toBe(2);
    });
});
