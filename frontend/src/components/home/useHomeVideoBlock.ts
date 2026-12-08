import { getVideoContinueWatching } from '@/service/videoPlayback';
import type { VideoContinueItemDto } from '@/service/videoPlayback';
import { useQuery } from '@tanstack/react-query';
import { useMemo } from 'react';
import { buildHomeQueryFailure } from './homeQueryFailure';
import { getProgressPercent } from './homeProgress';
import { homeContentQueryFreshness } from './homeContentQueryFreshness';

const homeContinueVideosLimit = 4;

export type HomeContinueVideo = {
    item: VideoContinueItemDto;
    progressPercent: number;
};

const useHomeVideoBlock = () => {
    const continueQuery = useQuery({
        queryKey: ['home', 'video-continue-watching'],
        queryFn: () => getVideoContinueWatching(homeContinueVideosLimit),
        ...homeContentQueryFreshness,
        retry: false,
    });

    const continueVideos = useMemo<HomeContinueVideo[]>(
        () =>
            (continueQuery.data ?? [])
                .filter((item) => Boolean(item?.video))
                .slice(0, homeContinueVideosLimit)
                .map((item) => ({
                    item,
                    progressPercent: getProgressPercent(
                        item.position_seconds,
                        item.duration_seconds
                    ),
                })),
        [continueQuery.data]
    );

    return {
        continueVideos,
        isLoading: continueQuery.isLoading,
        failure: buildHomeQueryFailure(continueQuery),
    };
};

export default useHomeVideoBlock;
