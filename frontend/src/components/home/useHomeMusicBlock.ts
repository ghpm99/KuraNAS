import { useOptionalGlobalMusic } from '@/features/music/providers/GlobalMusicProvider';
import { queueEntryToTrack } from '@/features/music/components/musicQueueTracks';
import { getPlayerQueue, getPlayerState } from '@/service/playerState';
import type { IMusicData } from '@/types/music';
import { getTrackDurationSeconds } from '@/utils/music';
import { useQuery } from '@tanstack/react-query';
import { useMemo } from 'react';
import { buildHomeQueryFailure } from './homeQueryFailure';
import { getProgressPercent } from './homeProgress';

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
        retry: false,
    });
    const playerQueueQuery = useQuery({
        queryKey: ['home', 'music-player-queue'],
        queryFn: () => getPlayerQueue(),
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

    const queueFailure = buildHomeQueryFailure(playerQueueQuery);
    const positionFailure = buildHomeQueryFailure(playerStateQuery);
    const isUsingSavedQueue = !currentTrack;

    return {
        resume,
        isLoading: isUsingSavedQueue && playerQueueQuery.isLoading,
        blockFailure: resume ? null : queueFailure,
        positionFailure: resume && isUsingSavedQueue ? positionFailure : null,
    };
};

export default useHomeMusicBlock;
