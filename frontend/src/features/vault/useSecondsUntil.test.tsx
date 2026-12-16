import { act, renderHook } from '@testing-library/react';
import useSecondsUntil from './useSecondsUntil';

describe('useSecondsUntil', () => {
    beforeEach(() => {
        jest.useFakeTimers();
        jest.setSystemTime(new Date('2026-12-16T12:00:00Z'));
    });

    afterEach(() => {
        jest.useRealTimers();
    });

    it('returns zero without a target or with an invalid one', () => {
        expect(renderHook(() => useSecondsUntil(undefined)).result.current).toBe(0);
        expect(renderHook(() => useSecondsUntil('not-a-date')).result.current).toBe(0);
    });

    it('counts down every second and stops at zero', () => {
        const { result } = renderHook(() => useSecondsUntil('2026-12-16T12:00:03Z'));

        expect(result.current).toBe(3);
        act(() => {
            jest.advanceTimersByTime(2000);
        });
        expect(result.current).toBe(1);
        act(() => {
            jest.advanceTimersByTime(5000);
        });
        expect(result.current).toBe(0);
    });
});
