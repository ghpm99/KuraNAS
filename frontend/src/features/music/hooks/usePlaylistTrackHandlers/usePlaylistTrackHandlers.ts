import { useFormatSize } from '@/shared/hooks/useFormatSize';
import { getMusicTitle, getMusicArtist, musicMetadata } from '@/utils/music';

export function usePlaylistTrackHandlers() {
    const formatSize = useFormatSize();
    return {
        getMusicArtist,
        getMusicTitle,
        musicMetadata: (music: Parameters<typeof musicMetadata>[0]) =>
            musicMetadata(music, formatSize),
    };
}
