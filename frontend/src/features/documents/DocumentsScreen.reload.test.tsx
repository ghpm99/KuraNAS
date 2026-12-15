import { fireEvent, screen, waitFor } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import DocumentsScreen from './documentsScreenInFileProvider';

const mockGet = jest.fn();

jest.mock('@/service', () => ({
    apiBase: { get: (...args: unknown[]) => mockGet(...args) },
}));

type RequestConfig = { params?: { page?: number } };

const documentNamed = (id: number, name: string) => ({
    id,
    name,
    format: 'pdf',
    parent_path: '/docs',
    size: 10,
    modified_at: '2026-01-01T00:00:00Z',
    created_at: '2026-01-01T00:00:00Z',
    starred: false,
    index_state: 'indexed',
});

const pageOf = (items: unknown[], page: number, hasNext: boolean) =>
    Promise.resolve({
        data: { items, pagination: { page, page_size: 60, has_next: hasNext, has_prev: page > 1 } },
    });

const searchResultNamed = (fileId: number, name: string) => ({
    file_id: fileId,
    name,
    path: `/docs/${name}`,
    parent_path: '/docs',
    format: 'pdf',
    size: 10,
    updated_at: '2026-01-01T00:00:00Z',
    snippet: '',
    page: null,
});

const requestedPagesOf = (url: string) =>
    mockGet.mock.calls
        .filter(([requestedUrl]) => requestedUrl === url)
        .map(([, config]: [string, RequestConfig]) => config?.params?.page);

const reloadButton = () => screen.getByRole('button', { name: 'DOCUMENTS_RELOAD' });

describe('DocumentsScreen reload', () => {
    const scrollIntoView = jest.fn();
    let isFirstPageReloaded = false;
    let isReloadFailing = false;

    beforeEach(() => {
        jest.clearAllMocks();
        window.localStorage.clear();
        window.HTMLElement.prototype.scrollIntoView = scrollIntoView;
        isFirstPageReloaded = false;
        isReloadFailing = false;
    });

    const routeLibrary = () => {
        mockGet.mockImplementation((url: string, config?: RequestConfig) => {
            if (url === '/documents/count') return Promise.resolve({ data: { total: 2 } });
            if (url !== '/documents') return Promise.reject(new Error('no backend'));
            const page = config?.params?.page ?? 1;
            if (page === 2) return pageOf([documentNamed(2, 'segunda.pdf')], 2, false);
            if (!isFirstPageReloaded) {
                isFirstPageReloaded = true;
                return pageOf([documentNamed(1, 'primeira.pdf')], 1, true);
            }
            if (isReloadFailing) {
                return Promise.reject({ response: { data: { error: 'banco indisponível' } } });
            }
            return pageOf(
                [documentNamed(3, 'nova.pdf'), documentNamed(1, 'primeira.pdf')],
                1,
                true
            );
        });
    };

    it('renders the reload action without any backend', async () => {
        mockGet.mockRejectedValue(new Error('no backend'));

        renderWithoutBackend(<DocumentsScreen />);
        expect(await screen.findByRole('alert')).toBeInTheDocument();

        expect(() => fireEvent.click(reloadButton())).not.toThrow();
        expect(scrollIntoView).toHaveBeenCalledWith({ block: 'start' });
    });

    it('scrolls to the top and starts again from page 1, dropping the loaded next pages', async () => {
        routeLibrary();
        renderWithoutBackend(<DocumentsScreen />);
        fireEvent.click(await screen.findByRole('button', { name: 'LOAD_MORE' }));
        expect(await screen.findByText('segunda.pdf')).toBeInTheDocument();

        fireEvent.click(reloadButton());

        expect(scrollIntoView).toHaveBeenCalledWith({ block: 'start' });
        expect(await screen.findByText('nova.pdf')).toBeInTheDocument();
        expect(screen.queryByText('segunda.pdf')).not.toBeInTheDocument();
        expect(requestedPagesOf('/documents')).toEqual([1, 2, 1]);
        expect(requestedPagesOf('/documents/count')).toHaveLength(2);
    });

    it('keeps the items and shows the server message when the reload fails', async () => {
        isReloadFailing = true;
        routeLibrary();
        renderWithoutBackend(<DocumentsScreen />);
        expect(await screen.findByText('primeira.pdf')).toBeInTheDocument();

        fireEvent.click(reloadButton());

        expect(await screen.findByText('banco indisponível')).toBeInTheDocument();
        expect(screen.getByText('primeira.pdf')).toBeInTheDocument();
    });

    it('during a search, scrolls to the top and starts the results again from page 1', async () => {
        mockGet.mockImplementation((url: string, config?: RequestConfig) => {
            if (url === '/documents/search/count') return Promise.resolve({ data: { total: 2 } });
            if (url !== '/documents/search') return Promise.reject(new Error('no backend'));
            const page = config?.params?.page ?? 1;
            return page === 1
                ? pageOf([searchResultNamed(1, 'alfa.pdf')], 1, true)
                : pageOf([searchResultNamed(2, 'beta.pdf')], 2, false);
        });
        renderWithoutBackend(<DocumentsScreen />, ['/documents?q=contrato']);
        fireEvent.click(await screen.findByRole('button', { name: 'LOAD_MORE' }));
        expect(await screen.findByText('beta.pdf')).toBeInTheDocument();

        fireEvent.click(reloadButton());

        expect(scrollIntoView).toHaveBeenCalledWith({ block: 'start' });
        await waitFor(() => expect(requestedPagesOf('/documents/search')).toEqual([1, 2, 1]));
        expect(await screen.findByText('alfa.pdf')).toBeInTheDocument();
        expect(screen.queryByText('beta.pdf')).not.toBeInTheDocument();
    });

    it('shows the generic reload error when the server sends no message', async () => {
        mockGet.mockImplementation((url: string) => {
            if (url === '/documents/count') return Promise.resolve({ data: { total: 1 } });
            if (url === '/documents') return pageOf([documentNamed(1, 'primeira.pdf')], 1, false);
            return Promise.reject(new Error('no backend'));
        });
        renderWithoutBackend(<DocumentsScreen />);
        expect(await screen.findByText('primeira.pdf')).toBeInTheDocument();
        mockGet.mockImplementation((url: string) =>
            url === '/documents/count'
                ? Promise.resolve({ data: { total: 1 } })
                : Promise.reject(new Error('offline'))
        );

        fireEvent.click(reloadButton());

        expect(await screen.findByText('DOCUMENTS_RELOAD_ERROR')).toBeInTheDocument();
    });
});
