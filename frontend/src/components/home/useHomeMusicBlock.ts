import { useOptionalGlobalMusic } from '@/features/music/providers/GlobalMusicProvider';
import { queueEntryToTrack } from '@/features/music/components/musicQueueTracks';
import { getRecentlyPlayedTracks } from '@/service/music';
import { getPlayerQueue, getPlayerState } from '@/service/playerState';
import type { IMusicData, MusicPlayedTrack, PlayerQueue } from '@/types/music';
import { getTrackDurationSeconds } from '@/utils/music';
import { useQuery } from '@tanstack/react-query';
import { isAxiosError } from 'axios';
import { useMemo } from 'react';
import { buildHomeQueryFailure } from './homeQueryFailure';
import { getProgressPercent } from './homeProgress';
import { homeContentQueryFreshness } from './homeContentQueryFreshness';

const recentPlaysLimit = 6;
const httpStatusNotFound = 404;
const emptyPlayerQueue: PlayerQueue = { items: [], current_index: 0 };

const getPlayerQueueOrEmptyWhenUnsaved = async (): Promise<PlayerQueue> => {
    try {
        return await getPlayerQueue();
    } catch (error) {
        if (isAxiosError(error) && error.response?.status === httpStatusNotFound) {
            return emptyPlayerQueue;
        }
        throw error;
    }
};

export type HomeMusicResume = {
    track: IMusicData;
    progressSeconds: number;
    durationSeconds: number;
    progressPercent: number;
    queueCount: number;
    isPlaying: boolean;
};

const useHomeMusicBlock = () => {
    const globalMusic = useOptionalGlobalMusic();
    const currentTrack = globalMusic?.currentTrack;
    const liveQueueLength = globalMusic?.queue.length ?? 0;
    const liveCurrentTime = globalMusic?.currentTime ?? 0;
    const liveDuration = globalMusic?.duration ?? 0;
    const isLivePlaying = globalMusic?.isPlaying ?? false;

    const playerStateQuery = useQuery({
        queryKey: ['home', 'music-player-state'],
        queryFn: () => getPlayerState(),
        ...homeContentQueryFreshness,
        retry: false,
    });
    const playerQueueQuery = useQuery({
        queryKey: ['home', 'music-player-queue'],
        queryFn: getPlayerQueueOrEmptyWhenUnsaved,
        ...homeContentQueryFreshness,
        retry: false,
    });

    const savedTrack = useMemo(() => {
        const savedEntry = playerQueueQuery.data?.items?.[playerQueueQuery.data.current_index];
        return savedEntry ? queueEntryToTrack(savedEntry) : null;
    }, [playerQueueQuery.data]);

    const activeTrack = currentTrack ?? savedTrack;
    const activeTrackDurationSeconds = getTrackDurationSeconds(activeTrack?.metadata);
    const savedPositionSeconds = playerStateQuery.data?.current_position ?? 0;
    const savedQueueLength = playerQueueQuery.data?.items?.length ?? 0;

    const resume = useMemo<HomeMusicResume | null>(() => {
        if (!activeTrack) {
            return null;
        }

        const progressSeconds = currentTrack ? liveCurrentTime : savedPositionSeconds;
        const durationSeconds = currentTrack
            ? Math.max(liveDuration, activeTrackDurationSeconds)
            : activeTrackDurationSeconds;

        return {
            track: activeTrack,
            progressSeconds,
            durationSeconds,
            progressPercent: getProgressPercent(progressSeconds, durationSeconds),
            queueCount: liveQueueLength || savedQueueLength,
            isPlaying: currentTrack ? isLivePlaying : false,
        };
    }, [
        activeTrack,
        activeTrackDurationSeconds,
        currentTrack,
        isLivePlaying,
        liveCurrentTime,
        liveDuration,
        liveQueueLength,
        savedPositionSeconds,
        savedQueueLength,
    ]);

    const isQueueEmpty = playerQueueQuery.isSuccess && !resume;
    const recentPlaysQuery = useQuery({
        queryKey: ['home', 'music-recent-plays'],
        queryFn: () => getRecentlyPlayedTracks(1, recentPlaysLimit),
        enabled: isQueueEmpty,
        ...homeContentQueryFreshness,
        retry: false,
    });
    const recentTracks = useMemo<IMusicData[]>(
        () =>
            (recentPlaysQuery.data?.items ?? [])
                .filter((playedTrack: MusicPlayedTrack) => Boolean(playedTrack?.track))
                .map((playedTrack: MusicPlayedTrack) => playedTrack.track),
        [recentPlaysQuery.data]
    );
    const playRecentTrack = (index: number) => globalMusic?.replaceQueue(recentTracks, index);
    const togglePlayback = globalMusic && currentTrack ? globalMusic.togglePlayPause : null;

    const queueFailure = buildHomeQueryFailure(playerQueueQuery);
    const positionFailure = buildHomeQueryFailure(playerStateQuery);
    const isUsingSavedQueue = !currentTrack;

    return {
        resume,
        isLoading:
            (isUsingSavedQueue && playerQueueQuery.isLoading) ||
            (isQueueEmpty && recentPlaysQuery.isLoading),
        blockFailure: resume ? null : (queueFailure ?? buildHomeQueryFailure(recentPlaysQuery)),
        recentTracks,
        canPlayRecentTracks: Boolean(globalMusic),
        playRecentTrack,
        togglePlayback,
        positionFailure: resume && isUsingSavedQueue ? positionFailure : null,
    };
};

export default useHomeMusicBlock;
