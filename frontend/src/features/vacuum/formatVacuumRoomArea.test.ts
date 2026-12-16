import { formatVacuumRoomArea } from './formatVacuumRoomArea';

describe('formatVacuumRoomArea', () => {
    it('uses one decimal place and the decimal separator of the language tag', () => {
        expect(formatVacuumRoomArea(3.84, 'pt-BR')).toBe('3,8');
        expect(formatVacuumRoomArea(3.84, 'en-US')).toBe('3.8');
        expect(formatVacuumRoomArea(12, 'en-US')).toBe('12.0');
    });

    it('treats a missing or invalid area as zero', () => {
        expect(formatVacuumRoomArea(undefined, 'pt-BR')).toBe('0,0');
        expect(formatVacuumRoomArea(Number.NaN, 'pt-BR')).toBe('0,0');
        expect(formatVacuumRoomArea(-2, 'pt-BR')).toBe('0,0');
    });
});
