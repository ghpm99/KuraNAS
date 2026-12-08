import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import BackupSettingsSection from './BackupSettingsSection';
import { apiBase } from '@/service';

jest.mock('@/service', () => ({
    apiBase: {
        get: jest.fn(),
        put: jest.fn(),
    },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; put: jest.Mock };

const serverSettings = {
    enabled: true,
    destination_path: '/mnt/backup',
    retention_days: 30,
    interval_hours: 24,
};

const renderSection = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <SnackbarProvider>
                <MemoryRouter>
                    <BackupSettingsSection />
                </MemoryRouter>
            </SnackbarProvider>
        </QueryClientProvider>
    );
};

describe('components/settings/BackupSettingsSection (seam)', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockedApi.get.mockImplementation((url: string) => {
            switch (url) {
                case '/backup/settings':
                    return Promise.resolve({ data: serverSettings });
                case '/backup/status':
                    return Promise.resolve({
                        data: {
                            enabled: true,
                            has_run: true,
                            status: 'completed',
                            job_id: 7,
                            last_error: '',
                        },
                    });
                case '/backup/pending':
                    return Promise.resolve({ data: { pending_files: 3 } });
                default:
                    return Promise.reject(new Error(`unexpected GET ${url}`));
            }
        });
        mockedApi.put.mockResolvedValue({ data: serverSettings });
    });

    it('changing the switch issues one PUT /backup/settings with the whole object', async () => {
        renderSection();

        const enabledSwitch = await screen.findByRole('switch');
        fireEvent.click(enabledSwitch);

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
        expect(mockedApi.put).toHaveBeenCalledWith('/backup/settings', {
            enabled: false,
            destination_path: '/mnt/backup',
            retention_days: 30,
            interval_hours: 24,
        });
        expect(await screen.findByText('SETTINGS_SAVE_STATUS_SAVED')).toBeInTheDocument();
    });

    it('blurring the destination issues PUT /backup/settings with the edited payload', async () => {
        renderSection();

        const destination = await screen.findByRole('textbox');
        await waitFor(() => expect((destination as HTMLInputElement).value).toBe('/mnt/backup'));

        fireEvent.change(destination, { target: { value: '/mnt/cold' } });
        fireEvent.blur(destination);

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
        expect(mockedApi.put).toHaveBeenCalledWith('/backup/settings', {
            enabled: true,
            destination_path: '/mnt/cold',
            retention_days: 30,
            interval_hours: 24,
        });
    });
});
