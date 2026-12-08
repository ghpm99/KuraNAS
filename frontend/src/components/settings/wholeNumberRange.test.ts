import { inputTextFromNumber, isWholeNumberInRange, numberFromInput } from './wholeNumberRange';
import {
    isIntervalHoursValid as isTieringIntervalHoursValid,
    isMinAgeDaysValid,
    isMinSizeMibValid,
} from './tieringSettingsRanges';
import {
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

    it('validates the tiering ranges', () => {
        expect(isMinAgeDaysValid(3650)).toBe(true);
        expect(isMinAgeDaysValid(3651)).toBe(false);
        expect(isMinSizeMibValid(1048576)).toBe(true);
        expect(isMinSizeMibValid(1048577)).toBe(false);
        expect(isTieringIntervalHoursValid(720)).toBe(true);
        expect(isTieringIntervalHoursValid(721)).toBe(false);
    });

    it('validates the backup ranges', () => {
        expect(isRetentionDaysValid(3650)).toBe(true);
        expect(isRetentionDaysValid(0)).toBe(false);
        expect(isBackupIntervalHoursValid(720)).toBe(true);
        expect(isBackupIntervalHoursValid(721)).toBe(false);
    });
});
