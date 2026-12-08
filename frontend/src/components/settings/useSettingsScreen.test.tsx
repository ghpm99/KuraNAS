import { renderHook } from '@testing-library/react';
import useSettingsScreen from './useSettingsScreen';

const mockSaveSettings = jest.fn();

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, params?: Record<string, string>) => {
            const map: Record<string, string> = {
                'SETTINGS_LANGUAGE_OPTION_en-US': 'English',
                'SETTINGS_LANGUAGE_OPTION_pt-BR': 'Portuguese',
                SETTINGS_APPEARANCE_ACCENT_VIOLET: 'Violet',
                SETTINGS_APPEARANCE_ACCENT_CYAN: 'Cyan',
                SETTINGS_APPEARANCE_ACCENT_ROSE: 'Rose',
                SETTINGS_PLAYERS_SLIDESHOW_OPTION: `${params?.seconds ?? ''} seconds`,
                SETTINGS_SAVE_ERROR: 'Failed',
            };
            return map[key] ?? key;
        },
    }),
}));

const mockRefresh = jest.fn();
const mockSettingsState = { hasError: false, hasLoadedSettings: true };

jest.mock('@/components/providers/settingsProvider/settingsContext', () => ({
    useSettings: () => ({
        settings: {
            indexing: {
                workers_enabled: true,
                scan_on_startup: true,
                extract_metadata: true,
                generate_previews: true,
            },
            captures: {
                save_path: '/srv/capturas',
                default_path: '/srv/capturas',
                storage_roots: ['/data'],
            },
            ai: {
                image_classification: true,
            },
            players: {
                remember_music_queue: true,
                remember_video_progress: true,
                autoplay_next_video: true,
                image_slideshow_seconds: 4,
            },
            appearance: { accent_color: 'violet', reduce_motion: false },
            language: { current: 'en-US', available: ['en-US', 'pt-BR'] },
        },
        isLoading: false,
        isSaving: false,
        hasError: mockSettingsState.hasError,
        loadError: null,
        hasLoadedSettings: mockSettingsState.hasLoadedSettings,
        refresh: mockRefresh,
        saveSettings: mockSaveSettings,
    }),
}));

describe('components/settings/useSettingsScreen', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('exposes the stored values of every auto-saved group', () => {
        const { result } = renderHook(() => useSettingsScreen());

        expect(result.current.languageOptions).toHaveLength(2);
        expect(result.current.values.language.current).toBe('en-US');
        expect(result.current.values.captures.save_path).toBe('/srv/capturas');
    });

    it('computes accent options from constant values', () => {
        const { result } = renderHook(() => useSettingsScreen());

        expect(result.current.accentOptions).toEqual([
            { value: 'violet', label: 'Violet' },
            { value: 'cyan', label: 'Cyan' },
            { value: 'rose', label: 'Rose' },
        ]);
    });

    it('computes theme mode options from constant values', () => {
        const { result } = renderHook(() => useSettingsScreen());

        expect(result.current.themeModeOptions).toEqual([
            { value: 'dark', label: 'SETTINGS_APPEARANCE_THEME_DARK' },
            { value: 'light', label: 'SETTINGS_APPEARANCE_THEME_LIGHT' },
            { value: 'system', label: 'SETTINGS_APPEARANCE_THEME_SYSTEM' },
        ]);
    });

    it('computes slideshow options from constant values', () => {
        const { result } = renderHook(() => useSettingsScreen());

        expect(result.current.slideshowOptions).toEqual([
            { value: 4, label: '4 seconds' },
            { value: 8, label: '8 seconds' },
            { value: 12, label: '12 seconds' },
            { value: 20, label: '20 seconds' },
        ]);
    });

    it('exposes settings and loading states from provider', () => {
        const { result } = renderHook(() => useSettingsScreen());

        expect(result.current.settings.indexing.workers_enabled).toBe(true);
        expect(result.current.isLoading).toBe(false);
        expect(result.current.isSettingsUnavailable).toBe(false);
    });

    it('marks settings unavailable only when loading failed and nothing was ever loaded', () => {
        mockSettingsState.hasError = true;
        mockSettingsState.hasLoadedSettings = false;
        const { result, rerender } = renderHook(() => useSettingsScreen());

        expect(result.current.isSettingsUnavailable).toBe(true);

        mockSettingsState.hasLoadedSettings = true;
        rerender();

        expect(result.current.isSettingsUnavailable).toBe(false);
        mockSettingsState.hasError = false;
    });

    it('retryLoad refreshes the settings provider', () => {
        const { result } = renderHook(() => useSettingsScreen());

        result.current.retryLoad();

        expect(mockRefresh).toHaveBeenCalledTimes(1);
    });
});
