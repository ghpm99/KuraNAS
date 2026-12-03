import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { MemoryRouter, useLocation } from 'react-router-dom';
import JobListItem from './JobListItem';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import type { Job } from '@/types/jobs';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), post: jest.fn() },
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; post: jest.Mock };

const buildJob = (overrides: Partial<Job> = {}): Job => ({
    id: 7,
    type: 'backup_run',
    type_label: 'Backup',
    priority: 'normal',
    target_label: 'Raiz principal',
    retryable: false,
    status: 'completed',
    progress: {
        total_steps: 4,
        completed_steps: 1,
        running_steps: 1,
        failed_steps: 0,
        skipped_steps: 0,
        canceled_steps: 0,
        progress: 40,
    },
    created_at: '2026-06-01T00:00:00Z',
    cancel_requested: false,
    result_target_type: null,
    result_target_id: null,
    ...overrides,
});

const LocationProbe = () => <span data-testid="pathname">{useLocation().pathname}</span>;

const renderItem = (job: Job) => {
    const queryClient = new QueryClient({
        defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });
    const invalidateQueries = jest.spyOn(queryClient, 'invalidateQueries');
    render(
        <QueryClientProvider client={queryClient}>
            <SnackbarProvider>
                <MemoryRouter>
                    <JobListItem job={job} />
                    <LocationProbe />
                </MemoryRouter>
            </SnackbarProvider>
        </QueryClientProvider>
    );
    return { invalidateQueries };
};

describe('components/jobs/JobListItem', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    afterEach(() => {
        jest.useRealTimers();
    });

    it('renders without a backend', () => {
        expect(() => renderWithoutBackend(<JobListItem job={buildJob()} />)).not.toThrow();
    });

    it('survives a job with an empty progress', () => {
        const incompleteJob = buildJob({ status: 'queued', progress: {} as Job['progress'] });
        expect(() => renderItem(incompleteJob)).not.toThrow();
        expect(screen.getByText('JOBS_STEPS_PROGRESS')).toBeInTheDocument();
    });

    it('shows progress bar and steps for a running job', () => {
        renderItem(buildJob({ status: 'running' }));

        expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '40');
        expect(screen.getByText('JOBS_STEPS_PROGRESS')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'JOBS_CANCEL' })).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'JOBS_RETRY' })).not.toBeInTheDocument();
    });

    it('shows the live elapsed time of a running job', () => {
        jest.useFakeTimers();
        jest.setSystemTime(new Date('2026-06-01T00:10:00Z'));
        renderItem(buildJob({ status: 'running', started_at: '2026-06-01T00:09:30Z' }));
        expect(screen.getByText('JOBS_ELAPSED')).toBeInTheDocument();

        act(() => {
            jest.advanceTimersByTime(60_000);
        });

        expect(screen.getByText('JOBS_ELAPSED')).toBeInTheDocument();
    });

    it('shows the duration and no progress bar or cancel for a finished job', () => {
        renderItem(
            buildJob({
                started_at: '2026-06-01T00:00:00Z',
                ended_at: '2026-06-01T00:02:00Z',
            })
        );

        expect(screen.getByText('JOBS_DURATION')).toBeInTheDocument();
        expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'JOBS_CANCEL' })).not.toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'JOBS_RETRY' })).not.toBeInTheDocument();
    });

    it('shows retry only for retryable jobs', () => {
        renderItem(buildJob({ status: 'failed', retryable: true }));

        expect(screen.getByRole('button', { name: 'JOBS_RETRY' })).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'JOBS_CANCEL' })).not.toBeInTheDocument();
    });

    it('cancels with POST /jobs/:id/cancel, disables while pending and refreshes the list', async () => {
        let resolveCancel: () => void = () => undefined;
        mockedApi.post.mockReturnValue(
            new Promise<void>((resolve) => {
                resolveCancel = resolve;
            })
        );
        const { invalidateQueries } = renderItem(buildJob({ status: 'running' }));

        fireEvent.click(screen.getByRole('button', { name: 'JOBS_CANCEL' }));

        await waitFor(() =>
            expect(screen.getByRole('button', { name: 'JOBS_CANCEL' })).toBeDisabled()
        );
        fireEvent.click(screen.getByRole('button', { name: 'JOBS_CANCEL' }));
        expect(mockedApi.post).toHaveBeenCalledTimes(1);
        expect(mockedApi.post).toHaveBeenCalledWith('/jobs/7/cancel');

        await act(async () => resolveCancel());

        await waitFor(() =>
            expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: ['jobs-list'] })
        );
    });

    it('shows the server message when cancel fails', async () => {
        mockedApi.post.mockRejectedValue({
            isAxiosError: true,
            response: { data: { error: 'Falha do servidor ao cancelar' } },
        });
        renderItem(buildJob({ status: 'queued' }));

        fireEvent.click(screen.getByRole('button', { name: 'JOBS_CANCEL' }));

        expect(await screen.findByText('Falha do servidor ao cancelar')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'JOBS_CANCEL' })).not.toBeDisabled();
    });

    it('retries with POST /jobs/:id/retry, refreshes the list and opens the new job', async () => {
        mockedApi.post.mockResolvedValue({ data: buildJob({ id: 99, status: 'queued' }) });
        const { invalidateQueries } = renderItem(buildJob({ status: 'failed', retryable: true }));

        fireEvent.click(screen.getByRole('button', { name: 'JOBS_RETRY' }));

        await waitFor(() => expect(screen.getByTestId('pathname')).toHaveTextContent('/jobs/99'));
        expect(mockedApi.post).toHaveBeenCalledWith('/jobs/7/retry');
        expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: ['jobs-list'] });
    });

    it('shows the server message when retry fails', async () => {
        mockedApi.post.mockRejectedValue({
            isAxiosError: true,
            response: { data: { error: 'Não pode repetir' } },
        });
        renderItem(buildJob({ status: 'failed', retryable: true }));

        fireEvent.click(screen.getByRole('button', { name: 'JOBS_RETRY' }));

        expect(await screen.findByText('Não pode repetir')).toBeInTheDocument();
        expect(screen.getByTestId('pathname')).toHaveTextContent('/');
    });
});
