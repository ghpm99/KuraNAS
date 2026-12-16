import { formatCountdown } from './formatCountdown';

describe('formatCountdown', () => {
    it('formats minutes and zero-padded seconds', () => {
        expect(formatCountdown(299)).toBe('4:59');
        expect(formatCountdown(65)).toBe('1:05');
    });

    it('never goes below zero', () => {
        expect(formatCountdown(-3)).toBe('0:00');
    });
});
