import { act, renderHook } from '@testing-library/react';
import useMusicStateSync, { MUSIC_STATE_HEARTBEAT_MS } from './useMusicStateSync';
import { updatePlayerState } from '@/service/playerState';
import { flushPlayerState } from '@/service/playerStateFlush';
import {
    createPlaylistPlaybackContext,
    type MusicPlaybackContext,
} from '@/features/music/components/playbackContext';

jest.mock('@/service/playerState', () => ({
    updatePlayerState: jest.fn(),
}));

jest.mock('@/service/playerStateFlush', () => ({
    flushPlayerState: jest.fn(),
}));

describe('useMusicStateSync', () => {
    beforeEach(() => {
        jest.useFakeTimers();
        (updatePlayerState as jest.Mock).mockReset();
        (flushPlayerState as jest.Mock).mockReset();
        (updatePlayerState as jest.Mock).mockResolvedValue(undefined);
    });

    afterEach(() => {
        jest.useRealTimers();
    });

    const createDeps = (
        overrides?: Partial<{
            getCurrentTrackId: () => number | undefined;
            getCurrentTime: () => number;
            volume: number;
            shuffle: boolean;
            repeatMode: string;
            isPlaying: boolean;
            playbackContext: MusicPlaybackContext | undefined;
        }>
    ) => ({
        getCurrentTrackId: () => 1,
        getCurrentTime: () => 5,
        volume: 0.6,
        shuffle: true,
        repeatMode: 'all',
        isPlaying: false,
        playbackContext: createPlaylistPlaybackContext({ id: 12, name: 'test' }),
        ...overrides,
    });

    const runSync = () => {
        act(() => {
            jest.runOnlyPendingTimers();
        });
    };

    it('debounces and sends the latest override payload', () => {
        const { result } = renderHook(() => useMusicStateSync(createDeps()));

        act(() => {
            result.current.syncState();
            result.current.syncState({
                fileId: 5,
                position: 20,
                vol: 0.4,
                playlistId: 99,
            });
        });

        runSync();

        expect(updatePlayerState).toHaveBeenCalledTimes(1);
        expect(updatePlayerState).toHaveBeenCalledWith({
            current_file_id: 5,
            current_position: 20,
            volume: 0.4,
            playlist_id: 99,
            shuffle: true,
            repeat_mode: 'all',
            is_playing: false,
        });
    });

    it('sends nothing when no track is loaded and nothing was overridden', () => {
        const { result } = renderHook(() =>
            useMusicStateSync(createDeps({ getCurrentTrackId: () => undefined }))
        );

        act(() => {
            result.current.syncState();
        });
        runSync();

        expect(updatePlayerState).not.toHaveBeenCalled();
    });

    it('sends the state when a track is chosen even before one is loaded', () => {
        const { result } = renderHook(() =>
            useMusicStateSync(createDeps({ getCurrentTrackId: () => undefined }))
        );

        act(() => {
            result.current.syncState({ fileId: 9, position: 0 });
        });
        runSync();

        expect(updatePlayerState).toHaveBeenCalledTimes(1);
    });

    it('uses defaults when no overrides provided', () => {
        const { result } = renderHook(() => useMusicStateSync(createDeps()));

        act(() => {
            result.current.syncState();
        });

        runSync();

        expect(updatePlayerState).toHaveBeenCalledWith({
            current_file_id: 1,
            current_position: 5,
            volume: 0.6,
            playlist_id: 12,
            shuffle: true,
            repeat_mode: 'all',
            is_playing: false,
        });
    });

    it('flushes the current state on pagehide and cancels the pending debounce', () => {
        const { result } = renderHook(() => useMusicStateSync(createDeps()));
        act(() => {
            result.current.syncState();
        });

        act(() => {
            window.dispatchEvent(new Event('pagehide'));
        });
        runSync();

        expect(flushPlayerState).toHaveBeenCalledWith({
            current_file_id: 1,
            current_position: 5,
            volume: 0.6,
            playlist_id: 12,
            shuffle: true,
            repeat_mode: 'all',
            is_playing: false,
        });
        expect(updatePlayerState).not.toHaveBeenCalled();
    });

    it('does not flush on pagehide when nothing is loaded', () => {
        renderHook(() => useMusicStateSync(createDeps({ getCurrentTrackId: () => undefined })));

        act(() => {
            window.dispatchEvent(new Event('pagehide'));
        });

        expect(flushPlayerState).not.toHaveBeenCalled();
    });

    it('stops listening to pagehide after unmount', () => {
        const { unmount } = renderHook(() => useMusicStateSync(createDeps()));
        unmount();

        act(() => {
            window.dispatchEvent(new Event('pagehide'));
        });

        expect(flushPlayerState).not.toHaveBeenCalled();
    });

    describe('playback reporting', () => {
        it('flushes is_playing false on pagehide even while playing', () => {
            renderHook(() => useMusicStateSync(createDeps({ isPlaying: true })));

            act(() => {
                window.dispatchEvent(new Event('pagehide'));
            });

            expect(flushPlayerState).toHaveBeenCalledWith(
                expect.objectContaining({ is_playing: false })
            );
        });

        it('sends no heartbeat while paused', () => {
            renderHook(() => useMusicStateSync(createDeps({ isPlaying: false })));

            act(() => {
                jest.advanceTimersByTime(MUSIC_STATE_HEARTBEAT_MS * 3);
            });

            expect(updatePlayerState).not.toHaveBeenCalled();
        });

        it('syncs immediately when playback starts and then every heartbeat', () => {
            const { rerender } = renderHook(
                ({ isPlaying }) => useMusicStateSync(createDeps({ isPlaying })),
                { initialProps: { isPlaying: false } }
            );

            rerender({ isPlaying: true });
            expect(updatePlayerState).toHaveBeenCalledTimes(1);
            expect(updatePlayerState).toHaveBeenLastCalledWith(
                expect.objectContaining({ is_playing: true })
            );

            act(() => {
                jest.advanceTimersByTime(MUSIC_STATE_HEARTBEAT_MS);
            });
            expect(updatePlayerState).toHaveBeenCalledTimes(2);

            act(() => {
                jest.advanceTimersByTime(MUSIC_STATE_HEARTBEAT_MS);
            });
            expect(updatePlayerState).toHaveBeenCalledTimes(3);
        });

        it('syncs once on pause and stops the heartbeat', () => {
            const { rerender } = renderHook(
                ({ isPlaying }) => useMusicStateSync(createDeps({ isPlaying })),
                { initialProps: { isPlaying: true } }
            );

            rerender({ isPlaying: false });
            expect(updatePlayerState).toHaveBeenCalledTimes(1);
            expect(updatePlayerState).toHaveBeenLastCalledWith(
                expect.objectContaining({ is_playing: false })
            );

            act(() => {
                jest.advanceTimersByTime(MUSIC_STATE_HEARTBEAT_MS * 3);
            });
            expect(updatePlayerState).toHaveBeenCalledTimes(1);
        });

        it('stops the heartbeat on unmount', () => {
            const { unmount } = renderHook(() =>
                useMusicStateSync(createDeps({ isPlaying: true }))
            );

            unmount();
            act(() => {
                jest.advanceTimersByTime(MUSIC_STATE_HEARTBEAT_MS * 3);
            });

            expect(updatePlayerState).not.toHaveBeenCalled();
        });

        it('skips the heartbeat when no track is loaded', () => {
            renderHook(() =>
                useMusicStateSync(
                    createDeps({ isPlaying: true, getCurrentTrackId: () => undefined })
                )
            );

            act(() => {
                jest.advanceTimersByTime(MUSIC_STATE_HEARTBEAT_MS);
            });

            expect(updatePlayerState).not.toHaveBeenCalled();
        });
    });
});
