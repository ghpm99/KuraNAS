import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import { useLocation } from 'react-router-dom';
import { apiBase } from '@/service';
import { buildServerPage } from '@/shared/test/buildServerPage';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import type { ProcessingFailure } from '@/types/analytics';
import AnalyticsProcessingFailures from './AnalyticsProcessingFailures';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));
jest.mock('@/components/loadMoreSentinel/loadMoreSentinel', () => ({
    __esModule: true,
    default: ({
        hasNextPage,
        fetchNextPage,
    }: {
        hasNextPage: boolean;
        fetchNextPage: () => void;
    }) => (hasNextPage ? <button onClick={fetchNextPage}>load-more</button> : null),
}));

const mockedGet = apiBase.get as jest.Mock;

const buildFailure = (
    fileId: number,
    overrides: Partial<ProcessingFailure> = {}
): ProcessingFailure => ({
    file_id: fileId,
    path: `/Pasta/arquivo-${fileId}.bin`,
    name: `arquivo-${fileId}.bin`,
    stage: 'metadata',
    error: `erro do servidor ${fileId}`,
    failed_at: '2026-01-01T10:00:00Z',
    ...overrides,
});

const SearchProbe = () => <span data-testid="search">{useLocation().search}</span>;

const renderBlock = (entry = '/analytics/library') =>
    renderWithoutBackend(
        <>
            <AnalyticsProcessingFailures />
            <SearchProbe />
        </>,
        [entry]
    );

const failuresUrl = '/analytics/processing/failures';

const queuedFailureResponses: Array<() => Promise<unknown>> = [];

const respondWith = (...pages: unknown[]) => {
    pages.forEach((page) => queuedFailureResponses.push(() => Promise.resolve({ data: page })));
};

const failNextRequest = () => {
    queuedFailureResponses.push(() => Promise.reject(new Error('boom')));
};

describe('AnalyticsProcessingFailures', () => {
    beforeEach(() => {
        queuedFailureResponses.length = 0;
        mockedGet.mockReset();
        mockedGet.mockImplementation((url: string) => {
            const nextResponse = url === failuresUrl ? queuedFailureResponses.shift() : undefined;
            return nextResponse ? nextResponse() : Promise.reject(new Error('not mocked'));
        });
    });

    it('links the file name to the file in Files with the path encoded', async () => {
        respondWith(
            buildServerPage(
                [buildFailure(1, { path: '/Fotos/Minhas Fotos/a.jpg', name: 'a.jpg' })],
                {
                    page: 1,
                    pageSize: 50,
                    hasNext: false,
                }
            )
        );
        renderBlock();

        expect(await screen.findByRole('link', { name: 'a.jpg' })).toHaveAttribute(
            'href',
            '/files/Fotos/Minhas%20Fotos/a.jpg'
        );
    });

    it('renders the name as plain text when the failure has no path', async () => {
        respondWith(
            buildServerPage([buildFailure(1, { path: '' })], {
                page: 1,
                pageSize: 50,
                hasNext: false,
            })
        );
        renderBlock();

        expect(await screen.findByText('arquivo-1.bin')).toBeInTheDocument();
        expect(screen.queryByRole('link', { name: 'arquivo-1.bin' })).not.toBeInTheDocument();
    });

    it('shows name, stage label and the server error verbatim', async () => {
        respondWith(
            buildServerPage([buildFailure(1, { stage: 'thumbnail' })], {
                page: 1,
                pageSize: 50,
                hasNext: false,
            })
        );
        renderBlock();

        expect(await screen.findByText('arquivo-1.bin')).toBeInTheDocument();
        expect(screen.getByText('erro do servidor 1')).toBeInTheDocument();
        expect(screen.getByRole('cell', { name: 'ANALYTICS_STAGE_THUMBNAIL' })).toBeInTheDocument();
        expect(mockedGet).toHaveBeenCalledWith('/analytics/processing/failures', {
            params: { page: 1, page_size: 50 },
        });
        expect(document.getElementById('processing-failures')).not.toBeNull();
    });

    it('appends page 2 without duplicates', async () => {
        respondWith(
            buildServerPage([buildFailure(1), buildFailure(2)], {
                page: 1,
                pageSize: 50,
                hasNext: true,
            }),
            buildServerPage([buildFailure(2), buildFailure(3)], {
                page: 2,
                pageSize: 50,
                hasNext: false,
            })
        );
        renderBlock();

        fireEvent.click(await screen.findByText('load-more'));

        expect(await screen.findByText('arquivo-3.bin')).toBeInTheDocument();
        expect(screen.getAllByText('arquivo-2.bin')).toHaveLength(1);
        expect(mockedGet).toHaveBeenLastCalledWith('/analytics/processing/failures', {
            params: { page: 2, page_size: 50 },
        });
        expect(screen.getByText(/ANALYTICS_FAILURES_TOTAL/)).toBeInTheDocument();
    });

    it('sends the stage filter, resets to page 1 and updates the URL', async () => {
        respondWith(
            buildServerPage([buildFailure(1)], { page: 1, pageSize: 50, hasNext: true }),
            buildServerPage([buildFailure(9, { stage: 'ai' })], {
                page: 1,
                pageSize: 50,
                hasNext: false,
            })
        );
        renderBlock();
        await screen.findByText('arquivo-1.bin');

        fireEvent.mouseDown(screen.getByRole('combobox'));
        fireEvent.click(within(screen.getByRole('listbox')).getByText('ANALYTICS_STAGE_AI'));

        expect(await screen.findByText('arquivo-9.bin')).toBeInTheDocument();
        expect(screen.queryByText('arquivo-1.bin')).not.toBeInTheDocument();
        expect(mockedGet).toHaveBeenLastCalledWith('/analytics/processing/failures', {
            params: { page: 1, page_size: 50, stage: 'ai' },
        });
        expect(screen.getByTestId('search')).toHaveTextContent('?stage=ai');
    });

    it('reads the stage from the URL', async () => {
        respondWith(buildServerPage([buildFailure(5)], { page: 1, pageSize: 50, hasNext: false }));
        renderBlock('/analytics/library?stage=checksum');

        await screen.findByText('arquivo-5.bin');
        expect(mockedGet).toHaveBeenCalledWith('/analytics/processing/failures', {
            params: { page: 1, page_size: 50, stage: 'checksum' },
        });
    });

    it('shows an error with retry, not the empty state, when the first page fails', async () => {
        failNextRequest();
        respondWith(buildServerPage([buildFailure(1)], { page: 1, pageSize: 50, hasNext: false }));
        renderBlock();

        expect(await screen.findByText('ANALYTICS_FAILURES_ERROR_TITLE')).toBeInTheDocument();
        expect(screen.queryByText('ANALYTICS_FAILURES_EMPTY')).not.toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: /TRY_AGAIN|Tentar novamente/ }));
        expect(await screen.findByText('arquivo-1.bin')).toBeInTheDocument();
    });

    it('keeps the loaded items when the next page fails', async () => {
        respondWith(buildServerPage([buildFailure(1)], { page: 1, pageSize: 50, hasNext: true }));
        failNextRequest();
        renderBlock();

        fireEvent.click(await screen.findByText('load-more'));

        expect(await screen.findByText('ANALYTICS_FAILURES_ERROR_TITLE')).toBeInTheDocument();
        expect(screen.getByText('arquivo-1.bin')).toBeInTheDocument();
    });

    it('shows the empty state without a filter', async () => {
        respondWith(buildServerPage([], { page: 1, pageSize: 50, hasNext: false }));
        renderBlock();

        expect(await screen.findByText('ANALYTICS_FAILURES_EMPTY')).toBeInTheDocument();
    });

    it('shows the filtered empty state with a clear filter action', async () => {
        respondWith(
            buildServerPage([], { page: 1, pageSize: 50, hasNext: false }),
            buildServerPage([buildFailure(1)], { page: 1, pageSize: 50, hasNext: false })
        );
        renderBlock('/analytics/library?stage=ai');

        expect(await screen.findByText('ANALYTICS_FAILURES_EMPTY_FILTERED')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'ANALYTICS_FAILURES_CLEAR_FILTER' }));

        expect(await screen.findByText('arquivo-1.bin')).toBeInTheDocument();
        await waitFor(() => expect(screen.getByTestId('search')).toHaveTextContent(/^$/));
    });

    it('scrolls the block into view when the URL hash targets it', async () => {
        const scrollIntoView = jest.fn();
        const originalScrollIntoView = Element.prototype.scrollIntoView;
        Element.prototype.scrollIntoView = scrollIntoView;
        respondWith(buildServerPage([], { page: 1, pageSize: 50, hasNext: false }));

        renderBlock('/analytics/library#processing-failures');

        await waitFor(() => expect(scrollIntoView).toHaveBeenCalledTimes(1));
        expect(scrollIntoView.mock.instances[0]).toBe(
            document.getElementById('processing-failures')
        );
        Element.prototype.scrollIntoView = originalScrollIntoView;
    });

    it('does not scroll when the URL has no hash', async () => {
        const scrollIntoView = jest.fn();
        const originalScrollIntoView = Element.prototype.scrollIntoView;
        Element.prototype.scrollIntoView = scrollIntoView;
        respondWith(buildServerPage([], { page: 1, pageSize: 50, hasNext: false }));

        renderBlock('/analytics/library');

        await waitFor(() => expect(mockedGet).toHaveBeenCalled());
        expect(scrollIntoView).not.toHaveBeenCalled();
        Element.prototype.scrollIntoView = originalScrollIntoView;
    });
});
