import { isActivityInProgress } from './isActivityInProgress';

const endedValue = { HasValue: true, Value: '2026-01-01T01:00:00Z' };
const emptyValue = { HasValue: false, Value: '' };

describe('activityDiary/ActivityList/isActivityInProgress', () => {
    it('is in progress when ended_at is null', () => {
        expect(isActivityInProgress({ ended_at: null, end_time: emptyValue })).toBe(true);
    });

    it('is finished when ended_at has a value', () => {
        expect(
            isActivityInProgress({ ended_at: '2026-01-01T01:00:00Z', end_time: endedValue })
        ).toBe(false);
    });

    it('is finished when ended_at is absent but end_time has a value', () => {
        const activity = { end_time: endedValue } as Parameters<typeof isActivityInProgress>[0];
        expect(isActivityInProgress(activity)).toBe(false);
    });

    it('is in progress when ended_at is absent and end_time has no value', () => {
        const activity = { end_time: emptyValue } as Parameters<typeof isActivityInProgress>[0];
        expect(isActivityInProgress(activity)).toBe(true);
    });

    it('is in progress when both ended_at and end_time are absent', () => {
        expect(isActivityInProgress({} as Parameters<typeof isActivityInProgress>[0])).toBe(true);
    });
});
