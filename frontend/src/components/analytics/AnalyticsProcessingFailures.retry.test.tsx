import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { MemoryRouter } from 'react-router-dom';
import I18nProvider from '@/components/i18n/provider';
import { apiBase } from '@/service';
import { buildServerPage } from '@/shared/test/buildServerPage';
import type { ProcessingFailure } from '@/types/analytics';
import AnalyticsProcessingFailures from './AnalyticsProcessingFailures';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn(), post: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;
const mockedPost = apiBase.post as jest.Mock;

const failure: ProcessingFailure = {
    file_id: 1,
    path: '/a.bin',
    name: 'a.bin',
    stage: 'metadata',
    error: 'erro',
    failed_at: '2026-01-01T10:00:00Z',
};

const renderBlock = (entry = '/analytics/library') => {
    const queryClient = new QueryClient({
        defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });
    const invalidateQueries = jest.spyOn(queryClient, 'invalidateQueries');
    render(
        <QueryClientProvider client={queryClient}>
            <I18nProvider>
                <SnackbarProvider>
                    <MemoryRouter initialEntries={[entry]}>
                        <AnalyticsProcessingFailures />
                    </MemoryRouter>
                </SnackbarProvider>
            </I18nProvider>
        </QueryClientProvider>
    );
    return { invalidateQueries };
};

const openConfirmation = async () => {
    await screen.findByText('a.bin');
    fireEvent.click(screen.getByRole('button', { name: 'ANALYTICS_FAILURES_RETRY_ACTION' }));
    return screen.findByRole('dialog');
};

const clickConfirmInDialog = (dialog: HTMLElement) =>
    fireEvent.click(
        within(dialog).getByRole('button', { name: 'ANALYTICS_FAILURES_RETRY_ACTION' })
    );

const confirmInDialog = async () => clickConfirmInDialog(await openConfirmation());

describe('AnalyticsProcessingFailures retry action', () => {
    beforeEach(() => {
        mockedGet.mockReset();
        mockedPost.mockReset();
        mockedGet.mockResolvedValue({
            data: buildServerPage([failure], { page: 1, pageSize: 50, hasNext: false }),
        });
    });

    it('posts an empty body when no stage filter is active', async () => {
        mockedPost.mockResolvedValue({ data: { job_id: 5 } });
        renderBlock();

        await confirmInDialog();

        await waitFor(() =>
            expect(mockedPost).toHaveBeenCalledWith('/analytics/processing/retry-failed', {})
        );
    });

    it('posts the active stage and says the retry is limited to it', async () => {
        mockedPost.mockResolvedValue({ data: { job_id: 5 } });
        renderBlock('/analytics/library?stage=metadata');

        const dialog = await openConfirmation();
        expect(dialog).toHaveTextContent('ANALYTICS_FAILURES_RETRY_CONFIRM_STAGE');
        clickConfirmInDialog(dialog);

        await waitFor(() =>
            expect(mockedPost).toHaveBeenCalledWith('/analytics/processing/retry-failed', {
                stage: 'metadata',
            })
        );
    });

    it('sends nothing when the confirmation is cancelled', async () => {
        renderBlock();

        await openConfirmation();
        fireEvent.click(screen.getByRole('button', { name: 'ACTION_CANCEL' }));

        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
        expect(mockedPost).not.toHaveBeenCalled();
    });

    it('shows the queued message and refreshes failures and library after a 202', async () => {
        mockedPost.mockResolvedValue({ data: { job_id: 5 } });
        const { invalidateQueries } = renderBlock();

        await confirmInDialog();

        expect(await screen.findByText('ANALYTICS_FAILURES_RETRY_QUEUED')).toBeInTheDocument();
        expect(invalidateQueries).toHaveBeenCalledWith({
            queryKey: ['analytics', 'processing-failures'],
        });
        expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: ['analytics', 'library'] });
    });

    it('shows the info message when there is nothing to reprocess', async () => {
        mockedPost.mockResolvedValue({ data: { job_id: null } });
        renderBlock();

        await confirmInDialog();

        expect(await screen.findByText('ANALYTICS_FAILURES_RETRY_NOTHING')).toBeInTheDocument();
    });

    it('shows the server message on error and keeps the button enabled', async () => {
        mockedPost.mockRejectedValue({ response: { data: { error: 'fila indisponível' } } });
        renderBlock();

        await confirmInDialog();

        expect(await screen.findByText('fila indisponível')).toBeInTheDocument();
        expect(
            screen.getByRole('button', { name: 'ANALYTICS_FAILURES_RETRY_ACTION' })
        ).toBeEnabled();
    });
});
