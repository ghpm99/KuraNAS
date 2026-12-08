import { getProgressPercent } from './homeProgress';

describe('components/home/homeProgress', () => {
    it('computes the percentage from time and duration', () => {
        expect(getProgressPercent(45, 90)).toBe(50);
    });

    it('clamps invalid and overflow progress values', () => {
        expect(getProgressPercent(Number.NaN, 120)).toBe(0);
        expect(getProgressPercent(300, 100)).toBe(100);
        expect(getProgressPercent(0, 0, 135)).toBe(100);
        expect(getProgressPercent(0, 0, -20)).toBe(0);
    });
});
