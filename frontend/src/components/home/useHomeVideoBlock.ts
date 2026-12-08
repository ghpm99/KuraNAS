import { getVideoContinueWatching, getVideoPlaybackState } from '@/service/videoPlayback';
import type { VideoCatalogItemDto, VideoFileDto } from '@/service/videoPlayback';
import { useQuery } from '@tanstack/react-query';
import { useMemo } from 'react';
import { buildHomeQueryFailure } from './homeQueryFailure';
import type { HomeQueryFailure } from './homeQueryFailure';
import { getProgressPercent } from './homeProgress';

const videoHomeLimit = 12;
const homeContinueVideosLimit = 4;
const notFoundStatus = 404;

export type HomeVideoResume = {
    video: VideoFileDto;
    progressSeconds: number;
    durationSeconds: number;
    progressPercent: number;
    playlistId: number | null;
};

const fetchSavedVideoSession = async () => {
    try {
        return await getVideoPlaybackState();
    } catch (error) {
        const status = (error as { response?: { status?: number } } | null)?.response?.status;
        if (status === notFoundStatus) {
            return null;
        }
        throw error;
    }
};

const useHomeVideoBlock = () => {
    const continueQuery = useQuery({
        queryKey: ['home', 'video-continue-watching'],
        queryFn: () => getVideoContinueWatching(videoHomeLimit),
        retry: false,
    });
    const playbackQuery = useQuery({
        queryKey: ['home', 'video-playback-state'],
        queryFn: fetchSavedVideoSession,
        retry: false,
    });

    const continueItems = useMemo<VideoCatalogItemDto[]>(
        () =>
            (continueQuery.data ?? []).slice(0, homeContinueVideosLimit).map((item) => ({
                video: item.video,
                status: 'in_progress',
                progress_pct: getProgressPercent(item.position_seconds, item.duration_seconds),
            })),
        [continueQuery.data]
    );

    const resume = useMemo<HomeVideoResume | null>(() => {
        const session = playbackQuery.data;
        const videoId = session?.playback_state.video_id;
        if (!session || !videoId) {
            return null;
        }

        const activeItem = session.playlist.items.find((item) => item.video.id === videoId);
        if (!activeItem) {
            return null;
        }

        return {
            video: activeItem.video,
            progressSeconds: session.playback_state.current_time,
            durationSeconds: session.playback_state.duration,
            progressPercent: getProgressPercent(
                session.playback_state.current_time,
                session.playback_state.duration
            ),
            playlistId: session.playback_state.playlist_id,
        };
    }, [playbackQuery.data]);

    const continueFailure = buildHomeQueryFailure(continueQuery);
    const resumeFailure = buildHomeQueryFailure(playbackQuery);
    const blockFailure: HomeQueryFailure | null =
        continueFailure && resumeFailure
            ? {
                  message: continueFailure.message,
                  retry: () => {
                      continueFailure.retry();
                      resumeFailure.retry();
                  },
              }
            : null;

    return {
        continueItems,
        resume,
        isLoading: continueQuery.isLoading && playbackQuery.isLoading,
        isContinueLoading: continueQuery.isLoading,
        isResumeLoading: playbackQuery.isLoading,
        continueFailure,
        resumeFailure,
        blockFailure,
    };
};

export default useHomeVideoBlock;
