import {
    autoplayNextPreferenceStorageKey,
    loadStoredAutoplayNextPreference,
    saveAutoplayNextPreference,
} from './autoplayNextPreference';

describe('autoplayNextPreference', () => {
    beforeEach(() => {
        window.localStorage.clear();
        jest.restoreAllMocks();
    });

    it('returns null when nothing is stored', () => {
        expect(loadStoredAutoplayNextPreference()).toBeNull();
    });

    it('persists and reads back the stored value', () => {
        saveAutoplayNextPreference(false);

        expect(loadStoredAutoplayNextPreference()).toBe(false);
    });

    it('ignores stored values that are not booleans', () => {
        window.localStorage.setItem(autoplayNextPreferenceStorageKey, '"yes"');
        expect(loadStoredAutoplayNextPreference()).toBeNull();

        window.localStorage.setItem(autoplayNextPreferenceStorageKey, '{broken');
        expect(loadStoredAutoplayNextPreference()).toBeNull();
    });

    it('survives storage failures', () => {
        jest.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
            throw new Error('denied');
        });
        jest.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
            throw new Error('denied');
        });

        expect(loadStoredAutoplayNextPreference()).toBeNull();
        expect(() => saveAutoplayNextPreference(false)).not.toThrow();
    });
});
