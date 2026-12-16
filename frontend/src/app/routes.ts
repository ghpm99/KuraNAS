export const appRoutes = {
    root: '/',
    home: '/home',
    files: '/files',
    openFile: '/open-file',
    openDownload: '/open-download',
    favorites: '/favorites',
    legacyFavorites: '/starred',
    settings: '/settings',
    activityDiary: '/activity-diary',
    legacyActivityDiary: '/internal/activity-diary',
    analytics: '/analytics',
    about: '/about',
    configWizard: '/internal/config-wizard',
    images: '/images',
    music: '/music',
    videos: '/videos',
    documents: '/documents',
    documentViewer: '/documents/view',
    assistant: '/assistant',
    takeout: '/takeout',
    takeoutImportedPhotos: '/takeout/imported-photos',
    captures: '/captures',
    ingest: '/ingest',
    vacuum: '/vacuum',
    downloads: '/downloads',
    trash: '/trash',
    videoPlayerBase: '/video',
    notifications: '/notifications',
    jobs: '/jobs',
    email: '/email',
    vault: '/vault',
} as const;

export const buildJobDetailUrl = (jobId: number): string => `${appRoutes.jobs}/${jobId}`;

export const isVideoPlayerRoute = (pathname: string) =>
    pathname.startsWith(`${appRoutes.videoPlayerBase}/`);

export const buildVideoPlayerUrl = (fileId: number): string =>
    `${appRoutes.videoPlayerBase}/${fileId}`;

export type ImageSection =
    'library' | 'recent' | 'captures' | 'photos' | 'favorites' | 'folders' | 'albums';
export type MusicSection =
    'home' | 'search' | 'tracks' | 'playlists' | 'artists' | 'albums' | 'genres' | 'folders';
export type VideoSection =
    'home' | 'continue' | 'series' | 'movies' | 'personal' | 'clips' | 'folders' | 'hidden';
export type AnalyticsSection = 'overview' | 'library' | 'largest' | 'duplicates';

export const getImageRoute = (section: ImageSection) => {
    if (section === 'library') {
        return appRoutes.images;
    }

    return `${appRoutes.images}/${section}`;
};

export const isImageRoute = (pathname: string) =>
    pathname === appRoutes.images || pathname.startsWith(`${appRoutes.images}/`);

export const getMusicRoute = (section: MusicSection) => {
    if (section === 'home') {
        return appRoutes.music;
    }

    return `${appRoutes.music}/${section}`;
};

export const isMusicRoute = (pathname: string) =>
    pathname === appRoutes.music || pathname.startsWith(`${appRoutes.music}/`);

export const getVideoRoute = (section: VideoSection) => {
    if (section === 'home') {
        return appRoutes.videos;
    }

    return `${appRoutes.videos}/${section}`;
};

export const isVideoRoute = (pathname: string) =>
    pathname === appRoutes.videos || pathname.startsWith(`${appRoutes.videos}/`);

export const buildImageFolderUrl = (folderPath: string): string => {
    const foldersRoute = getImageRoute('folders');
    return folderPath
        ? `${foldersRoute}?${new URLSearchParams({ folder: folderPath })}`
        : foldersRoute;
};

export const buildVideoFolderUrl = (folderPath: string): string => {
    const foldersRoute = getVideoRoute('folders');
    return folderPath
        ? `${foldersRoute}?${new URLSearchParams({ folder: folderPath })}`
        : foldersRoute;
};

export const getAnalyticsRoute = (section: AnalyticsSection) => {
    if (section === 'overview') {
        return appRoutes.analytics;
    }

    return `${appRoutes.analytics}/${section}`;
};

export const getFilesRecentlyChangedRoute = () => `${appRoutes.files}?filter=changed`;

export const getAnalyticsImageDuplicatesRoute = () => `${appRoutes.analytics}?type=image`;

export const isAnalyticsRoute = (pathname: string) =>
    pathname === appRoutes.analytics || pathname.startsWith(`${appRoutes.analytics}/`);

export const getFileBrowserRootPath = (pathname: string) => {
    if (
        pathname === appRoutes.favorites ||
        pathname.startsWith(`${appRoutes.favorites}/`) ||
        pathname === appRoutes.legacyFavorites
    ) {
        return appRoutes.favorites;
    }

    return appRoutes.files;
};

export const buildBrowserUrl = (browserRootPath: string, filePath: string): string => {
    if (!filePath) return browserRootPath;
    const encodedPath = filePath
        .split('/')
        .map((segment) => encodeURIComponent(segment))
        .join('/');
    return `${browserRootPath}${encodedPath.startsWith('/') ? '' : '/'}${encodedPath}`;
};

export const buildOpenFileUrl = (fileId: number): string => `${appRoutes.openFile}/${fileId}`;

export const buildOpenDownloadUrl = (downloadId: number): string =>
    `${appRoutes.openDownload}/${downloadId}`;

export const buildOpenEmailMessageUrl = (messageId: number): string =>
    `${appRoutes.email}?message=${messageId}`;

export const buildFilesUrl = (filePath: string): string =>
    buildBrowserUrl(appRoutes.files, filePath);

export const buildFavoritesUrl = (filePath: string): string =>
    buildBrowserUrl(appRoutes.favorites, filePath);

export const buildDocumentsListUrl = (listSearch: string): string =>
    listSearch ? `${appRoutes.documents}?${listSearch}` : appRoutes.documents;

export const buildDocumentViewerUrl = (
    fileId: number,
    listSearch: string,
    pageNumber?: number
): string => {
    const params = new URLSearchParams();
    const listParams = listSearch.replace(/^\?/, '');
    if (listParams) params.set('from', listParams);
    if (pageNumber !== undefined) params.set('page', String(pageNumber));
    const serializedParams = params.toString();
    const viewerPath = `${appRoutes.documentViewer}/${fileId}`;
    return serializedParams ? `${viewerPath}?${serializedParams}` : viewerPath;
};
