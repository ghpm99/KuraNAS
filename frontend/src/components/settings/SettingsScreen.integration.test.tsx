import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import SettingsProvider from '@/components/providers/settingsProvider';
import { apiBase } from '@/service';
import SettingsScreen from './SettingsScreen';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), put: jest.fn() },
}));

jest.mock('./AccessControlSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./WebDAVSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./AIProvidersSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./ImageClassificationBackfill', () => ({ __esModule: true, default: () => null }));
jest.mock('./AutoShutdownSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./SystemMonitorSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./BackupSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./EmailSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./LibrarySettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./WatchFoldersSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./StorageRootsSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./TieringSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./TrashSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./AboutSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./UpdateSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./YtDlpSettingsSection', () => ({ __esModule: true, default: () => null }));

const mockedApi = apiBase as unknown as { get: jest.Mock; put: jest.Mock };

const serverSettings = {
    indexing: {
        workers_enabled: true,
        scan_on_startup: true,
        extract_metadata: true,
        generate_previews: true,
    },
    captures: { save_path: '/data/Capturas', default_path: '/data/Capturas', storage_roots: [] },
    ai: { image_classification: true },
    players: {
        remember_music_queue: true,
        remember_video_progress: true,
        autoplay_next_video: true,
        image_slideshow_seconds: 4,
    },
    appearance: { accent_color: 'violet', reduce_motion: false, theme_mode: 'dark' },
    language: { current: 'en-US', available: ['en-US'] },
};

const waitForEnabledThemeSelect = async () => {
    const themeSelect = await screen.findByLabelText('SETTINGS_APPEARANCE_THEME');
    await waitFor(() => expect(themeSelect).not.toHaveAttribute('aria-disabled', 'true'));
    return themeSelect;
};

const renderScreen = () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={queryClient}>
            <SettingsProvider>
                <MemoryRouter>
                    <SettingsScreen />
                </MemoryRouter>
            </SettingsProvider>
        </QueryClientProvider>
    );
};

describe('components/settings/SettingsScreen theme control (seam)', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockedApi.put.mockImplementation(async (_url: string, payload: unknown) => ({
            data: { ...serverSettings, ...(payload as object) },
        }));
    });

    it('renders the appearance section without any backend response', async () => {
        mockedApi.get.mockRejectedValue(new Error('offline'));

        renderScreen();

        expect(
            await screen.findByRole('heading', { name: 'SETTINGS_SECTION_APPEARANCE' })
        ).toBeInTheDocument();
        expect(screen.getByLabelText('SETTINGS_APPEARANCE_THEME')).toBeInTheDocument();
    });

    it('choosing a different theme issues PUT /configuration/settings with only the appearance group', async () => {
        mockedApi.get.mockResolvedValue({ data: serverSettings });

        renderScreen();

        const themeSelect = await waitForEnabledThemeSelect();
        expect(themeSelect).toHaveTextContent('SETTINGS_APPEARANCE_THEME_DARK');
        fireEvent.mouseDown(themeSelect);
        fireEvent.click(screen.getByRole('option', { name: 'SETTINGS_APPEARANCE_THEME_LIGHT' }));

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
        expect(mockedApi.put).toHaveBeenCalledWith('/configuration/settings', {
            appearance: { accent_color: 'violet', reduce_motion: false, theme_mode: 'light' },
        });
    });

    it('toggling a switch saves on change, sends only that group and confirms it as saved', async () => {
        let storedSettings = serverSettings;
        mockedApi.get.mockImplementation(async () => ({ data: storedSettings }));
        mockedApi.put.mockImplementation(async (_url: string, payload: unknown) => {
            storedSettings = { ...storedSettings, ...(payload as object) };
            return { data: storedSettings };
        });

        renderScreen();
        const reduceMotionSwitch = await screen.findByRole('switch', {
            name: 'SETTINGS_APPEARANCE_REDUCE_MOTION',
        });
        await waitFor(() => expect(reduceMotionSwitch).toBeEnabled());
        fireEvent.click(reduceMotionSwitch);

        expect(await screen.findByText('SETTINGS_SAVE_STATUS_SAVED')).toBeInTheDocument();
        expect(mockedApi.put).toHaveBeenCalledTimes(1);
        expect(mockedApi.put).toHaveBeenCalledWith('/configuration/settings', {
            appearance: { accent_color: 'violet', reduce_motion: true, theme_mode: 'dark' },
        });
        expect(reduceMotionSwitch).toBeChecked();
        expect(screen.queryByRole('button', { name: 'SETTINGS_SAVE' })).toBeNull();
    });

    it('toggling a player switch issues PUT /configuration/settings with only the players group', async () => {
        mockedApi.get.mockResolvedValue({ data: serverSettings });

        renderScreen();
        const rememberQueueSwitch = await screen.findByRole('switch', {
            name: 'SETTINGS_PLAYERS_REMEMBER_MUSIC_QUEUE',
        });
        await waitFor(() => expect(rememberQueueSwitch).toBeEnabled());
        fireEvent.click(rememberQueueSwitch);

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
        expect(mockedApi.put).toHaveBeenCalledWith('/configuration/settings', {
            players: {
                remember_music_queue: false,
                remember_video_progress: true,
                autoplay_next_video: true,
                image_slideshow_seconds: 4,
            },
        });
    });

    it('choosing a slideshow interval issues PUT /configuration/settings with only the players group', async () => {
        mockedApi.get.mockResolvedValue({ data: serverSettings });

        renderScreen();
        const slideshowSelect = await screen.findByLabelText('SETTINGS_PLAYERS_SLIDESHOW_INTERVAL');
        await waitFor(() => expect(slideshowSelect).not.toHaveAttribute('aria-disabled', 'true'));
        fireEvent.mouseDown(slideshowSelect);
        const slideshowOptions = screen.getAllByRole('option');
        fireEvent.click(slideshowOptions.slice(-1)[0] as HTMLElement);

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
        const [url, payload] = mockedApi.put.mock.calls[0];
        expect(url).toBe('/configuration/settings');
        expect(Object.keys(payload)).toEqual(['players']);
        expect(payload.players.image_slideshow_seconds).not.toBe(4);
        expect(payload.players.remember_music_queue).toBe(true);
    });

    it('choosing a language issues PUT /configuration/settings with only the language group', async () => {
        mockedApi.get.mockResolvedValue({
            data: { ...serverSettings, language: { current: 'en-US', available: ['en-US', 'pt-BR'] } },
        });

        renderScreen();
        const languageSelect = await screen.findByLabelText('LANGUAGE');
        await waitFor(() => expect(languageSelect).not.toHaveAttribute('aria-disabled', 'true'));
        fireEvent.mouseDown(languageSelect);
        fireEvent.click(screen.getByRole('option', { name: 'SETTINGS_LANGUAGE_OPTION_pt-BR' }));

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
        expect(mockedApi.put).toHaveBeenCalledWith('/configuration/settings', {
            language: { current: 'pt-BR' },
        });
    });

    it('a refused switch reverts to the stored value and shows the server message', async () => {
        mockedApi.get.mockResolvedValue({ data: serverSettings });
        mockedApi.put.mockRejectedValue({
            response: {
                data: { error: 'Recusado pelo servidor', field: 'players.autoplay_next_video' },
            },
        });

        renderScreen();
        const autoplaySwitch = await screen.findByRole('switch', {
            name: 'SETTINGS_PLAYERS_AUTOPLAY_NEXT_VIDEO',
        });
        await waitFor(() => expect(autoplaySwitch).toBeEnabled());
        fireEvent.click(autoplaySwitch);

        expect(await screen.findByText('Recusado pelo servidor')).toBeInTheDocument();
        expect(autoplaySwitch).toBeChecked();
        expect(screen.queryByText('SETTINGS_SAVE_STATUS_SAVED')).toBeNull();
    });

    it('renders the screen with a partial payload', async () => {
        mockedApi.get.mockResolvedValue({ data: { appearance: { theme_mode: 'light' } } });

        renderScreen();

        expect(await screen.findByLabelText('SETTINGS_APPEARANCE_ACCENT')).toBeInTheDocument();
        expect(
            screen.getByRole('switch', { name: 'SETTINGS_APPEARANCE_REDUCE_MOTION' })
        ).not.toBeChecked();
    });

    it('offers dark, light and system', async () => {
        mockedApi.get.mockResolvedValue({ data: serverSettings });

        renderScreen();

        fireEvent.mouseDown(await waitForEnabledThemeSelect());

        expect(screen.getAllByRole('option').map((option) => option.textContent)).toEqual(
            expect.arrayContaining([
                'SETTINGS_APPEARANCE_THEME_DARK',
                'SETTINGS_APPEARANCE_THEME_LIGHT',
                'SETTINGS_APPEARANCE_THEME_SYSTEM',
            ])
        );
    });
});
