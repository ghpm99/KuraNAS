import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { MemoryRouter } from 'react-router-dom';
import SettingsProvider from '@/components/providers/settingsProvider';
import { apiBase } from '@/service';
import SettingsScreen from './SettingsScreen';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), put: jest.fn() },
}));

jest.mock('./AccessControlSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./AIProvidersSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./ImageClassificationBackfill', () => ({ __esModule: true, default: () => null }));
jest.mock('./AutoShutdownSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./BackupSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./EmailSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./LibrarySettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./StorageRootsSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./TieringSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./VacuumSettingsSection', () => ({ __esModule: true, default: () => null }));
jest.mock('./YtDlpSettingsSection', () => ({ __esModule: true, default: () => null }));

const mockedApi = apiBase as unknown as { get: jest.Mock; put: jest.Mock };

const serverSettings = {
    indexing: {
        workers_enabled: true,
        scan_on_startup: true,
        extract_metadata: true,
        generate_previews: true,
        index_document_text: true,
        scan_interval_hours: 24,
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

const renderScreen = () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={queryClient}>
            <SnackbarProvider>
                <SettingsProvider>
                    <MemoryRouter>
                        <SettingsScreen />
                    </MemoryRouter>
                </SettingsProvider>
            </SnackbarProvider>
        </QueryClientProvider>
    );
};

const findEnabledIntervalField = async () => {
    const intervalField = await screen.findByLabelText('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS');
    await waitFor(() => expect(intervalField).toBeEnabled());
    return intervalField;
};

describe('components/settings indexing preferences (seam)', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockedApi.put.mockImplementation(async (_url: string, payload: unknown) => ({
            data: { ...serverSettings, ...(payload as object) },
        }));
    });

    it('shows the load error without controls or save when the server is unreachable and recovers on retry', async () => {
        mockedApi.get.mockRejectedValue(new Error('offline'));

        renderScreen();

        expect((await screen.findAllByText('SETTINGS_LOAD_ERROR')).length).toBeGreaterThan(0);
        expect(screen.queryByLabelText('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS')).toBeNull();

        mockedApi.get.mockResolvedValue({ data: serverSettings });
        fireEvent.click(screen.getAllByText('SETTINGS_SECTION_RETRY')[0]!);

        expect(await findEnabledIntervalField()).toHaveValue(24);
        expect(screen.queryAllByText('SETTINGS_LOAD_ERROR')).toHaveLength(0);
    });

    it('resolves keys missing from a partial server payload to the defaults', async () => {
        mockedApi.get.mockResolvedValue({
            data: {
                ...serverSettings,
                indexing: { workers_enabled: true, extract_metadata: false },
            },
        });

        renderScreen();

        expect(await findEnabledIntervalField()).toHaveValue(24);
        expect(
            screen.getByRole('switch', { name: 'SETTINGS_INDEXING_EXTRACT_METADATA' })
        ).not.toBeChecked();
        expect(
            screen.getByRole('switch', { name: 'SETTINGS_INDEXING_INDEX_DOCUMENT_TEXT' })
        ).toBeChecked();
    });

    it('does not show the scan on startup preference', async () => {
        mockedApi.get.mockResolvedValue({ data: serverSettings });

        renderScreen();
        await findEnabledIntervalField();

        expect(screen.queryByText('SETTINGS_INDEXING_SCAN_ON_STARTUP')).not.toBeInTheDocument();
    });

    it('toggling a preference saves on change and sends only the indexing group', async () => {
        mockedApi.get.mockResolvedValue({ data: serverSettings });

        renderScreen();
        await findEnabledIntervalField();

        fireEvent.click(screen.getByRole('switch', { name: 'SETTINGS_INDEXING_EXTRACT_METADATA' }));

        expect(await screen.findByText('SETTINGS_SAVE_STATUS_SAVED')).toBeInTheDocument();
        expect(mockedApi.put).toHaveBeenCalledTimes(1);
        expect(mockedApi.put).toHaveBeenCalledWith('/configuration/settings', {
            indexing: {
                scan_on_startup: true,
                extract_metadata: false,
                generate_previews: true,
                index_document_text: true,
                scan_interval_hours: 24,
            },
        });
    });

    it('typing the interval saves it once on blur', async () => {
        mockedApi.get.mockResolvedValue({ data: serverSettings });

        renderScreen();
        const intervalField = await findEnabledIntervalField();

        fireEvent.change(intervalField, { target: { value: '72' } });
        fireEvent.blur(intervalField);

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
        expect(mockedApi.put).toHaveBeenCalledWith('/configuration/settings', {
            indexing: expect.objectContaining({ scan_interval_hours: 72 }),
        });
    });

    it.each(['0', '169', ''])('does not save when the interval is %p', async (typedHours) => {
        mockedApi.get.mockResolvedValue({ data: serverSettings });

        renderScreen();
        const intervalField = await findEnabledIntervalField();

        fireEvent.change(intervalField, { target: { value: typedHours } });
        fireEvent.blur(intervalField);

        expect(
            screen.getByText('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS_INVALID')
        ).toBeInTheDocument();
        expect(mockedApi.put).not.toHaveBeenCalled();
    });

    it('reverts the interval and shows the server message next to the field when it is refused', async () => {
        mockedApi.get.mockResolvedValue({ data: serverSettings });
        mockedApi.put.mockRejectedValue({
            response: {
                data: {
                    error: 'Intervalo da varredura fora da faixa',
                    field: 'indexing.scan_interval_hours',
                },
            },
        });

        renderScreen();
        const intervalField = await findEnabledIntervalField();

        fireEvent.change(intervalField, { target: { value: '100' } });
        fireEvent.blur(intervalField);

        expect(await screen.findByText('Intervalo da varredura fora da faixa')).toBeInTheDocument();
        expect(intervalField).toHaveValue(24);
    });
});
