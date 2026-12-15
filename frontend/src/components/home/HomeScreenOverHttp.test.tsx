import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import HomeScreen from './HomeScreen';

const mockOpenMediaItem = jest.fn();
const mockNavigate = jest.fn();

jest.mock('@/components/hooks/useMediaOpener/useMediaOpener', () => ({
    __esModule: true,
    default: () => ({ openMediaItem: (...args: unknown[]) => mockOpenMediaItem(...args) }),
}));
jest.mock('react-router-dom', () => ({
    ...jest.requireActual('react-router-dom'),
    useNavigate: () => mockNavigate,
}));

const mockReplaceQueue = jest.fn();
jest.mock('@/features/music/providers/GlobalMusicProvider', () => ({
    useOptionalGlobalMusic: () => ({
        replaceQueue: (...args: unknown[]) => mockReplaceQueue(...args),
        queue: [],
        currentTrack: undefined,
        isPlaying: false,
        currentTime: 0,
        duration: 0,
        togglePlayPause: jest.fn(),
    }),
}));

jest.mock('@/service/index', () => ({ apiBase: { get: jest.fn() } }));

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

describe('components/home/HomeScreen over the HTTP layer', () => {
    type Handler = () => unknown;

    const serverFailure = (status: number, message: string) => () => {
        throw { response: { status, data: { error: message } } };
    };

    const recentFile = {
        id: 21,
        name: 'photo.jpg',
        path: '/photos/photo.jpg',
        parent_path: '/photos',
        format: '.jpg',
        size_bytes: 1024,
        created_at: '2026-03-14T12:00:00Z',
    };

    const healthyHealth = {
        status: 'ok',
        indexed_files: 10,
        errors_last_24h: 0,
        last_scan_at: '2026-03-14T12:00:00Z',
    };
    const healthyHealthRoute: Handler = () => healthyHealth;

    const healthyBackupStatus = {
        enabled: true,
        has_run: true,
        status: 'completed',
        job_id: 3,
        started_at: '2026-03-14T11:00:00Z',
        ended_at: '2026-03-14T12:00:00Z',
        last_error: '',
        next_run_at: null,
    };

    const populatedRoutes = (): Record<string, Handler> => ({
        '/analytics/recent-files': () => [recentFile],
        '/analytics/storage': () => ({
            storage: { used_bytes: 1024, total_bytes: 2048, free_bytes: 1024 },
            counts: {},
        }),
        '/analytics/health': healthyHealthRoute,
        '/backup/status': () => healthyBackupStatus,
        '/jobs/active-count': () => ({ queued: 2, running: 1, total: 3 }),
        '/image/library': () => ({
            items: [
                {
                    file_id: 41,
                    name: 'cover.jpg',
                    path: '/photos/cover.jpg',
                    format: '.jpg',
                    created_at: '2026-03-14T12:00:00Z',
                },
            ],
            has_next: false,
            next_cursor: '',
            page_size: 6,
        }),
        '/files/starred': () => ({
            items: [{ ...recentFile, id: 31, name: 'favorite.mp4', format: '.mp4' }],
        }),
        '/video/continue': () => [
            {
                video: { id: 5, name: 'Episode 5.mkv', parent_path: '/shows' },
                position_seconds: 50,
                duration_seconds: 100,
                playlist_id: 14,
                series_name: 'Great Show',
                season: 2,
                episode: 5,
            },
            {
                video: { id: 7, name: 'Standalone Movie.mp4', parent_path: '/movies' },
                position_seconds: 10,
                duration_seconds: 100,
                playlist_id: null,
                series_name: null,
                season: null,
                episode: null,
            },
        ],
        '/music/player-state/': () => ({ current_position: 40 }),
        '/music/player-state/queue': () => ({
            items: [
                {
                    file_id: 11,
                    name: 'track.mp3',
                    path: '/music/track.mp3',
                    format: '.mp3',
                    title: 'Track Title',
                    artist: 'Artist Name',
                    album: 'Album',
                    length: 200,
                },
            ],
            current_index: 0,
        }),
    });

    const emptyRoutes = (): Record<string, Handler> => ({
        ...populatedRoutes(),
        '/analytics/recent-files': () => [],
        '/image/library': () => ({ items: [], has_next: false, next_cursor: '', page_size: 6 }),
        '/files/starred': () => ({ items: [] }),
        '/video/continue': () => [],
        '/music/player-state/queue': () => ({ items: [], current_index: 0 }),
        '/music/library/recent-plays': () => ({ items: [] }),
    });

    const requestedUrls = () =>
        (apiBaseGet as jest.Mock).mock.calls.map((call: unknown[]) => call[0] as string);

    let apiBaseGet: jest.Mock;

    const installServer = (routes: Record<string, Handler>) => {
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
        mockOpenMediaItem.mockReturnValue(false);
    });

    it('shows every block filled when all endpoints answer', async () => {
        installServer(populatedRoutes());
        renderHome();

        expect(await screen.findByText('photo.jpg')).toBeInTheDocument();
        expect(await screen.findByText('cover.jpg')).toBeInTheDocument();
        expect(await screen.findByText('favorite.mp4')).toBeInTheDocument();
        expect(await screen.findByText('Track Title')).toBeInTheDocument();
        expect(await screen.findByText('Great Show')).toBeInTheDocument();
        expect(await screen.findByText('Standalone Movie.mp4')).toBeInTheDocument();
        expect(await screen.findByText('HOME_STORAGE_LABEL')).toBeInTheDocument();
        expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    });

    it('lays the blocks out in the order of the spec', async () => {
        installServer(populatedRoutes());
        renderHome();
        await screen.findByText('photo.jpg');

        const blockTitles = screen
            .getAllByRole('heading', { level: 2 })
            .map((heading) => heading.textContent);
        expect(blockTitles).toEqual([
            'VIDEO_CONTINUE_WATCHING',
            'HOME_CONTINUE_LISTENING',
            'HOME_RECENT_PHOTOS',
            'RECENT_FILES',
            'STARRED_FILES',
            'STATUS_SYSTEM_TITLE',
            'HOME_SHORTCUTS_TITLE',
        ]);
    });

    it('links every content block to its complete list through View all', async () => {
        installServer(populatedRoutes());
        renderHome();
        await screen.findByText('photo.jpg');

        const viewAllHrefOfBlock = (blockTitle: string) => {
            const block = screen
                .getByRole('heading', { level: 2, name: blockTitle })
                .closest('section') as HTMLElement;
            return within(block)
                .getByRole('link', { name: 'HOME_VIEW_ALL_OF' })
                .getAttribute('href');
        };

        expect(screen.getAllByRole('link', { name: 'HOME_VIEW_ALL_OF' })).toHaveLength(5);
        expect(viewAllHrefOfBlock('VIDEO_CONTINUE_WATCHING')).toBe('/videos/continue');
        expect(viewAllHrefOfBlock('HOME_CONTINUE_LISTENING')).toBe('/music');
        expect(viewAllHrefOfBlock('HOME_RECENT_PHOTOS')).toBe('/images');
        expect(viewAllHrefOfBlock('RECENT_FILES')).toBe('/files?filter=changed');
        expect(viewAllHrefOfBlock('STARRED_FILES')).toBe('/favorites');
    });

    it('reloads every block from the header while keeping the content on screen', async () => {
        installServer(populatedRoutes());
        renderHome();
        await screen.findByText('photo.jpg');
        const requestedUrls = () => apiBaseGet.mock.calls.map((call: unknown[]) => String(call[0]));
        const recentFileRequestsBeforeReload = requestedUrls().filter((url) =>
            url.includes('/analytics/recent-files')
        ).length;
        const favoriteRequestsBeforeReload = requestedUrls().filter((url) =>
            url.includes('/files/starred')
        ).length;

        fireEvent.click(screen.getByRole('button', { name: 'HOME_RELOAD' }));

        expect(screen.getByText('photo.jpg')).toBeInTheDocument();
        await waitFor(() => {
            expect(
                requestedUrls().filter((url) => url.includes('/analytics/recent-files')).length
            ).toBeGreaterThan(recentFileRequestsBeforeReload);
            expect(
                requestedUrls().filter((url) => url.includes('/files/starred')).length
            ).toBeGreaterThan(favoriteRequestsBeforeReload);
        });
        expect(screen.getByText('photo.jpg')).toBeInTheDocument();
    });

    it('revalidates the content blocks when Home is opened again while its cache is still fresh', async () => {
        installServer(populatedRoutes());
        const queryClient = new QueryClient({
            defaultOptions: { queries: { retry: false, staleTime: 60_000 } },
        });
        const homeTree = (
            <QueryClientProvider client={queryClient}>
                <MemoryRouter>
                    <HomeScreen />
                </MemoryRouter>
            </QueryClientProvider>
        );
        const requestsTo = (route: string) =>
            requestedUrls().filter((url) => url.includes(route)).length;

        const firstVisit = render(homeTree);
        await screen.findByText('photo.jpg');
        const imageRequestsBefore = requestsTo('/image/library');
        const recentFileRequestsBefore = requestsTo('/analytics/recent-files');
        const storageRequestsBefore = requestsTo('/analytics/storage');
        firstVisit.unmount();

        render(homeTree);

        expect(screen.getByText('photo.jpg')).toBeInTheDocument();
        await waitFor(() => {
            expect(requestsTo('/image/library')).toBeGreaterThan(imageRequestsBefore);
            expect(requestsTo('/analytics/recent-files')).toBeGreaterThan(recentFileRequestsBefore);
        });
        expect(requestsTo('/analytics/storage')).toBe(storageRequestsBefore);
        expect(screen.getByText('photo.jpg')).toBeInTheDocument();
    });

    it('opens a recent file through the media opener and falls back to the Files route', async () => {
        installServer(populatedRoutes());
        renderHome();

        fireEvent.click(await screen.findByRole('button', { name: /photo\.jpg/i }));

        expect(mockOpenMediaItem).toHaveBeenCalledWith(
            expect.objectContaining({ id: 21, name: 'photo.jpg' })
        );
        expect(mockNavigate).toHaveBeenCalledWith({
            pathname: '/files',
            search: '?path=%2Fphotos%2Fphoto.jpg',
        });
    });

    it('asks the library for the six most recently added photos', async () => {
        installServer(populatedRoutes());
        renderHome();
        await screen.findByText('cover.jpg');

        expect(apiBaseGet).toHaveBeenCalledWith(
            '/image/library',
            expect.objectContaining({
                params: expect.objectContaining({
                    sort: 'added_at',
                    order: 'desc',
                    page_size: 6,
                }),
            })
        );
    });

    it('opens a recent photo in the gallery viewer by its file id', async () => {
        installServer(populatedRoutes());
        renderHome();

        fireEvent.click(await screen.findByRole('button', { name: /IMAGES_OPEN_IMAGE_ARIA/ }));

        expect(mockOpenMediaItem).toHaveBeenCalledWith({
            id: 41,
            name: 'cover.jpg',
            format: '.jpg',
            path: '/photos/cover.jpg',
        });
    });

    it('keeps recent files and shows the storage plus a health error that retries only the health endpoint', async () => {
        const routes = populatedRoutes();
        routes['/analytics/health'] = serverFailure(500, 'health down');
        installServer(routes);
        renderHome();

        expect(await screen.findByText('photo.jpg')).toBeInTheDocument();
        expect(await screen.findByText('health down')).toBeInTheDocument();
        expect(screen.getByText('HOME_STORAGE_LABEL')).toBeInTheDocument();
        expect(screen.getAllByRole('alert')).toHaveLength(1);

        apiBaseGet.mockClear();
        routes['/analytics/health'] = healthyHealthRoute;
        fireEvent.click(within(screen.getByRole('alert')).getByRole('button'));

        expect(await screen.findByText('HOME_INDEX_LABEL')).toBeInTheDocument();
        expect(requestedUrls()).toEqual(['/analytics/health']);
        expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    });

    it('highlights a failed backup with its error and links to the backup settings', async () => {
        const routes = populatedRoutes();
        routes['/backup/status'] = () => ({
            ...healthyBackupStatus,
            status: 'failed',
            last_error: 'destination unreachable',
        });
        installServer(routes);
        renderHome();

        const backupLink = (await screen.findByText('destination unreachable')).closest('a');
        expect(backupLink).toHaveAttribute('href', '/settings#backup');
        expect(backupLink).toHaveAttribute('data-problem', 'true');
        expect(backupLink).toHaveAccessibleName('HOME_PROBLEM_LABEL: HOME_BACKUP_LABEL');
        expect(document.querySelectorAll('[data-problem="true"]')).toHaveLength(1);
    });

    it('highlights a partially failed backup even without an error message', async () => {
        const routes = populatedRoutes();
        routes['/backup/status'] = () => ({
            ...healthyBackupStatus,
            status: 'partial_fail',
            last_error: '',
        });
        installServer(routes);
        renderHome();

        const backupLink = (await screen.findByText('HOME_BACKUP_LABEL')).closest('a');
        expect(backupLink).toHaveAttribute('href', '/settings#backup');
        expect(backupLink).toHaveAttribute('data-problem', 'true');
    });

    it('highlights an indexing in error and links to the indexing settings', async () => {
        const routes = populatedRoutes();
        routes['/analytics/health'] = () => ({ ...healthyHealth, status: 'error' });
        installServer(routes);
        renderHome();

        const indexingLink = (await screen.findByText('HOME_INDEX_LABEL')).closest('a');
        expect(indexingLink).toHaveAttribute('href', '/settings#indexing');
        expect(indexingLink).toHaveAttribute('data-problem', 'true');
        expect(screen.getByText('HOME_BACKUP_UP_TO_DATE').closest('a')).not.toHaveAttribute(
            'data-problem'
        );
    });

    it('highlights indexing when the last 24 hours had errors', async () => {
        const routes = populatedRoutes();
        routes['/analytics/health'] = () => ({ ...healthyHealth, errors_last_24h: 4 });
        installServer(routes);
        renderHome();

        const errorsLink = (await screen.findByText('HOME_ERRORS_LABEL')).closest('a');
        expect(errorsLink).toHaveAttribute('data-problem', 'true');
    });

    it('shows the tasks in progress linking to the tasks screen', async () => {
        installServer(populatedRoutes());
        renderHome();

        const jobsLink = (await screen.findByText('HOME_JOBS_IN_PROGRESS')).closest('a');
        expect(jobsLink).toHaveAttribute('href', '/jobs');
        expect(jobsLink).not.toHaveAttribute('data-problem');
        expect(screen.getByText('HOME_JOBS_BREAKDOWN')).toBeInTheDocument();
    });

    it.each([
        ['/backup/status', 'backup down'],
        ['/jobs/active-count', 'jobs down'],
    ])('shows an error only for the part whose %s endpoint fails', async (url, message) => {
        const routes = populatedRoutes();
        routes[url] = serverFailure(500, message);
        installServer(routes);
        renderHome();

        expect(await screen.findByText(message)).toBeInTheDocument();
        expect(screen.getByText('HOME_STORAGE_LABEL')).toBeInTheDocument();
        expect(screen.getByText('HOME_INDEX_LABEL')).toBeInTheDocument();
        expect(screen.getAllByRole('alert')).toHaveLength(1);
    });

    it('asks for the six most recent files', async () => {
        installServer(populatedRoutes());
        renderHome();
        await screen.findByText('photo.jpg');

        expect(apiBaseGet).toHaveBeenCalledWith('/analytics/recent-files', {
            params: { limit: 6 },
        });
    });

    it('asks each status part only for its own endpoint with its own parameters', async () => {
        installServer(populatedRoutes());
        renderHome();
        await screen.findByText('HOME_INDEX_LABEL');
        await screen.findByText('HOME_JOBS_IN_PROGRESS');

        expect(apiBaseGet).toHaveBeenCalledWith('/analytics/storage', {
            params: { period: '30d' },
        });
        expect(apiBaseGet).toHaveBeenCalledWith('/analytics/health');
        expect(apiBaseGet).toHaveBeenCalledWith('/backup/status');
        expect(apiBaseGet).toHaveBeenCalledWith('/jobs/active-count');
    });

    it('asks the favorites block for the most recently starred files', async () => {
        installServer(populatedRoutes());
        renderHome();
        await screen.findByText('favorite.mp4');

        const favoritesRequest = apiBaseGet.mock.calls.find(
            (call: unknown[]) => call[0] === '/files/starred'
        );
        expect(favoritesRequest?.[1]).toEqual({
            params: { page: 1, page_size: 6, sort: 'starred_at' },
        });
    });

    it('shows an error only on the favorites block when /files/starred fails', async () => {
        const routes = populatedRoutes();
        routes['/files/starred'] = serverFailure(500, 'starred down');
        installServer(routes);
        renderHome();

        expect(await screen.findByText('starred down')).toBeInTheDocument();
        expect(await screen.findByText('photo.jpg')).toBeInTheDocument();
        expect(await screen.findByText('Track Title')).toBeInTheDocument();
        expect(screen.getAllByRole('alert')).toHaveLength(1);
        expect(screen.queryByText('HOME_FAVORITES_EMPTY')).not.toBeInTheDocument();
    });

    it('shows the series name and episode label and links to the player with the playlist', async () => {
        installServer(populatedRoutes());
        renderHome();

        const seriesTitle = await screen.findByText('Great Show');
        expect(screen.getByText('HOME_VIDEO_EPISODE_LABEL')).toBeInTheDocument();
        expect(seriesTitle.closest('a')).toHaveAttribute('href', '/video/5?playlist=14');
    });

    it('shows the file name and folder for a video outside a series and links without playlist', async () => {
        installServer(populatedRoutes());
        renderHome();

        const movieTitle = await screen.findByText('Standalone Movie.mp4');
        expect(screen.getByText('/movies')).toBeInTheDocument();
        expect(movieTitle.closest('a')).toHaveAttribute('href', '/video/7');
    });

    it('labels the episode without season and falls back to the file name without episode', async () => {
        const routes = populatedRoutes();
        routes['/video/continue'] = () => [
            {
                video: { id: 5, name: 'Loose Episode.mkv', parent_path: '/shows' },
                position_seconds: 50,
                duration_seconds: 100,
                playlist_id: 14,
                series_name: 'Great Show',
                season: null,
                episode: 6,
            },
            {
                video: { id: 8, name: 'Special.mkv', parent_path: '/shows' },
                position_seconds: 20,
                duration_seconds: 100,
                playlist_id: 14,
                series_name: 'Other Show',
                season: null,
                episode: null,
            },
        ];
        installServer(routes);
        renderHome();

        expect(await screen.findByText('HOME_VIDEO_EPISODE_LABEL_NO_SEASON')).toBeInTheDocument();
        expect(screen.getByText('Special.mkv')).toBeInTheDocument();
    });

    it('asks for four continue watching videos and never reads the saved playback state', async () => {
        installServer(populatedRoutes());
        renderHome();

        await screen.findByText('Great Show');
        expect(apiBaseGet).toHaveBeenCalledWith('/video/continue', { params: { limit: 4 } });
        expect(requestedUrls()).not.toContain('/video/playback/state');
    });

    it('shows the saved queue track when the player state fails', async () => {
        const routes = populatedRoutes();
        routes['/music/player-state/'] = serverFailure(500, 'state down');
        installServer(routes);
        renderHome();

        expect(await screen.findByText('Track Title')).toBeInTheDocument();
        expect(await screen.findByText('state down')).toBeInTheDocument();
        expect(screen.getAllByRole('alert')).toHaveLength(1);
    });

    it('shows the music error and no empty state when the queue fails', async () => {
        const routes = populatedRoutes();
        routes['/music/player-state/queue'] = serverFailure(500, 'queue down');
        installServer(routes);
        renderHome();

        expect(await screen.findByText('queue down')).toBeInTheDocument();
        expect(screen.queryByText('HOME_MUSIC_EMPTY')).not.toBeInTheDocument();
    });

    const recentPlays = [
        { track: { id: 61, name: 'one.mp3', metadata: { title: 'First Song' } }, play_count: 3 },
        { track: { id: 62, name: 'two.mp3', metadata: { title: 'Second Song' } }, play_count: 1 },
    ];

    it('lists the recently played tracks when the queue is empty and plays the chosen one', async () => {
        const routes = emptyRoutes();
        routes['/music/library/recent-plays'] = () => ({ items: recentPlays });
        installServer(routes);
        renderHome();

        expect(await screen.findByText('First Song')).toBeInTheDocument();
        expect(screen.getByText('Second Song')).toBeInTheDocument();
        expect(apiBaseGet).toHaveBeenCalledWith('/music/library/recent-plays', {
            params: { page: 1, page_size: 6 },
        });

        fireEvent.click(
            screen.getAllByRole('button', { name: 'MUSIC_HOME_PLAY_TRACK' })[0] as HTMLElement
        );
        expect(mockReplaceQueue).toHaveBeenCalledWith(
            recentPlays.map((playedTrack) => playedTrack.track),
            0
        );
    });

    it('does not ask for recent plays when the queue has a track', async () => {
        installServer(populatedRoutes());
        renderHome();

        await screen.findByText('Track Title');
        expect(requestedUrls()).not.toContain('/music/library/recent-plays');
    });

    it('shows the error only in the music block when recent plays fail', async () => {
        const routes = emptyRoutes();
        routes['/music/library/recent-plays'] = serverFailure(500, 'plays down');
        installServer(routes);
        renderHome();

        expect(await screen.findByText('plays down')).toBeInTheDocument();
        expect(screen.getAllByRole('alert')).toHaveLength(1);
        expect(screen.queryByText('HOME_MUSIC_EMPTY')).not.toBeInTheDocument();
    });

    it('shows one video error when /video/continue fails', async () => {
        const routes = populatedRoutes();
        routes['/video/continue'] = serverFailure(500, 'continue down');
        installServer(routes);
        renderHome();

        expect(await screen.findByText('continue down')).toBeInTheDocument();
        expect(screen.getAllByRole('alert')).toHaveLength(1);
    });

    it('shows every empty block with its action to get started and no error', async () => {
        installServer(emptyRoutes());
        renderHome();

        expect(await screen.findByText('HOME_RECENT_EMPTY')).toBeInTheDocument();
        expect(await screen.findByText('HOME_IMAGES_EMPTY')).toBeInTheDocument();
        expect(await screen.findByText('HOME_FAVORITES_EMPTY')).toBeInTheDocument();
        expect(await screen.findByText('HOME_MUSIC_EMPTY')).toBeInTheDocument();
        expect(await screen.findByText('HOME_VIDEO_EMPTY')).toBeInTheDocument();
        expect(screen.queryByRole('alert')).not.toBeInTheDocument();

        const hrefOf = (label: string) => screen.getByRole('link', { name: label });
        expect(hrefOf('HOME_EMPTY_ACTION_FILES')).toHaveAttribute('href', '/files');
        expect(hrefOf('HOME_EMPTY_ACTION_IMAGES')).toHaveAttribute('href', '/images');
        expect(hrefOf('HOME_EMPTY_ACTION_FAVORITES')).toHaveAttribute('href', '/files');
        expect(hrefOf('HOME_EMPTY_ACTION_VIDEOS')).toHaveAttribute('href', '/videos');
        expect(hrefOf('HOME_EMPTY_ACTION_MUSIC')).toHaveAttribute('href', '/music');
    });
});
