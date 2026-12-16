import { render, screen } from '@testing-library/react';
import App from './App';

const mockUseLocation = jest.fn();
const mockNavigate = jest.fn();

jest.mock('react-router-dom', () => ({
    Routes: ({ children }: any) => <div data-testid="routes">{children}</div>,
    Route: ({ element, children }: any) => (
        <div>
            {element}
            {children}
        </div>
    ),
    Navigate: () => <div>Navigate</div>,
    Outlet: () => <div data-testid="outlet">Outlet</div>,
    useLocation: () => mockUseLocation(),
    useNavigate: () => mockNavigate,
}));

jest.mock('@/components/layout/AppShell/AppShell', () => ({
    AppShell: ({ children }: any) => <div data-testid="app-shell">{children}</div>,
}));

jest.mock('@/features/files/upload/uploadQueueProvider', () => ({ children }: any) => (
    <div data-testid="upload-queue-provider">{children}</div>
));
jest.mock('@/components/takeout/TakeoutUploadQueueProvider', () => ({ children }: any) => (
    <div data-testid="takeout-upload-queue-provider">{children}</div>
));
jest.mock('@/components/providers/appProviders', () => ({ children }: any) => (
    <div data-testid="app-providers">{children}</div>
));
jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string) => key,
    }),
}));
jest.mock('@/components/search/useGlobalSearch', () => ({
    __esModule: true,
    default: () => ({
        openSearch: jest.fn(),
        shortcut: 'Ctrl+K',
    }),
}));
jest.mock('@/components/providers/notificationProvider/notificationContext', () => ({
    useNotifications: () => ({
        notifications: [],
        unreadCount: 0,
        markAllAsRead: jest.fn(),
        markAsRead: jest.fn(),
        refresh: jest.fn(),
    }),
}));
jest.mock('@/features/music/providers/GlobalMusicProvider', () => ({
    __esModule: true,
    useGlobalMusic: () => ({ hasQueue: true }),
    GlobalMusicProvider: ({ children }: any) => <div data-testid="music-providers">{children}</div>,
}));
jest.mock('@/features/music/components/player/GlobalPlayerControl', () => () => (
    <div>GlobalPlayerControl</div>
));
jest.mock('@/components/ErrorBoundary', () => ({ children }: any) => (
    <div data-testid="error-boundary">{children}</div>
));

jest.mock('@/pages/activityDiary', () => () => <div>ActivityDiaryPage</div>);
jest.mock('@/pages/analytics', () => () => <div>AnalyticsPage</div>);
jest.mock('@/pages/favorites', () => () => <div>FavoritesPage</div>);
jest.mock('@/pages/files', () => () => <div>FilePage</div>);
jest.mock('@/pages/home', () => () => <div>HomePage</div>);
jest.mock('@/pages/about', () => () => <div>AboutPage</div>);
jest.mock('@/pages/configWizard', () => () => <div>ConfigWizardPage</div>);
jest.mock('@/pages/images', () => () => <div>ImagesPage</div>);
jest.mock('@/pages/music', () => () => <div>MusicPage</div>);
jest.mock('@/features/music/components/MusicHomeScreen', () => () => <div>MusicHomeScreen</div>);
jest.mock('@/features/music/views/AllTracksView', () => () => <div>AllTracksView</div>);
jest.mock('@/features/music/views/AlbumsView', () => () => <div>AlbumsView</div>);
jest.mock('@/features/music/views/ArtistsView', () => () => <div>ArtistsView</div>);
jest.mock('@/features/music/views/FoldersView', () => () => <div>FoldersView</div>);
jest.mock('@/features/music/views/GenresView', () => () => <div>GenresView</div>);
jest.mock('@/features/music/views/PlaylistsView', () => () => <div>PlaylistsView</div>);
jest.mock('@/features/music/views/SearchView', () => () => <div>SearchView</div>);
jest.mock('@/pages/notifications', () => () => <div>NotificationsPage</div>);
jest.mock('@/pages/jobs', () => () => <div>JobsPage</div>);
jest.mock('@/pages/jobs/detail', () => () => <div>JobDetailPage</div>);
jest.mock('@/pages/settings', () => () => <div>SettingsPage</div>);
jest.mock('@/pages/videos/videos', () => () => <div>VideosPage</div>);
jest.mock('@/pages/videoPlayer/videoPlayer', () => () => <div>VideoPlayerPage</div>);
jest.mock('@/pages/takeout', () => () => <div>TakeoutPage</div>);
jest.mock('@/pages/takeout/importedPhotos', () => () => (
    <div>TakeoutImportedPhotosRedirectPage</div>
));
jest.mock('@/pages/files/open', () => () => <div>OpenFileRedirectPage</div>);
jest.mock('@/pages/ingest/open', () => () => <div>OpenDownloadRedirectPage</div>);
jest.mock('@/pages/captures', () => () => <div>CapturesPage</div>);
jest.mock('@/pages/vacuum', () => () => <div>VacuumPage</div>);
jest.mock('@/pages/ingest', () => () => <div>IngestPage</div>);
jest.mock('@/pages/downloads', () => () => <div>DownloadsPage</div>);
jest.mock('@/pages/trash', () => () => <div>TrashPage</div>);
jest.mock('@/pages/documents', () => () => <div>DocumentsPage</div>);
jest.mock('@/pages/documentViewer', () => () => <div>DocumentViewerPage</div>);
jest.mock('@/pages/assistant', () => () => <div>AssistantPage</div>);
jest.mock('@/pages/email', () => () => <div>EmailPage</div>);
jest.mock('@/pages/vault', () => () => <div>VaultPage</div>);

describe('App', () => {
    it('shows global player when route is not video', async () => {
        mockUseLocation.mockReturnValue({ pathname: '/music' });
        render(<App />);

        expect(screen.getByTestId('app-providers')).toBeInTheDocument();
        expect(await screen.findByText('GlobalPlayerControl')).toBeInTheDocument();
    });

    it('hides global player on video route', async () => {
        mockUseLocation.mockReturnValue({ pathname: '/video/22' });
        render(<App />);

        expect(await screen.findByTestId('routes')).toBeInTheDocument();
        expect(screen.queryByText('GlobalPlayerControl')).not.toBeInTheDocument();
    });

    it('registers the jobs list and the job detail pages', async () => {
        mockUseLocation.mockReturnValue({ pathname: '/jobs/5' });
        render(<App />);

        expect(await screen.findByText('JobsPage')).toBeInTheDocument();
        expect(await screen.findByText('JobDetailPage')).toBeInTheDocument();
    });

    it('registers the e-mail page', async () => {
        mockUseLocation.mockReturnValue({ pathname: '/email' });
        render(<App />);

        expect(await screen.findByText('EmailPage')).toBeInTheDocument();
    });

    it('registers the vault page', async () => {
        mockUseLocation.mockReturnValue({ pathname: '/vault' });
        render(<App />);

        expect(await screen.findByText('VaultPage')).toBeInTheDocument();
    });
});
