import { apiBase } from '.';
import { getApiV1BaseUrl } from './apiUrl';
import type { Pagination } from '@/types/pagination';

export interface VideoMetadataDto {
    format_name?: string;
    duration?: string;
    width?: number;
    height?: number;
    codec_name?: string;
}

export interface VideoFileDto {
    id: number;
    name: string;
    path: string;
    parent_path: string;
    format: string;
    size: number;
    created_at?: string;
    updated_at?: string;
    metadata?: VideoMetadataDto;
    duration_seconds?: number | null;
    width?: number | null;
    height?: number | null;
    video_codec?: string | null;
    starred?: boolean;
}

export interface VideoLibraryFolderDto {
    path: string;
    name: string;
    video_count: number;
    cover_file_id: number;
}

export interface VideoPlaylistItemDto {
    id: number;
    order_index: number;
    source_kind: 'auto' | 'manual';
    video: VideoFileDto;
    status: 'not_started' | 'in_progress' | 'completed';
    progress_pct: number;
    season?: number | null;
    episode?: number | null;
}

export interface VideoPlaylistDto {
    id: number;
    type: 'folder' | 'series' | 'movie' | 'custom';
    source_path: string;
    name: string;
    is_hidden: boolean;
    is_auto: boolean;
    group_mode: 'folder' | 'prefix' | 'single';
    classification: 'anime' | 'series' | 'movie' | 'personal' | 'clip' | 'program';
    item_count: number;
    cover_video_id: number | null;
    created_at: string;
    updated_at: string;
    last_played_at: string | null;
    items: VideoPlaylistItemDto[];
}

export interface VideoSeriesSeasonDto {
    season: number;
    episode_count: number;
    watched_count: number;
}

export type VideoSeriesResumeMode = 'continue' | 'start' | 'rewatch';

export interface VideoSeriesResumeDto {
    video_id: number;
    season: number | null;
    episode: number | null;
    position_seconds: number;
    mode: VideoSeriesResumeMode;
}

export interface VideoSeriesHeaderDto extends Omit<VideoPlaylistDto, 'items'> {
    seasons?: VideoSeriesSeasonDto[] | null;
    resume?: VideoSeriesResumeDto | null;
}

export interface VideoPlaybackStateDto {
    id: number;
    client_id: string;
    playlist_id: number | null;
    video_id: number | null;
    current_time: number;
    duration: number;
    is_paused: boolean;
    completed: boolean;
    last_update: string;
}

export interface VideoPlaybackSessionDto {
    playlist: VideoPlaylistDto;
    playback_state: VideoPlaybackStateDto;
}

export interface VideoCatalogItemDto {
    video: VideoFileDto;
    status: 'not_started' | 'in_progress' | 'completed';
    progress_pct: number;
}

export interface VideoContinueItemDto {
    video: VideoFileDto;
    position_seconds: number;
    duration_seconds: number;
    updated_at: string;
    playlist_id?: number | null;
    series_name?: string | null;
    season?: number | null;
    episode?: number | null;
}

export interface VideoCatalogSectionDto {
    key: 'continue' | 'series' | 'movies' | 'personal' | 'recent';
    title: string;
    items: VideoCatalogItemDto[];
}

export interface VideoHomeCatalogDto {
    sections: VideoCatalogSectionDto[];
}

export interface VideoPlaylistOfVideoDto {
    id: number;
    name: string;
    type: string;
}

export interface UpdateVideoPlaybackStateRequest {
    playlist_id?: number | null;
    video_id?: number | null;
    current_time?: number;
    duration?: number;
    is_paused?: boolean;
    completed?: boolean;
}

export type VideoSubtitleSource = 'external' | 'embedded';

export interface VideoAudioTrackDto {
    stream_index: number;
    language: string;
    title: string;
    codec: string;
    channels: number;
    is_default: boolean;
}

export interface VideoSubtitleDto {
    id: number;
    source?: VideoSubtitleSource;
    key?: string;
    stream_index?: number;
    label: string;
    language: string;
    format: 'srt' | 'vtt';
    is_forced: boolean;
    unavailable_reason?: string;
}

export interface ReorderVideoPlaylistItemRequest {
    video_id: number;
    order_index: number;
}

export const startVideoPlayback = async (
    videoId: number,
    playlistId?: number | null
): Promise<VideoPlaybackSessionDto> => {
    const response = await apiBase.post<VideoPlaybackSessionDto>('/video/playback/start', {
        video_id: videoId,
        playlist_id: playlistId ?? null,
    });
    return response.data;
};

export const getVideoPlaybackState = async (): Promise<VideoPlaybackSessionDto> => {
    const response = await apiBase.get<VideoPlaybackSessionDto>('/video/playback/state');
    return response.data;
};

export const updateVideoPlaybackState = async (
    state: UpdateVideoPlaybackStateRequest
): Promise<VideoPlaybackStateDto> => {
    const response = await apiBase.put<VideoPlaybackStateDto>('/video/playback/state', state);
    return response.data;
};

export const nextVideoPlayback = async (): Promise<VideoPlaybackSessionDto> => {
    const response = await apiBase.post<VideoPlaybackSessionDto>('/video/playback/next');
    return response.data;
};

export const previousVideoPlayback = async (): Promise<VideoPlaybackSessionDto> => {
    const response = await apiBase.post<VideoPlaybackSessionDto>('/video/playback/previous');
    return response.data;
};

export const getVideoHomeCatalog = async (limit = 24): Promise<VideoHomeCatalogDto> => {
    const response = await apiBase.get<VideoHomeCatalogDto>('/video/catalog/home', {
        params: { limit },
    });
    return response.data;
};

export const getVideoContinueWatching = async (limit = 24): Promise<VideoContinueItemDto[]> => {
    const response = await apiBase.get<VideoContinueItemDto[]>('/video/continue', {
        params: { limit },
    });
    return response.data;
};

export const setVideoWatched = async (videoId: number, watched: boolean): Promise<void> => {
    await apiBase.put(`/video/progress/${videoId}/watched`, { watched });
};

export type VideoManualClassification = 'series' | 'movie' | 'personal' | 'clip' | 'other';

export const videoManualClassifications: VideoManualClassification[] = [
    'series',
    'movie',
    'personal',
    'clip',
    'other',
];

export const setVideoPlaylistWatched = async (
    playlistId: number,
    watched: boolean,
    season?: number
): Promise<void> => {
    await apiBase.put(
        `/video/playlists/${playlistId}/watched`,
        season === undefined ? { watched } : { watched, season }
    );
};

export const setVideoClassification = async (
    fileId: number,
    classification: VideoManualClassification | null
): Promise<void> => {
    await apiBase.put(`/video/library/files/${fileId}/classification`, { classification });
};

export const setVideoEpisode = async (
    fileId: number,
    season: number | null,
    episode: number | null
): Promise<void> => {
    await apiBase.put(`/video/library/files/${fileId}/episode`, { season, episode });
};

export const getVideoPlaylists = async (includeHidden = false): Promise<VideoPlaylistDto[]> => {
    const response = await apiBase.get<VideoPlaylistDto[]>('/video/playlists/', {
        params: { include_hidden: includeHidden },
    });
    return response.data;
};

export type VideoPlaylistSection = 'series' | 'movies' | 'personal' | 'clips' | 'folders';

export const getVideoPlaylistsBySection = async (
    section: VideoPlaylistSection,
    page: number,
    pageSize: number
): Promise<Pagination<VideoPlaylistDto>> => {
    const response = await apiBase.get<Pagination<VideoPlaylistDto>>(
        `/video/playlists/section/${section}`,
        { params: { page, page_size: pageSize } }
    );
    return response.data;
};

export const searchVideoPlaylists = async (
    query: string,
    page: number,
    pageSize: number
): Promise<Pagination<VideoPlaylistDto>> => {
    const response = await apiBase.get<Pagination<VideoPlaylistDto>>('/video/playlists/search', {
        params: { q: query, page, page_size: pageSize },
    });
    return response.data;
};

export const getHiddenVideoPlaylists = async (
    page: number,
    pageSize: number
): Promise<Pagination<VideoPlaylistDto>> => {
    const response = await apiBase.get<Pagination<VideoPlaylistDto>>('/video/playlists/hidden', {
        params: { page, page_size: pageSize },
    });
    return response.data;
};

export const getVideoPlaylistsByVideo = async (
    videoId: number
): Promise<VideoPlaylistOfVideoDto[]> => {
    const response = await apiBase.get<VideoPlaylistOfVideoDto[]>(
        `/video/playlists/by-video/${videoId}`
    );
    return response.data;
};

export const getVideoPlaylistById = async (playlistId: number): Promise<VideoPlaylistDto> => {
    const response = await apiBase.get<VideoPlaylistDto>(`/video/playlists/${playlistId}`);
    return response.data;
};

export const getVideoSeriesHeader = async (playlistId: number): Promise<VideoSeriesHeaderDto> => {
    const response = await apiBase.get<VideoSeriesHeaderDto>(`/video/playlists/${playlistId}`, {
        params: { include_items: false },
    });
    return response.data;
};

export const getVideoPlaylistItemsPage = async (
    playlistId: number,
    page: number,
    pageSize: number,
    season?: number
): Promise<Pagination<VideoPlaylistItemDto>> => {
    const response = await apiBase.get<Pagination<VideoPlaylistItemDto>>(
        `/video/playlists/${playlistId}/items`,
        {
            params:
                season === undefined
                    ? { page, page_size: pageSize }
                    : { page, page_size: pageSize, season },
        }
    );
    return response.data;
};

export const setVideoPlaylistHidden = async (
    playlistId: number,
    hidden: boolean
): Promise<void> => {
    await apiBase.put(`/video/playlists/${playlistId}/hidden`, { hidden });
};

export const addVideoToPlaylist = async (playlistId: number, videoId: number): Promise<void> => {
    await apiBase.post(`/video/playlists/${playlistId}/videos`, {
        video_id: videoId,
    });
};

export const removeVideoFromPlaylist = async (
    playlistId: number,
    videoId: number
): Promise<void> => {
    await apiBase.delete(`/video/playlists/${playlistId}/videos/${videoId}`);
};

export const reorderVideoPlaylist = async (
    playlistId: number,
    items: ReorderVideoPlaylistItemRequest[]
): Promise<void> => {
    await apiBase.put(`/video/playlists/${playlistId}/reorder`, { items });
};

export const updateVideoPlaylistName = async (playlistId: number, name: string): Promise<void> => {
    await apiBase.put(`/video/playlists/${playlistId}`, { name });
};

export const createVideoPlaylist = async (
    name: string,
    videoId?: number
): Promise<VideoPlaylistDto> => {
    const response = await apiBase.post<VideoPlaylistDto>('/video/playlists', {
        name,
        ...(videoId === undefined ? {} : { video_id: videoId }),
    });
    return response.data;
};

export const deleteVideoPlaylist = async (playlistId: number): Promise<void> => {
    await apiBase.delete(`/video/playlists/${playlistId}`);
};

export type VideoLibrarySortKey = 'recent' | 'name' | 'size' | 'duration';
export type VideoLibrarySortOrder = 'asc' | 'desc';
export type VideoLibrarySort = { key: VideoLibrarySortKey; order: VideoLibrarySortOrder };

export type VideoLibraryResolution = 'sd' | 'hd' | 'fhd' | 'uhd';
export type VideoLibraryDuration = 'short' | 'medium' | 'long';
export type VideoLibraryFilters = {
    formats: string[];
    resolution?: VideoLibraryResolution;
    duration?: VideoLibraryDuration;
};

export const getVideoLibraryFiles = async (
    page: number,
    pageSize: number,
    searchQuery = '',
    sort?: VideoLibrarySort,
    filters?: VideoLibraryFilters
): Promise<Pagination<VideoFileDto>> => {
    const response = await apiBase.get<Pagination<VideoFileDto>>('/video/library/files', {
        params: {
            page,
            page_size: pageSize,
            query: searchQuery,
            sort: sort?.key,
            order: sort?.order,
            format: filters?.formats.length ? filters.formats.join(',') : undefined,
            resolution: filters?.resolution,
            duration: filters?.duration,
        },
    });
    return response.data;
};

export const getVideoLibraryFolders = async (
    parentPath: string,
    page: number,
    pageSize: number
): Promise<Pagination<VideoLibraryFolderDto>> => {
    const response = await apiBase.get<Pagination<VideoLibraryFolderDto>>(
        '/video/library/folders',
        {
            params: {
                parent: parentPath === '' ? undefined : parentPath,
                page,
                page_size: pageSize,
            },
        }
    );
    return response.data;
};

export const getVideoLibraryFolderVideos = async (
    folderPath: string,
    page: number,
    pageSize: number
): Promise<Pagination<VideoFileDto>> => {
    const response = await apiBase.get<Pagination<VideoFileDto>>('/video/library/folders/videos', {
        params: { path: folderPath, page, page_size: pageSize },
    });
    return response.data;
};

export type VideoMovieSort = 'name' | 'recent';

export const getVideoLibraryMovies = async (
    sort: VideoMovieSort,
    page: number,
    pageSize: number
): Promise<Pagination<VideoFileDto>> => {
    const response = await apiBase.get<Pagination<VideoFileDto>>('/video/library/movies', {
        params: { sort, page, page_size: pageSize },
    });
    return response.data;
};

const defaultPosterWidth = 400;
const defaultPosterHeight = 600;

export const getVideoPlaylistPosterUrl = (
    playlistId: number,
    width = defaultPosterWidth,
    height = defaultPosterHeight
): string =>
    `${getApiV1BaseUrl()}/video/playlists/${playlistId}/poster?width=${width}&height=${height}`;

export const getVideoMoviePosterUrl = (
    videoId: number,
    width = defaultPosterWidth,
    height = defaultPosterHeight
): string => `${getApiV1BaseUrl()}/video/movies/${videoId}/poster?width=${width}&height=${height}`;

const defaultCoverWidth = 640;
const defaultCoverHeight = 360;

export const getVideoThumbnailUrl = (
    videoId: number,
    width = defaultCoverWidth,
    height = defaultCoverHeight
): string =>
    `${getApiV1BaseUrl()}/files/video-thumbnail/${videoId}?width=${width}&height=${height}`;

export const getVideoPreviewUrl = (
    videoId: number,
    width = defaultCoverWidth,
    height = defaultCoverHeight
): string => `${getApiV1BaseUrl()}/files/video-preview/${videoId}?width=${width}&height=${height}`;

export const getVideoSubtitles = async (videoFileId: number): Promise<VideoSubtitleDto[]> => {
    const response = await apiBase.get<VideoSubtitleDto[]>(`/video/subtitles/${videoFileId}`);
    const subtitles = response.data;
    if (!Array.isArray(subtitles)) {
        return subtitles;
    }
    return subtitles.filter((subtitle) => !subtitle.unavailable_reason);
};

export const getVideoAudioTracks = async (videoFileId: number): Promise<VideoAudioTrackDto[]> => {
    const response = await apiBase.get<{ items?: VideoAudioTrackDto[] }>(
        `/video/metadata/${videoFileId}/audio-tracks`
    );
    const audioTracks = response.data?.items;
    return Array.isArray(audioTracks) ? audioTracks : [];
};

export const getVideoRemuxStartSeconds = async (
    videoFileId: number,
    atSeconds: number
): Promise<number> => {
    const response = await apiBase.get<{ start_seconds: number }>(
        `/video/stream/${videoFileId}/remux/start`,
        { params: { at: atSeconds } }
    );
    return response.data.start_seconds;
};

export const isEmbeddedSubtitle = (subtitle: VideoSubtitleDto): boolean =>
    subtitle.source === 'embedded';

export const getVideoSubtitleKey = (subtitle: VideoSubtitleDto): string =>
    isEmbeddedSubtitle(subtitle) && subtitle.key ? subtitle.key : `external:${subtitle.id}`;

export const getVideoSubtitleVttUrl = (subtitle: VideoSubtitleDto, videoId: number): string => {
    if (isEmbeddedSubtitle(subtitle)) {
        return `${getApiV1BaseUrl()}/video/subtitles/${videoId}/embedded/${subtitle.stream_index}/vtt`;
    }
    return `${getApiV1BaseUrl()}/video/subtitles/${subtitle.id}/vtt`;
};
