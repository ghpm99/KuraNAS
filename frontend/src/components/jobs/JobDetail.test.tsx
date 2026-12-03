import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
import JobDetail from './JobDetail';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), post: jest.fn() },
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; post: jest.Mock };

const buildJob = (overrides: Record<string, unknown> = {}) => ({
    id: 7,
    type: 'backup_run',
    type_label: 'Backup',
    priority: 'normal',
    target_label: 'Raiz principal',
    retryable: false,
    status: 'completed',
    progress: { total_steps: 2, completed_steps: 1, progress: 50 },
    created_at: '2026-06-01T00:00:00Z',
    started_at: '2026-06-01T00:00:10Z',
    ended_at: '2026-06-01T00:02:10Z',
    cancel_requested: false,
    result_target_type: null,
    result_target_id: null,
    ...overrides,
});

const buildStep = (overrides: Record<string, unknown> = {}) => ({
    id: 1,
    job_id: 7,
    type: 'scan_filesystem',
    status: 'completed',
    attempts: 1,
    max_attempts: 3,
    progress: 100,
    created_at: '2026-06-01T00:00:00Z',
    started_at: '2026-06-01T00:00:10Z',
    ended_at: '2026-06-01T00:00:40Z',
    ...overrides,
});

const answerApi = (job: unknown, steps: unknown) => {
    mockedApi.get.mockImplementation((url: string) =>
        Promise.resolve({ data: url.endsWith('/steps') ? steps : job })
    );
};

const LocationProbe = () => <span data-testid="pathname">{useLocation().pathname}</span>;

const renderDetail = (initialEntry = '/jobs/7') =>
    render(
        <QueryClientProvider
            client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
        >
            <SnackbarProvider>
                <MemoryRouter initialEntries={[initialEntry]}>
                    <Routes>
                        <Route path="/jobs/:id" element={<JobDetail />} />
                    </Routes>
                    <LocationProbe />
                </MemoryRouter>
            </SnackbarProvider>
        </QueryClientProvider>
    );

const countCalls = (suffix: string) =>
    mockedApi.get.mock.calls.filter(([url]) => String(url).endsWith(suffix)).length;

describe('components/jobs/JobDetail', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    afterEach(() => {
        jest.useRealTimers();
    });

    it('renders without a backend', () => {
        expect(() => renderWithoutBackend(<JobDetail />, ['/jobs/7'])).not.toThrow();
    });

    it('shows the job, its times and its steps with translated labels', async () => {
        answerApi(buildJob(), [buildStep(), buildStep({ id: 2, type: 'tipo_novo' })]);
        renderDetail();

        expect(await screen.findByText('Backup')).toBeInTheDocument();
        expect(screen.getByText('Raiz principal')).toBeInTheDocument();
        expect(screen.getAllByText('JOB_STATUS_COMPLETED')).toHaveLength(3);
        expect(screen.getByText('JOB_DETAIL_CREATED_AT')).toBeInTheDocument();
        expect(screen.getAllByText('JOB_DETAIL_STARTED_AT')).toHaveLength(3);
        expect(screen.getAllByText('JOB_DETAIL_ENDED_AT')).toHaveLength(3);
        expect(screen.getAllByText('JOBS_DURATION')).toHaveLength(3);
        expect(await screen.findByText('JOB_STEP_TYPE_SCAN_FILESYSTEM')).toBeInTheDocument();
        expect(screen.getByText('JOB_STEP_TYPE_UNKNOWN')).toBeInTheDocument();
        expect(screen.getAllByText('JOB_STEP_ATTEMPTS')).toHaveLength(2);
        expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
        expect(screen.getByRole('link', { name: 'JOB_DETAIL_BACK' })).toHaveAttribute(
            'href',
            '/jobs'
        );
    });

    it('shows the failure reasons of the job and of the failed step', async () => {
        answerApi(buildJob({ status: 'failed', last_error: 'Disco cheio' }), [
            buildStep({ status: 'failed', last_error: 'Falha ao varrer o sistema de arquivos' }),
        ]);
        renderDetail();

        expect(await screen.findByText('Disco cheio')).toBeInTheDocument();
        expect(
            await screen.findByText('Falha ao varrer o sistema de arquivos')
        ).toBeInTheDocument();
    });

    it('polls while the job is running and stops once it completes', async () => {
        jest.useFakeTimers();
        mockedApi.get.mockImplementation((url: string) => {
            const isFinished = countCalls('/7') >= 2;
            if (url.endsWith('/steps')) return Promise.resolve({ data: [buildStep()] });
            return Promise.resolve({
                data: buildJob(isFinished ? { status: 'completed' } : { status: 'running' }),
            });
        });
        renderDetail();

        expect(await screen.findByRole('progressbar')).toBeInTheDocument();
        await act(async () => {
            await jest.advanceTimersByTimeAsync(3000);
        });
        await waitFor(() => expect(screen.queryByRole('progressbar')).not.toBeInTheDocument());

        const jobCallsAfterCompletion = countCalls('/7');
        const stepsCallsAfterCompletion = countCalls('/steps');
        await act(async () => {
            await jest.advanceTimersByTimeAsync(9000);
        });

        expect(countCalls('/7')).toBe(jobCallsAfterCompletion);
        expect(countCalls('/steps')).toBe(stepsCallsAfterCompletion);
    });

    it('shows the not found state with a link back when the server answers 404', async () => {
        mockedApi.get.mockRejectedValue({ response: { status: 404 } });
        renderDetail();

        expect(await screen.findByText('JOB_DETAIL_NOT_FOUND')).toBeInTheDocument();
        expect(screen.getByRole('link', { name: 'JOB_DETAIL_BACK' })).toHaveAttribute(
            'href',
            '/jobs'
        );
    });

    it('shows not found for an invalid id without calling the API', () => {
        renderDetail('/jobs/abc');

        expect(screen.getByText('JOB_DETAIL_NOT_FOUND')).toBeInTheDocument();
        expect(mockedApi.get).not.toHaveBeenCalled();
    });

    it('shows the server error with a retry instead of fake zeros', async () => {
        mockedApi.get.mockRejectedValueOnce({
            response: { status: 500, data: { error: 'Banco fora do ar' } },
        });
        mockedApi.get.mockRejectedValueOnce({
            response: { status: 500, data: { error: 'Banco fora do ar' } },
        });
        renderDetail();

        expect(await screen.findByText('JOB_DETAIL_LOAD_ERROR')).toBeInTheDocument();
        expect(screen.getAllByText('Banco fora do ar').length).toBeGreaterThan(0);
        expect(screen.queryByText('JOB_STATUS_COMPLETED')).not.toBeInTheDocument();

        answerApi(buildJob(), [buildStep()]);
        fireEvent.click(screen.getAllByRole('button', { name: 'TRY_AGAIN' })[0]!);

        expect(await screen.findByText('Backup')).toBeInTheDocument();
    });

    it('cancels a running job through the API', async () => {
        answerApi(buildJob({ status: 'running' }), [buildStep()]);
        mockedApi.post.mockResolvedValue({ data: {} });
        renderDetail();

        fireEvent.click(await screen.findByRole('button', { name: 'JOBS_CANCEL' }));

        await waitFor(() => expect(mockedApi.post).toHaveBeenCalledWith('/jobs/7/cancel'));
    });

    it('retries a failed job and opens the new job detail', async () => {
        answerApi(buildJob({ status: 'failed', retryable: true }), [buildStep()]);
        mockedApi.post.mockResolvedValue({ data: buildJob({ id: 9 }) });
        renderDetail();

        fireEvent.click(await screen.findByRole('button', { name: 'JOBS_RETRY' }));

        await waitFor(() => expect(mockedApi.post).toHaveBeenCalledWith('/jobs/7/retry'));
        await waitFor(() => expect(screen.getByTestId('pathname')).toHaveTextContent('/jobs/9'));
    });

    it.each([
        ['takeout_import', '1', '/takeout'],
        ['ingest_download', '15', '/open-download/15'],
        ['screen', 'backup', '/settings#backup'],
        ['capture', '3', '/captures'],
    ] as const)('links to the result of a %s target', async (targetType, targetId, expectedHref) => {
        answerApi(
            buildJob({
                status: 'completed',
                result_target_type: targetType,
                result_target_id: targetId,
            }),
            [buildStep()],
        );
        renderDetail();

        const resultLink = await screen.findByRole('link', { name: 'JOB_DETAIL_OPEN_RESULT' });

        expect(resultLink).toHaveAttribute('href', expectedHref);
    });

    it('hides the result link when the job has no result target', async () => {
        answerApi(buildJob({ status: 'completed' }), [buildStep()]);
        renderDetail();

        await screen.findByText('JOBS_DURATION');

        expect(screen.queryByRole('link', { name: 'JOB_DETAIL_OPEN_RESULT' })).toBeNull();
    });
});
