import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import HomeScreen from './HomeScreen';

jest.mock('@/components/hooks/useMediaOpener/useMediaOpener', () => ({
    __esModule: true,
    default: () => ({ openMediaItem: jest.fn() }),
}));
jest.mock('@/features/music/providers/GlobalMusicProvider', () => ({
    useOptionalGlobalMusic: () => undefined,
}));
jest.mock('@/service/index', () => ({ apiBase: { get: jest.fn() } }));

type Handler = () => unknown;

const renderHome = () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={queryClient}>
            <MemoryRouter>
                <HomeScreen />
            </MemoryRouter>
        </QueryClientProvider>
    );
};

const quietRoutes = (): Record<string, Handler> => ({
    '/analytics/recent-files': () => [],
    '/analytics/storage': () => ({ storage: { used_bytes: 1, total_bytes: 2, free_bytes: 1 } }),
    '/analytics/health': () => ({
        status: 'ok',
        indexed_files: 1,
        errors_last_24h: 0,
        last_scan_at: '',
    }),
    '/backup/status': () => ({ enabled: false }),
    '/jobs/active-count': () => ({ queued: 0, running: 0, total: 0 }),
    '/image/library': () => ({ items: [] }),
    '/files/starred': () => ({ items: [] }),
    '/video/continue': () => [],
    '/music/player-state/': () => ({}),
    '/music/player-state/queue': () => ({ items: [], current_index: 0 }),
    '/music/library/recent-plays': () => ({ items: [] }),
});

describe('components/home/HomeScreen with partial payloads', () => {
    let apiBaseGet: jest.Mock;

    const installServer = (overrides: Record<string, Handler>) => {
        const routes = { ...quietRoutes(), ...overrides };
        apiBaseGet.mockImplementation(async (url: string) => {
            const handler = routes[url];
            if (!handler) {
                throw new Error(`unexpected ${url}`);
            }
            return { data: handler() };
        });
    };

    beforeEach(() => {
        jest.clearAllMocks();
        apiBaseGet = jest.requireMock('@/service/index').apiBase.get;
    });

    it('renders a recent file that only has id and name', async () => {
        installServer({ '/analytics/recent-files': () => [{ id: 1, name: 'bare.txt' }] });
        renderHome();

        expect(await screen.findByText('bare.txt')).toBeInTheDocument();
    });

    it('renders a favorite that only has id and name', async () => {
        installServer({
            '/files/starred': () => ({ items: [{ id: 2, name: 'bare-favorite.pdf' }] }),
        });
        renderHome();

        expect(await screen.findByText('bare-favorite.pdf')).toBeInTheDocument();
    });

    it('renders the empty state when the favorites answer has no items list', async () => {
        installServer({ '/files/starred': () => ({}) });
        renderHome();

        expect(await screen.findByText('HOME_FAVORITES_EMPTY')).toBeInTheDocument();
    });

    it('renders a recent photo that only has file id and name', async () => {
        installServer({ '/image/library': () => ({ items: [{ file_id: 3, name: 'bare.jpg' }] }) });
        renderHome();

        expect(await screen.findByText('bare.jpg')).toBeInTheDocument();
    });

    it('skips a continue watching entry without video and keeps the valid one', async () => {
        installServer({
            '/video/continue': () => [
                { position_seconds: 5, duration_seconds: 10 },
                { video: { id: 9, name: 'Valid.mkv' } },
            ],
        });
        renderHome();

        expect(await screen.findByText('Valid.mkv')).toBeInTheDocument();
        expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    });

    it('resumes a saved queue track that has no metadata fields', async () => {
        installServer({
            '/music/player-state/queue': () => ({
                items: [{ file_id: 4, name: 'bare.mp3' }],
                current_index: 0,
            }),
        });
        renderHome();

        expect(await screen.findByText('bare.mp3')).toBeInTheDocument();
        expect(screen.getByText('HOME_UNKNOWN_ARTIST')).toBeInTheDocument();
    });

    it('lists a recently played track that has no metadata and ignores one without track', async () => {
        installServer({
            '/music/library/recent-plays': () => ({
                items: [{ play_count: 1 }, { track: { id: 5, name: 'plain.mp3' } }],
            }),
        });
        renderHome();

        expect(await screen.findByText('plain.mp3')).toBeInTheDocument();
        expect(screen.getAllByText('HOME_UNKNOWN_ARTIST')).toHaveLength(1);
    });

    it('renders the health card when the answer only has the status', async () => {
        installServer({ '/analytics/health': () => ({ status: 'ok' }) });
        renderHome();

        expect(await screen.findByText('HOME_INDEX_LABEL')).toBeInTheDocument();
        expect(screen.getByText('HOME_LAST_SCAN_EMPTY')).toBeInTheDocument();
    });

    it('renders the storage card when the storage answer has no byte counters', async () => {
        installServer({ '/analytics/storage': () => ({ storage: {} }) });
        renderHome();

        expect(await screen.findByText('HOME_STORAGE_LABEL')).toBeInTheDocument();
    });

    it('renders the backup card as disabled when its answer is empty', async () => {
        installServer({ '/backup/status': () => ({}) });
        renderHome();

        expect(await screen.findByText('HOME_BACKUP_DISABLED')).toBeInTheDocument();
        expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    });

    it('shows an error only for the jobs part when its answer has no total', async () => {
        installServer({ '/jobs/active-count': () => ({}) });
        renderHome();

        expect(await screen.findByRole('alert')).toBeInTheDocument();
        expect(screen.getAllByRole('alert')).toHaveLength(1);
        expect(screen.getByText('HOME_STORAGE_LABEL')).toBeInTheDocument();
    });
});
