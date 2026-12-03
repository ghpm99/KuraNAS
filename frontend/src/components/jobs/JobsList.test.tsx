import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { MemoryRouter, useLocation } from 'react-router-dom';
import JobsList from './JobsList';
import { apiBase } from '@/service';
import { buildServerPage } from '@/shared/test/buildServerPage';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn() },
}));

const mockedApi = apiBase as unknown as { get: jest.Mock };

const buildJob = (id: number, overrides: Record<string, unknown> = {}) => ({
    id,
    type: 'startup_scan',
    type_label: `Tipo ${id}`,
    priority: 'normal',
    target_label: `Alvo ${id}`,
    retryable: false,
    status: 'completed',
    progress: {},
    created_at: '2026-06-01T00:00:00Z',
    cancel_requested: false,
    result_target_type: null,
    result_target_id: null,
    ...overrides,
});

const buildPage = (items: unknown[], page = 1, hasNext = false) =>
    buildServerPage(items, { page, pageSize: 50, hasNext });

const LocationProbe = () => <span data-testid="search">{useLocation().search}</span>;

const renderList = (initialEntry = '/jobs') => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={queryClient}>
            <SnackbarProvider>
                <MemoryRouter initialEntries={[initialEntry]}>
                    <JobsList />
                    <LocationProbe />
                </MemoryRouter>
            </SnackbarProvider>
        </QueryClientProvider>
    );
};

const lastRequestParams = () => {
    const lastCall = mockedApi.get.mock.calls[mockedApi.get.mock.calls.length - 1];
    return lastCall[1].params;
};

describe('components/jobs/JobsList', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockedApi.get.mockResolvedValue({ data: buildPage([]) });
    });

    afterEach(() => {
        jest.useRealTimers();
    });

    it('renders without a backend', () => {
        expect(() => renderWithoutBackend(<JobsList />)).not.toThrow();
    });

    it('shows rows with label, target, translated status and a link to the detail', async () => {
        mockedApi.get.mockResolvedValue({
            data: buildPage([buildJob(7, { status: 'running', type_label: 'Varredura' })]),
        });

        renderList();

        const row = await screen.findByRole('link', { name: /Varredura/ });
        expect(row).toHaveAttribute('href', '/jobs/7');
        expect(screen.getByText('Alvo 7')).toBeInTheDocument();
        expect(within(row).getByText('JOB_STATUS_RUNNING')).toBeInTheDocument();
        expect(lastRequestParams()).toMatchObject({ page: 1, page_size: 50 });
    });

    it('appends the second page keeping the first and requesting page_size 50', async () => {
        mockedApi.get
            .mockResolvedValueOnce({ data: buildPage([buildJob(1)], 1, true) })
            .mockResolvedValueOnce({ data: buildPage([buildJob(2), buildJob(1)], 2, false) });

        renderList();

        await screen.findByText('Tipo 1');
        fireEvent.click(screen.getByRole('button', { name: 'LOAD_MORE' }));

        await screen.findByText('Tipo 2');
        expect(screen.getAllByText('Tipo 1')).toHaveLength(1);
        expect(lastRequestParams()).toMatchObject({ page: 2, page_size: 50 });
    });

    it('writes filters to the URL, queries the server and restarts at page 1', async () => {
        mockedApi.get.mockResolvedValue({ data: buildPage([buildJob(1)], 1, true) });

        renderList();
        await screen.findByText('Tipo 1');

        fireEvent.change(screen.getByLabelText('JOBS_FILTER_STATUS'), {
            target: { value: 'failed' },
        });
        await waitFor(() =>
            expect(lastRequestParams()).toMatchObject({ status: 'failed', page: 1 })
        );
        fireEvent.change(screen.getByLabelText('JOBS_FILTER_TYPE'), {
            target: { value: 'backup_run' },
        });

        await waitFor(() =>
            expect(lastRequestParams()).toMatchObject({
                status: 'failed',
                type: 'backup_run',
                page: 1,
            })
        );
        expect(screen.getByTestId('search')).toHaveTextContent('status=failed');
        expect(screen.getByTestId('search')).toHaveTextContent('type=backup_run');
    });

    it('reads filters from the URL and ignores invalid values', async () => {
        renderList('/jobs?status=running&type=nao_existe');

        await waitFor(() => expect(mockedApi.get).toHaveBeenCalled());
        expect(lastRequestParams().status).toBe('running');
        expect(lastRequestParams().type).toBeUndefined();
    });

    it('refreshes while a job is in progress and stops once it completes', async () => {
        jest.useFakeTimers();
        mockedApi.get
            .mockResolvedValueOnce({ data: buildPage([buildJob(1, { status: 'running' })]) })
            .mockResolvedValue({ data: buildPage([buildJob(1, { status: 'completed' })]) });

        renderList();
        await act(async () => {
            await jest.advanceTimersByTimeAsync(0);
        });
        expect(mockedApi.get).toHaveBeenCalledTimes(1);

        await act(async () => {
            await jest.advanceTimersByTimeAsync(3000);
            await jest.advanceTimersByTimeAsync(10);
        });
        expect(mockedApi.get).toHaveBeenCalledTimes(2);
        expect(
            within(screen.getByRole('link')).getByText('JOB_STATUS_COMPLETED')
        ).toBeInTheDocument();

        await act(async () => {
            await jest.advanceTimersByTimeAsync(30000);
        });
        expect(mockedApi.get).toHaveBeenCalledTimes(2);
    });

    it('shows the error state on a first page failure instead of the empty state', async () => {
        mockedApi.get.mockRejectedValue({ response: { data: { error: 'falha no servidor' } } });

        renderList();

        expect(await screen.findByText('JOBS_LOAD_ERROR')).toBeInTheDocument();
        expect(screen.getByText('falha no servidor')).toBeInTheDocument();
        expect(screen.queryByText('JOBS_EMPTY')).not.toBeInTheDocument();
    });

    it('keeps the loaded rows when the next page fails and offers retry', async () => {
        mockedApi.get
            .mockResolvedValueOnce({ data: buildPage([buildJob(1)], 1, true) })
            .mockRejectedValueOnce({ response: { data: { error: 'falha na pagina 2' } } });

        renderList();
        await screen.findByText('Tipo 1');
        fireEvent.click(screen.getByRole('button', { name: 'LOAD_MORE' }));

        expect(await screen.findByText('falha na pagina 2')).toBeInTheDocument();
        expect(screen.getByText('Tipo 1')).toBeInTheDocument();
    });

    it('distinguishes the empty list from the filtered-empty list and clears filters', async () => {
        renderList();
        expect(await screen.findByText('JOBS_EMPTY')).toBeInTheDocument();
        expect(screen.queryByText('JOBS_FILTER_CLEAR')).not.toBeInTheDocument();

        fireEvent.change(screen.getByLabelText('JOBS_FILTER_STATUS'), {
            target: { value: 'failed' },
        });

        expect(await screen.findByText('JOBS_FILTER_EMPTY')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'JOBS_FILTER_CLEAR' }));

        expect(await screen.findByText('JOBS_EMPTY')).toBeInTheDocument();
        expect(screen.getByTestId('search').textContent).toBe('');
    });

    it('reload returns to page 1 keeping the list and shows the new job', async () => {
        mockedApi.get
            .mockResolvedValueOnce({ data: buildPage([buildJob(1)], 1, true) })
            .mockResolvedValueOnce({ data: buildPage([buildJob(2), buildJob(1)], 1, false) });

        renderList();
        await screen.findByText('Tipo 1');

        fireEvent.click(screen.getByRole('button', { name: /JOBS_RELOAD/ }));

        await screen.findByText('Tipo 2');
        expect(screen.getByText('Tipo 1')).toBeInTheDocument();
        expect(lastRequestParams()).toMatchObject({ page: 1, page_size: 50 });
    });

    it('keeps the list and shows the server message when the reload fails', async () => {
        mockedApi.get.mockResolvedValueOnce({ data: buildPage([buildJob(1)]) });

        renderList();
        await screen.findByText('Tipo 1');

        mockedApi.get.mockRejectedValueOnce({
            response: { data: { error: 'banco indisponível' } },
        });
        fireEvent.click(screen.getByRole('button', { name: /JOBS_RELOAD/ }));

        expect(await screen.findByText('banco indisponível')).toBeInTheDocument();
        expect(screen.getByText('Tipo 1')).toBeInTheDocument();
    });

    it('shows the total only when there is no next page', async () => {
        mockedApi.get.mockResolvedValueOnce({ data: buildPage([buildJob(1)], 1, true) });
        renderList();
        await screen.findByText('Tipo 1');
        expect(screen.queryByText(/JOBS_TOTAL/)).not.toBeInTheDocument();

        mockedApi.get.mockResolvedValueOnce({ data: buildPage([buildJob(2), buildJob(1)]) });
        fireEvent.click(screen.getByRole('button', { name: 'LOAD_MORE' }));

        expect(await screen.findByText(/JOBS_TOTAL/)).toBeInTheDocument();
    });
});
