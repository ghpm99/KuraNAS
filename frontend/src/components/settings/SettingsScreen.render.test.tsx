import { screen, waitFor } from '@testing-library/react';
import SettingsProvider from '@/components/providers/settingsProvider';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import SettingsScreen from './SettingsScreen';

const renderScreen = () =>
    renderWithoutBackend(
        <SettingsProvider>
            <SettingsScreen />
        </SettingsProvider>
    );

const answerOnlySettings = (settingsPayload: object) =>
    jest.spyOn(apiBase, 'get').mockImplementation(async (url: string) => {
        if (url === '/configuration/settings') return { data: settingsPayload };
        throw new Error('offline');
    });

describe('SettingsScreen without mocks', () => {
    afterEach(() => {
        jest.restoreAllMocks();
    });

    it('mounts against an absent backend and keeps the appearance, language and players groups', async () => {
        renderScreen();

        expect(await screen.findByText('SETTINGS_PAGE_TITLE')).toBeInTheDocument();
        expect(screen.getByRole('heading', { name: 'SETTINGS_SECTION_APPEARANCE' })).toBeInTheDocument();
        expect(screen.getByRole('heading', { name: 'SETTINGS_SECTION_LANGUAGE' })).toBeInTheDocument();
        expect(screen.getByRole('heading', { name: 'SETTINGS_SECTION_PLAYERS' })).toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });

    it('survives an empty settings payload with every group missing', async () => {
        const getSpy = answerOnlySettings({});

        renderScreen();

        await waitFor(() => expect(getSpy).toHaveBeenCalledWith('/configuration/settings'));
        expect(await screen.findByRole('heading', { name: 'SETTINGS_SECTION_PLAYERS' })).toBeInTheDocument();
        expect(screen.getByRole('heading', { name: 'SETTINGS_SECTION_APPEARANCE' })).toBeInTheDocument();
        expect(screen.getByRole('heading', { name: 'SETTINGS_SECTION_LANGUAGE' })).toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });

    it('survives a payload carrying only the players group', async () => {
        answerOnlySettings({ players: { remember_music_queue: true } });

        renderScreen();

        expect(await screen.findByRole('heading', { name: 'SETTINGS_SECTION_APPEARANCE' })).toBeInTheDocument();
        expect(screen.getByRole('heading', { name: 'SETTINGS_SECTION_LANGUAGE' })).toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });

    it('survives every endpoint answering an empty object instead of its expected shape', async () => {
        const getSpy = jest.spyOn(apiBase, 'get').mockResolvedValue({ data: {} });

        renderScreen();

        await waitFor(() => expect(getSpy).toHaveBeenCalledWith('/libraries'));
        expect(await screen.findByRole('heading', { name: 'SETTINGS_SECTION_PLAYERS' })).toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });
});
