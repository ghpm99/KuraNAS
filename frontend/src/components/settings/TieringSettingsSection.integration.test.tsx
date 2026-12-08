import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import TieringSettingsSection from './TieringSettingsSection';
import { apiBase } from '@/service';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), put: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; put: jest.Mock };

const serverSettings = {
    enabled: true,
    cold_dir_path: '/mnt/cold',
    min_age_days: 90,
    min_size_bytes: 1048576,
    interval_hours: 24,
};

const renderSection = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <SnackbarProvider>
                <MemoryRouter>
                    <TieringSettingsSection />
                </MemoryRouter>
            </SnackbarProvider>
        </QueryClientProvider>
    );
};

describe('components/settings/TieringSettingsSection (seam)', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockedApi.get.mockImplementation((url: string) => {
            switch (url) {
                case '/tiering/settings':
                    return Promise.resolve({ data: serverSettings });
                case '/tiering/status':
                    return Promise.resolve({
                        data: {
                            enabled: true,
                            has_run: true,
                            status: 'completed',
                            job_id: 7,
                            last_error: '',
                        },
                    });
                case '/tiering/usage':
                    return Promise.resolve({
                        data: { hot_files: 1, hot_bytes: 1, cold_files: 1, cold_bytes: 1 },
                    });
                default:
                    return Promise.reject(new Error(`unexpected GET ${url}`));
            }
        });
        mockedApi.put.mockResolvedValue({ data: serverSettings });
    });

    it('changing the switch issues one PUT /tiering/settings with the whole object', async () => {
        renderSection();

        const enabledSwitch = await screen.findByRole('switch');
        fireEvent.click(enabledSwitch);

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
        expect(mockedApi.put).toHaveBeenCalledWith('/tiering/settings', {
            enabled: false,
            cold_dir_path: '/mnt/cold',
            min_age_days: 90,
            min_size_bytes: 1048576,
            interval_hours: 24,
        });
        expect(await screen.findByText('SETTINGS_SAVE_STATUS_SAVED')).toBeInTheDocument();
    });

    it('blurring the cold directory issues PUT /tiering/settings with the edited payload', async () => {
        renderSection();

        const coldDir = await screen.findByRole('textbox');
        await waitFor(() => expect((coldDir as HTMLInputElement).value).toBe('/mnt/cold'));

        fireEvent.change(coldDir, { target: { value: '/mnt/frio' } });
        fireEvent.blur(coldDir);

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
        expect(mockedApi.put).toHaveBeenCalledWith('/tiering/settings', {
            enabled: true,
            cold_dir_path: '/mnt/frio',
            min_age_days: 90,
            min_size_bytes: 1048576,
            interval_hours: 24,
        });
    });

    it('sends the edited MiB size as bytes in the PUT body', async () => {
        renderSection();

        const minSize = (await screen.findByLabelText(
            'SETTINGS_TIERING_MIN_SIZE_MIB'
        )) as HTMLInputElement;
        fireEvent.change(minSize, { target: { value: '512' } });
        fireEvent.blur(minSize);

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
        expect(mockedApi.put).toHaveBeenCalledWith('/tiering/settings', {
            ...serverSettings,
            min_size_bytes: 512 * 1048576,
        });
    });
});
