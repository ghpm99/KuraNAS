import { parseDiaryDayKey, shiftDiaryDay, toDiaryDayKey } from './diaryDay';

describe('diaryDay', () => {
    it('formats a local date as YYYY-MM-DD with zero padding', () => {
        expect(toDiaryDayKey(new Date(2026, 0, 5, 23, 59))).toBe('2026-01-05');
    });

    it('parses a day key back to local midnight', () => {
        const parsedDay = parseDiaryDayKey('2026-03-09');

        expect([parsedDay.getFullYear(), parsedDay.getMonth(), parsedDay.getDate()]).toEqual([
            2026, 2, 9,
        ]);
        expect(parsedDay.getHours()).toBe(0);
    });

    it('moves to the previous and next day', () => {
        expect(shiftDiaryDay('2026-06-15', -1)).toBe('2026-06-14');
        expect(shiftDiaryDay('2026-06-15', 1)).toBe('2026-06-16');
    });

    it('crosses month boundaries', () => {
        expect(shiftDiaryDay('2026-03-01', -1)).toBe('2026-02-28');
        expect(shiftDiaryDay('2026-01-31', 1)).toBe('2026-02-01');
    });

    it('crosses year boundaries', () => {
        expect(shiftDiaryDay('2026-01-01', -1)).toBe('2025-12-31');
        expect(shiftDiaryDay('2025-12-31', 1)).toBe('2026-01-01');
    });

    it('handles leap day', () => {
        expect(shiftDiaryDay('2028-03-01', -1)).toBe('2028-02-29');
    });
});
