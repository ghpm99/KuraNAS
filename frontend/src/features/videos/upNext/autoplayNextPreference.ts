export const autoplayNextPreferenceStorageKey = 'kuranas.videos.autoplayNext.v1';

export const loadStoredAutoplayNextPreference = (): boolean | null => {
    try {
        const storedPreference = window.localStorage.getItem(autoplayNextPreferenceStorageKey);
        if (storedPreference === null) {
            return null;
        }
        const parsedPreference: unknown = JSON.parse(storedPreference);
        return typeof parsedPreference === 'boolean' ? parsedPreference : null;
    } catch {
        return null;
    }
};

export const saveAutoplayNextPreference = (isAutoplayEnabled: boolean): void => {
    try {
        window.localStorage.setItem(
            autoplayNextPreferenceStorageKey,
            JSON.stringify(isAutoplayEnabled)
        );
    } catch {
        return;
    }
};
