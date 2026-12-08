import useI18n from '@/components/i18n/provider/i18nContext';
import { useSettings } from '@/components/providers/settingsProvider/settingsContext';
import { useCallback, useMemo } from 'react';
import useSettingsAutoSave from './useSettingsAutoSave';

const accentOptionValues = ['violet', 'cyan', 'rose'] as const;
const themeModeOptionValues = ['dark', 'light', 'system'] as const;
const slideshowOptionValues = [4, 8, 12, 20] as const;

const useSettingsScreen = () => {
    const { t } = useI18n();
    const { settings, isLoading, hasError, loadError, hasLoadedSettings, refresh, saveSettings } =
        useSettings();
    const isSettingsUnavailable = hasError && !hasLoadedSettings;
    const retryLoad = useCallback(() => {
        void refresh();
    }, [refresh]);
    const autoSave = useSettingsAutoSave({
        settings,
        saveSettings,
        fallbackErrorMessage: t('SETTINGS_SAVE_ERROR'),
    });

    const languageOptions = useMemo(
        () =>
            settings.language.available.map((locale) => ({
                value: locale,
                label: t(`SETTINGS_LANGUAGE_OPTION_${locale}`),
            })),
        [settings.language.available, t]
    );

    const accentOptions = useMemo(
        () =>
            accentOptionValues.map((value) => ({
                value,
                label: t(`SETTINGS_APPEARANCE_ACCENT_${value.toUpperCase()}`),
            })),
        [t]
    );

    const themeModeOptions = useMemo(
        () =>
            themeModeOptionValues.map((value) => ({
                value,
                label: t(`SETTINGS_APPEARANCE_THEME_${value.toUpperCase()}`),
            })),
        [t]
    );

    const slideshowOptions = useMemo(
        () =>
            slideshowOptionValues.map((value) => ({
                value,
                label: t('SETTINGS_PLAYERS_SLIDESHOW_OPTION', {
                    seconds: String(value),
                }),
            })),
        [t]
    );

    return {
        t,
        settings,
        isLoading,
        isSettingsUnavailable,
        loadError,
        retryLoad,
        languageOptions,
        accentOptions,
        themeModeOptions,
        slideshowOptions,
        ...autoSave,
    };
};

export default useSettingsScreen;
