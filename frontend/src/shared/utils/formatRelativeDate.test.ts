import { formatRelativeDate } from './formatRelativeDate';

const now = new Date('2026-11-25T12:00:00Z');
const hoursBefore = (hours: number) => new Date(now.getTime() - hours * 3_600_000).toISOString();

describe('formatRelativeDate', () => {
    it('returns an empty string for absent or invalid timestamps', () => {
        expect(formatRelativeDate(undefined, 'en-US', now)).toBe('');
        expect(formatRelativeDate('not-a-date', 'en-US', now)).toBe('');
    });

    it('formats recent moments relatively', () => {
        expect(formatRelativeDate(now.toISOString(), 'en-US', now)).toBe('now');
        expect(formatRelativeDate(hoursBefore(0.5), 'en-US', now)).toBe('30 minutes ago');
        expect(formatRelativeDate(hoursBefore(3), 'en-US', now)).toBe('3 hours ago');
        expect(formatRelativeDate(hoursBefore(48), 'en-US', now)).toBe('2 days ago');
        expect(formatRelativeDate(hoursBefore(7 * 24), 'en-US', now)).toBe('7 days ago');
    });

    it('switches to the absolute date after seven days', () => {
        expect(formatRelativeDate(hoursBefore(8 * 24), 'en-US', now)).toBe('Nov 17, 2026');
    });

    it('follows the language tag it receives, not the document language', () => {
        document.documentElement.lang = 'en-US';
        expect(formatRelativeDate(hoursBefore(3), 'pt-BR', now)).toBe('há 3 horas');
        expect(formatRelativeDate(hoursBefore(3), 'en-US', now)).toBe('3 hours ago');
    });
});
