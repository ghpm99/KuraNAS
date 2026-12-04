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
        post: jest.fn(),
    },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; post: jest.Mock };

const mockServer = (runStatus: string) => {
    mockedApi.get.mockImplementation((url: string) => {
        switch (url) {
            case '/backup/settings':
                return Promise.resolve({
                    data: {
                        enabled: false,
                        destination_path: '/mnt/backup',
                        retention_days: 30,
                        interval_hours: 24,
                    },
                });
            case '/backup/status':
                return Promise.resolve({
                    data: {
                        enabled: false,
                        has_run: true,
                        status: runStatus,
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
};

const renderSection = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
        <QueryClientProvider client={client}>
            <SnackbarProvider>
                <MemoryRouter>
                    <BackupSettingsSection />
                </MemoryRouter>
            </SnackbarProvider>
        </QueryClientProvider>
    );
};

describe('components/settings/BackupSettingsSection run now (seam)', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('clicking Run now issues POST /backup/run without a body even with backup disabled', async () => {
        mockServer('completed');
        mockedApi.post.mockResolvedValue({ data: { job_id: 9 } });
        renderSection();

        const runNowButton = await screen.findByRole('button', { name: 'SETTINGS_BACKUP_RUN_NOW' });
        await waitFor(() => expect(runNowButton).toBeEnabled());
        const statusCallsBefore = mockedApi.get.mock.calls.filter(
            ([url]) => url === '/backup/status'
        ).length;
        fireEvent.click(runNowButton);

        expect(await screen.findByText('SETTINGS_BACKUP_RUN_NOW_QUEUED')).toBeInTheDocument();
        expect(mockedApi.post).toHaveBeenCalledWith('/backup/run');
        await waitFor(() =>
            expect(
                mockedApi.get.mock.calls.filter(([url]) => url === '/backup/status').length
            ).toBeGreaterThan(statusCallsBefore)
        );
    });

    it.each(['queued', 'running'])('disables Run now while the status is %s', async (runStatus) => {
        mockServer(runStatus);
        renderSection();

        await screen.findByText(/SETTINGS_BACKUP_LAST_RUN/);
        expect(screen.getByRole('button', { name: 'SETTINGS_BACKUP_RUN_NOW' })).toBeDisabled();
    });
});
