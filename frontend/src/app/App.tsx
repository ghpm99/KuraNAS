import { lazy, Suspense } from 'react';
import AppProviders from '@/components/providers/appProviders';

import { appRoutes, getMusicRoute, isVideoPlayerRoute } from '@/app/routes';
import { Navigate, Outlet, Route, Routes, useLocation } from 'react-router-dom';
import { AppShell } from '@/components/layout/AppShell/AppShell';
import GlobalPlayerControl from '@/features/music/components/player/GlobalPlayerControl';
import ErrorBoundary from '@/components/ErrorBoundary';
import AutoShutdownBanner from '@/components/layout/AutoShutdownBanner/AutoShutdownBanner';
import ConnectionBanner from '@/components/layout/ConnectionBanner/ConnectionBanner';
import RouteErrorBoundary from '@/components/layout/RouteErrorBoundary/RouteErrorBoundary';
import RouteFallback from '@/components/layout/RouteFallback/RouteFallback';
import ZipDownloadConfirmationProvider from '@/features/files/fileActions/zipDownloadConfirmation/ZipDownloadConfirmationProvider';
import UploadQueueProvider from '@/features/files/upload/uploadQueueProvider';
import TakeoutUploadQueueProvider from '@/components/takeout/TakeoutUploadQueueProvider';

const HomePage = lazy(() => import('@/pages/home'));
const FilePage = lazy(() => import('@/pages/files'));
const FavoritesPage = lazy(() => import('@/pages/favorites'));
const DocumentsPage = lazy(() => import('@/pages/documents'));
const DocumentViewerPage = lazy(() => import('@/pages/documentViewer'));
const SettingsPage = lazy(() => import('@/pages/settings'));
const ActivityDiaryPage = lazy(() => import('@/pages/activityDiary'));
const AnalyticsPage = lazy(() => import('@/pages/analytics'));
const AboutPage = lazy(() => import('@/pages/about'));
const ConfigWizardPage = lazy(() => import('@/pages/configWizard'));
const NotificationsPage = lazy(() => import('@/pages/notifications'));
const JobsPage = lazy(() => import('@/pages/jobs'));
const JobDetailPage = lazy(() => import('@/pages/jobs/detail'));
const ImagesPage = lazy(() => import('@/pages/images'));
const MusicPage = lazy(() => import('@/pages/music'));
const MusicHomeScreen = lazy(() => import('@/features/music/components/MusicHomeScreen'));
const AllTracksView = lazy(() => import('@/features/music/views/AllTracksView'));
const AlbumsView = lazy(() => import('@/features/music/views/AlbumsView'));
const ArtistsView = lazy(() => import('@/features/music/views/ArtistsView'));
const FoldersView = lazy(() => import('@/features/music/views/FoldersView'));
const GenresView = lazy(() => import('@/features/music/views/GenresView'));
const SearchView = lazy(() => import('@/features/music/views/SearchView'));
const PlaylistsView = lazy(() => import('@/features/music/views/PlaylistsView'));
const VideosPage = lazy(() => import('@/pages/videos/videos'));
const AssistantPage = lazy(() => import('@/pages/assistant'));
const TakeoutPage = lazy(() => import('@/pages/takeout'));
const TakeoutImportedPhotosRedirectPage = lazy(() => import('@/pages/takeout/importedPhotos'));
const CapturesPage = lazy(() => import('@/pages/captures'));
const IngestPage = lazy(() => import('@/pages/ingest'));
const VacuumPage = lazy(() => import('@/pages/vacuum'));
const DownloadsPage = lazy(() => import('@/pages/downloads'));
const EmailPage = lazy(() => import('@/pages/email'));
const VaultPage = lazy(() => import('@/pages/vault'));
const TrashPage = lazy(() => import('@/pages/trash'));
const OpenFileRedirectPage = lazy(() => import('@/pages/files/open'));
const OpenDownloadRedirectPage = lazy(() => import('@/pages/ingest/open'));
const NotFoundPage = lazy(() => import('@/pages/notFound'));
const VideoPlayerPage = lazy(() => import('@/pages/videoPlayer/videoPlayer'));

function ShellLayout() {
    return (
        <UploadQueueProvider>
            <ZipDownloadConfirmationProvider>
                <TakeoutUploadQueueProvider>
                    <AppShell
                        banner={
                            <>
                                <ConnectionBanner />
                                <AutoShutdownBanner />
                            </>
                        }
                    >
                        <RouteErrorBoundary>
                            <Suspense fallback={<RouteFallback />}>
                                <Outlet />
                            </Suspense>
                        </RouteErrorBoundary>
                    </AppShell>
                </TakeoutUploadQueueProvider>
            </ZipDownloadConfirmationProvider>
        </UploadQueueProvider>
    );
}

function AppContent() {
    const location = useLocation();
    const hidePlayer = isVideoPlayerRoute(location.pathname);

    return (
        <Suspense fallback={<RouteFallback />}>
            <Routes>
                <Route path={appRoutes.root} element={<Navigate to={appRoutes.home} replace />} />
                <Route
                    path={appRoutes.legacyFavorites}
                    element={<Navigate to={appRoutes.favorites} replace />}
                />
                <Route
                    path={appRoutes.legacyActivityDiary}
                    element={<Navigate to={appRoutes.activityDiary} replace />}
                />
                <Route element={<ShellLayout />}>
                    <Route path={appRoutes.home} element={<HomePage />} />
                    <Route
                        path={`${appRoutes.openFile}/:fileId`}
                        element={<OpenFileRedirectPage />}
                    />
                    <Route
                        path={`${appRoutes.openDownload}/:downloadId`}
                        element={<OpenDownloadRedirectPage />}
                    />
                    <Route path={`${appRoutes.files}/*`} element={<FilePage />} />
                    <Route path={`${appRoutes.favorites}/*`} element={<FavoritesPage />} />
                    <Route path={appRoutes.documents} element={<DocumentsPage />} />
                    <Route
                        path={`${appRoutes.documentViewer}/:fileId`}
                        element={<DocumentViewerPage />}
                    />
                    <Route path={appRoutes.settings} element={<SettingsPage />} />
                    <Route path={appRoutes.activityDiary} element={<ActivityDiaryPage />} />
                    <Route path={`${appRoutes.analytics}/*`} element={<AnalyticsPage />} />
                    <Route path={appRoutes.about} element={<AboutPage />} />
                    <Route path={appRoutes.configWizard} element={<ConfigWizardPage />} />
                    <Route path={appRoutes.notifications} element={<NotificationsPage />} />
                    <Route path={appRoutes.jobs} element={<JobsPage />} />
                    <Route path={`${appRoutes.jobs}/:id`} element={<JobDetailPage />} />
                    <Route path={`${appRoutes.images}/*`} element={<ImagesPage />} />
                    <Route path={`${appRoutes.music}/*`} element={<MusicPage />}>
                        <Route index element={<MusicHomeScreen />} />
                        <Route path="search" element={<SearchView />} />
                        <Route path="tracks" element={<AllTracksView />} />
                        <Route path="playlists" element={<PlaylistsView />} />
                        <Route path="artists" element={<ArtistsView />} />
                        <Route path="albums" element={<AlbumsView />} />
                        <Route path="genres" element={<GenresView />} />
                        <Route path="folders" element={<FoldersView />} />
                        <Route path="*" element={<Navigate to={getMusicRoute('home')} replace />} />
                    </Route>
                    <Route path={`${appRoutes.videos}/*`} element={<VideosPage />} />
                    <Route path={appRoutes.assistant} element={<AssistantPage />} />
                    <Route path={appRoutes.takeout} element={<TakeoutPage />} />
                    <Route
                        path={appRoutes.takeoutImportedPhotos}
                        element={<TakeoutImportedPhotosRedirectPage />}
                    />
                    <Route path={appRoutes.captures} element={<CapturesPage />} />
                    <Route path={appRoutes.ingest} element={<IngestPage />} />
                    <Route path={appRoutes.vacuum} element={<VacuumPage />} />
                    <Route path={appRoutes.downloads} element={<DownloadsPage />} />
                    <Route path={appRoutes.email} element={<EmailPage />} />
                    <Route path={appRoutes.vault} element={<VaultPage />} />
                    <Route path={appRoutes.trash} element={<TrashPage />} />
                    <Route path="*" element={<NotFoundPage />} />
                </Route>
                <Route path={`${appRoutes.videoPlayerBase}/:id`} element={<VideoPlayerPage />} />
            </Routes>
            {!hidePlayer && <GlobalPlayerControl />}
        </Suspense>
    );
}

export default function App() {
    return (
        <AppProviders>
            <ErrorBoundary>
                <AppContent />
            </ErrorBoundary>
        </AppProviders>
    );
}
