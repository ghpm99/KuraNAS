import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import BackupRunNowAction from './BackupRunNowAction';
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

const renderAction = (isRunInProgress = false) => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const invalidateQueries = jest.spyOn(client, 'invalidateQueries');
    render(
        <QueryClientProvider client={client}>
            <SnackbarProvider>
                <BackupRunNowAction isRunInProgress={isRunInProgress} />
                <input aria-label="form-field" />
            </SnackbarProvider>
        </QueryClientProvider>
    );
    return { invalidateQueries };
};

describe('components/settings/BackupRunNowAction', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('renders without any backend response', () => {
        renderAction();

        expect(screen.getByRole('button', { name: 'SETTINGS_BACKUP_RUN_NOW' })).toBeEnabled();
    });

    it('posts /backup/run without a body, confirms and refetches the status', async () => {
        mockedApi.post.mockResolvedValue({ data: { job_id: 5 } });
        const { invalidateQueries } = renderAction();

        fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_BACKUP_RUN_NOW' }));

        expect(await screen.findByText('SETTINGS_BACKUP_RUN_NOW_QUEUED')).toBeInTheDocument();
        expect(mockedApi.post).toHaveBeenCalledTimes(1);
        expect(mockedApi.post).toHaveBeenCalledWith('/backup/run');
        expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: ['backup-status'] });
    });

    it('shows the server message exactly as it came on 409', async () => {
        mockedApi.post.mockRejectedValue({
            response: { status: 409, data: { error: 'Um backup já está na fila.' } },
        });
        renderAction();

        fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_BACKUP_RUN_NOW' }));

        expect(await screen.findByText('Um backup já está na fila.')).toBeInTheDocument();
    });

    it('shows the failure key when there is no response', async () => {
        mockedApi.post.mockRejectedValue(new Error('Network Error'));
        renderAction();

        fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_BACKUP_RUN_NOW' }));

        expect(await screen.findByText('SETTINGS_BACKUP_RUN_NOW_ERROR')).toBeInTheDocument();
    });

    it('disables only the button while sending, keeping other fields editable', async () => {
        let resolvePost: (value: unknown) => void = () => undefined;
        mockedApi.post.mockReturnValue(new Promise((resolve) => (resolvePost = resolve)));
        renderAction();

        fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_BACKUP_RUN_NOW' }));

        await waitFor(() =>
            expect(screen.getByRole('button', { name: 'SETTINGS_BACKUP_RUN_NOW' })).toBeDisabled()
        );
        expect(screen.getByLabelText('form-field')).toBeEnabled();
        resolvePost({ data: { job_id: 1 } });
        await waitFor(() =>
            expect(screen.getByRole('button', { name: 'SETTINGS_BACKUP_RUN_NOW' })).toBeEnabled()
        );
    });

    it('is disabled while a run is queued or running', () => {
        renderAction(true);

        expect(screen.getByRole('button', { name: 'SETTINGS_BACKUP_RUN_NOW' })).toBeDisabled();
    });
});
