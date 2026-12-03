import {
    findActivityFormErrorKey,
    MAX_ACTIVITY_DESCRIPTION_LENGTH,
    MAX_ACTIVITY_NAME_LENGTH,
} from './activityFormValidation';

describe('activityFormValidation', () => {
    it('accepts accents, punctuation and a name exactly at the limit', () => {
        expect(findActivityFormErrorKey({ name: 'Revisão: código (v2)!' })).toBeUndefined();
        expect(findActivityFormErrorKey({ name: 'é'.repeat(MAX_ACTIVITY_NAME_LENGTH) })).toBeUndefined();
    });

    it('accepts a short name', () => {
        expect(findActivityFormErrorKey({ name: 'Go' })).toBeUndefined();
    });

    it('rejects a blank name', () => {
        expect(findActivityFormErrorKey({ name: '   ' })).toBe('ACTIVITY_NAME_EMPTY_ERROR');
    });

    it('rejects a name above the limit after trimming', () => {
        expect(findActivityFormErrorKey({ name: 'a'.repeat(MAX_ACTIVITY_NAME_LENGTH + 1) })).toBe(
            'ACTIVITY_NAME_MAX_ERROR'
        );
        expect(findActivityFormErrorKey({ name: `  ${'a'.repeat(MAX_ACTIVITY_NAME_LENGTH)}  ` })).toBeUndefined();
    });

    it('rejects a description above the limit', () => {
        expect(
            findActivityFormErrorKey({ name: 'ok', description: 'd'.repeat(MAX_ACTIVITY_DESCRIPTION_LENGTH + 1) })
        ).toBe('ACTIVITY_DESCRIPTION_MAX_ERROR');
    });
});
