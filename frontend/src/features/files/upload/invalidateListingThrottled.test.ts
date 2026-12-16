import { QueryClient, type Query } from '@tanstack/react-query';
import { createThrottledListingInvalidation } from './invalidateListingThrottled';

describe('createThrottledListingInvalidation', () => {
    beforeEach(() => jest.useFakeTimers());
    afterEach(() => jest.useRealTimers());

    it('collapses a burst of requests into one invalidation of the listing queries', () => {
        const queryClient = new QueryClient();
        const invalidateSpy = jest.spyOn(queryClient, 'invalidateQueries').mockResolvedValue();
        const throttled = createThrottledListingInvalidation(queryClient, 1000);

        throttled.request();
        throttled.request();
        throttled.request();
        expect(invalidateSpy).not.toHaveBeenCalled();

        jest.advanceTimersByTime(1000);

        const filters = invalidateSpy.mock.calls.map(([callFilters]) => callFilters);
        expect(filters).toEqual([
            { queryKey: ['files'] },
            { queryKey: ['files-path'] },
            { queryKey: ['filesRecent'] },
            { queryKey: ['documents'] },
            { queryKey: ['home'] },
            { queryKey: ['images'] },
            { queryKey: ['video'] },
            { queryKey: ['videos'] },
            { predicate: expect.any(Function) },
        ]);
        const musicPredicate = filters.find((callFilters) => callFilters?.predicate)!.predicate!;
        expect(musicPredicate({ queryKey: ['music-albums', 1] } as unknown as Query)).toBe(true);
        expect(musicPredicate({ queryKey: ['playlists'] } as unknown as Query)).toBe(true);
        expect(musicPredicate({ queryKey: ['files'] } as unknown as Query)).toBe(false);

        throttled.request();
        jest.advanceTimersByTime(1000);
        expect(invalidateSpy).toHaveBeenCalledTimes(18);
    });

    it('cancel drops a pending invalidation', () => {
        const queryClient = new QueryClient();
        const invalidateSpy = jest.spyOn(queryClient, 'invalidateQueries').mockResolvedValue();
        const throttled = createThrottledListingInvalidation(queryClient, 1000);

        throttled.cancel();
        throttled.request();
        throttled.cancel();
        jest.advanceTimersByTime(2000);

        expect(invalidateSpy).not.toHaveBeenCalled();
    });
});
