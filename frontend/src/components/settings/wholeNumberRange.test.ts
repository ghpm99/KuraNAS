import { inputTextFromNumber, isWholeNumberInRange, numberFromInput } from './wholeNumberRange';
import { withoutFieldError } from './withoutFieldError';
import {
    isIntervalHoursValid as isTieringIntervalHoursValid,
    isMinAgeDaysValid,
    isMinSizeMibValid,
    isTieringNumbersValid,
} from './tieringSettingsRanges';
import {
    isBackupNumbersValid,
    isIntervalHoursValid as isBackupIntervalHoursValid,
    isRetentionDaysValid,
} from './backupSettingsRanges';

describe('components/settings/wholeNumberRange', () => {
    it('accepts only whole numbers inside the inclusive range', () => {
        expect(isWholeNumberInRange(1, 1, 10)).toBe(true);
        expect(isWholeNumberInRange(10, 1, 10)).toBe(true);
        expect(isWholeNumberInRange(0, 1, 10)).toBe(false);
        expect(isWholeNumberInRange(11, 1, 10)).toBe(false);
        expect(isWholeNumberInRange(-3, 1, 10)).toBe(false);
        expect(isWholeNumberInRange(2.5, 1, 10)).toBe(false);
        expect(isWholeNumberInRange(Number.NaN, 1, 10)).toBe(false);
    });

    it('turns an empty input into NaN and back into an empty text', () => {
        expect(numberFromInput('')).toBeNaN();
        expect(numberFromInput('12')).toBe(12);
        expect(inputTextFromNumber(Number.NaN)).toBe('');
        expect(inputTextFromNumber(12)).toBe('12');
    });

    it('removes only the edited field error', () => {
        expect(withoutFieldError({ a: 'x', b: 'y' }, 'a')).toEqual({ b: 'y' });
    });

    it('validates the tiering ranges', () => {
        expect(isMinAgeDaysValid(3650)).toBe(true);
        expect(isMinAgeDaysValid(3651)).toBe(false);
        expect(isMinSizeMibValid(1048576)).toBe(true);
        expect(isMinSizeMibValid(1048577)).toBe(false);
        expect(isTieringIntervalHoursValid(720)).toBe(true);
        expect(isTieringIntervalHoursValid(721)).toBe(false);
        const settings = {
            enabled: true,
            cold_dir_path: '/c',
            min_age_days: 1,
            min_size_bytes: 1048576,
            interval_hours: 1,
        };
        expect(isTieringNumbersValid(settings)).toBe(true);
        expect(isTieringNumbersValid({ ...settings, min_size_bytes: 1.5 * 1048576 })).toBe(false);
        expect(isTieringNumbersValid({ ...settings, min_age_days: Number.NaN })).toBe(false);
    });

    it('validates the backup ranges', () => {
        expect(isRetentionDaysValid(3650)).toBe(true);
        expect(isRetentionDaysValid(0)).toBe(false);
        expect(isBackupIntervalHoursValid(720)).toBe(true);
        expect(isBackupIntervalHoursValid(721)).toBe(false);
        const settings = {
            enabled: true,
            destination_path: '/b',
            retention_days: 30,
            interval_hours: 24,
        };
        expect(isBackupNumbersValid(settings)).toBe(true);
        expect(isBackupNumbersValid({ ...settings, interval_hours: Number.NaN })).toBe(false);
    });
});
