import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import InProgressJobsSection from './InProgressJobsSection';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn() },
}));

const mockedApi = apiBase as unknown as { get: jest.Mock };

const buildJob = (id: number, status: string) => ({
    id,
    type: 'startup_scan',
    type_label: `Tipo ${id}`,
    priority: 'normal',
    target_label: `Alvo ${id}`,
    retryable: false,
    status,
    progress: { total_steps: 4, completed_steps: 1, progress: 25 },
    created_at: '2026-06-01T00:00:00Z',
    cancel_requested: false,
    result_target_type: null,
    result_target_id: null,
});

const renderSection = (onNavigate = jest.fn()) => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
        <QueryClientProvider client={queryClient}>
            <MemoryRouter>
                <InProgressJobsSection onNavigate={onNavigate} />
            </MemoryRouter>
        </QueryClientProvider>
    );
    return onNavigate;
};

describe('components/notifications/InProgressJobsSection', () => {
    beforeEach(() => {
        mockedApi.get.mockReset();
    });

    afterEach(() => {
        jest.useRealTimers();
    });

    it('renders without a backend and stays contained', async () => {
        mockedApi.get.mockRejectedValue(new Error('network'));
        renderWithoutBackend(<InProgressJobsSection onNavigate={jest.fn()} />);

        expect(await screen.findByRole('button', { name: /./ })).toBeInTheDocument();
    });

    it('lists running and queued jobs with links, bars and the view-all link', async () => {
        mockedApi.get.mockResolvedValue({
            data: { items: [buildJob(1, 'running'), buildJob(2, 'queued'), buildJob(3, 'completed')] },
        });
        const onNavigate = renderSection();

        const runningLink = await screen.findByRole('link', { name: /Tipo 1/ });
        expect(runningLink).toHaveAttribute('href', '/jobs/1');
        expect(screen.getByRole('link', { name: /Tipo 2/ })).toHaveAttribute('href', '/jobs/2');
        expect(screen.queryByText('Tipo 3')).not.toBeInTheDocument();
        expect(screen.getAllByRole('progressbar')).toHaveLength(2);
        expect(screen.getByRole('link', { name: 'JOBS_VIEW_ALL' })).toHaveAttribute('href', '/jobs');
        expect(mockedApi.get).toHaveBeenCalledWith(
            '/jobs',
            expect.objectContaining({ params: expect.objectContaining({ page: 1, page_size: 5 }) })
        );

        fireEvent.click(runningLink);
        expect(onNavigate).toHaveBeenCalled();
    });

    it('renders nothing when no job is in progress', async () => {
        mockedApi.get.mockResolvedValue({ data: { items: [buildJob(3, 'completed')] } });
        const { container } = render(
            <QueryClientProvider client={new QueryClient()}>
                <MemoryRouter>
                    <InProgressJobsSection onNavigate={jest.fn()} />
                </MemoryRouter>
            </QueryClientProvider>
        );

        await waitFor(() => expect(mockedApi.get).toHaveBeenCalled());
        expect(container).toBeEmptyDOMElement();
    });

    it('polls every 3 seconds while something is in progress', async () => {
        jest.useFakeTimers();
        mockedApi.get.mockResolvedValue({ data: { items: [buildJob(1, 'running')] } });
        renderSection();

        await act(async () => {
            await jest.advanceTimersByTimeAsync(0);
        });
        expect(mockedApi.get).toHaveBeenCalledTimes(1);

        await act(async () => {
            await jest.advanceTimersByTimeAsync(3000);
        });
        expect(mockedApi.get).toHaveBeenCalledTimes(2);
    });

    it('does not poll when nothing is in progress', async () => {
        jest.useFakeTimers();
        mockedApi.get.mockResolvedValue({ data: { items: [] } });
        renderSection();

        await act(async () => {
            await jest.advanceTimersByTimeAsync(10000);
        });
        expect(mockedApi.get).toHaveBeenCalledTimes(1);
    });

    it('shows a compact error with retry that recovers', async () => {
        mockedApi.get.mockRejectedValueOnce(new Error('boom'));
        renderSection();

        expect(await screen.findByText('JOBS_IN_PROGRESS_LOAD_ERROR')).toBeInTheDocument();

        mockedApi.get.mockResolvedValue({ data: { items: [buildJob(1, 'running')] } });
        fireEvent.click(screen.getByRole('button', { name: 'JOBS_RELOAD' }));

        expect(await screen.findByRole('link', { name: /Tipo 1/ })).toBeInTheDocument();
    });
});
