import {
    fromLocalDateTimeInputValue,
    resolveEditedInstant,
    toLocalDateTimeInputValue,
} from './localDateTimeInput';

describe('components/activityDiary/ActivityEditDialog/localDateTimeInput', () => {
    it('round-trips an instant at minute precision', () => {
        const originalInstant = '2026-06-01T10:30:00.000Z';

        const inputValue = toLocalDateTimeInputValue(originalInstant);

        expect(inputValue).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/);
        expect(fromLocalDateTimeInputValue(inputValue)).toBe(originalInstant);
    });

    it('formats the value in the browser local time', () => {
        const localInstant = new Date(2026, 11, 3, 9, 5);

        expect(toLocalDateTimeInputValue(localInstant.toISOString())).toBe('2026-12-03T09:05');
    });

    it('converts a local input value to the matching ISO instant', () => {
        expect(fromLocalDateTimeInputValue('2026-12-03T09:05')).toBe(
            new Date(2026, 11, 3, 9, 5).toISOString()
        );
    });

    it('returns empty text for empty, null or invalid timestamps', () => {
        expect(toLocalDateTimeInputValue('')).toBe('');
        expect(toLocalDateTimeInputValue(null)).toBe('');
        expect(toLocalDateTimeInputValue('not-a-date')).toBe('');
    });

    it('returns undefined for empty or invalid input values', () => {
        expect(fromLocalDateTimeInputValue('')).toBeUndefined();
        expect(fromLocalDateTimeInputValue('garbage')).toBeUndefined();
    });

    it('keeps the original instant, with seconds and milliseconds, when the field was not touched', () => {
        const originalStart = '2026-12-03T12:15:20.123Z';

        expect(resolveEditedInstant(toLocalDateTimeInputValue(originalStart), originalStart)).toBe(
            originalStart
        );
    });

    it('converts a changed field and a field without original value', () => {
        expect(resolveEditedInstant('2026-12-03T09:00', '2026-12-03T12:15:20.123Z')).toBe(
            new Date('2026-12-03T09:00').toISOString()
        );
        expect(resolveEditedInstant('2026-12-03T09:00', null)).toBe(
            new Date('2026-12-03T09:00').toISOString()
        );
        expect(resolveEditedInstant('', null)).toBeUndefined();
    });
});
