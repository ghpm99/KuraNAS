import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsIndexingHealth from './AnalyticsIndexingHealth';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn(), post: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;
const mockedPost = apiBase.post as jest.Mock;

const healthResponse = (overrides: Record<string, unknown> = {}) => ({
    data: {
        status: 'ok',
        last_scan_at: '2026-03-16T11:40:00Z',
        last_scan_seconds: 12,
        indexed_files: 200,
        errors_last_24h: 7,
        recent_errors: [],
        ...overrides,
    },
});

const healthCalls = () => mockedGet.mock.calls.filter(([url]) => url === '/analytics/health');

describe('AnalyticsIndexingHealth', () => {
    beforeEach(() => {
        mockedGet.mockReset();
        mockedPost.mockReset();
    });

    it('renders repeated recent errors without a duplicate key warning', async () => {
        const consoleErrorSpy = jest.spyOn(console, 'error').mockImplementation(() => undefined);
        mockedGet.mockResolvedValue(
            healthResponse({
                recent_errors: ['Falha A', 'Falha A', 'Falha B', 'Falha A', 'Falha B'],
            })
        );
        renderWithoutBackend(<AnalyticsIndexingHealth />);

        expect(await screen.findAllByText('Falha A')).toHaveLength(3);
        const duplicateKeyWarnings = consoleErrorSpy.mock.calls.filter(([message]) =>
            String(message).includes('same key')
        );
        consoleErrorSpy.mockRestore();
        expect(duplicateKeyWarnings).toHaveLength(0);
    });

    it.each([
        ['ok', 'ANALYTICS_STATUS_OK'],
        ['scanning', 'ANALYTICS_STATUS_SCANNING'],
        ['error', 'ANALYTICS_STATUS_ERROR'],
    ])('shows the %s status label', async (status, labelKey) => {
        mockedGet.mockResolvedValue(healthResponse({ status }));
        renderWithoutBackend(<AnalyticsIndexingHealth />);

        expect(await screen.findByText(labelKey)).toBeInTheDocument();
        expect(mockedGet).toHaveBeenCalledWith('/analytics/health');
    });

    it('shows the last scan date and the errors in the last 24 hours', async () => {
        mockedGet.mockResolvedValue(healthResponse());
        renderWithoutBackend(<AnalyticsIndexingHealth />);

        expect(await screen.findByText(/ANALYTICS_ERRORS_24H: 7/)).toBeInTheDocument();
        expect(screen.getByText(/ANALYTICS_LAST_SCAN: .*2026/)).toBeInTheDocument();
        expect(screen.getByText('ANALYTICS_NO_ERRORS')).toBeInTheDocument();
    });

    it('renders recent errors verbatim', async () => {
        mockedGet.mockResolvedValue(
            healthResponse({ recent_errors: ['Falha ao ler metadados', 'Falha ao varrer'] })
        );
        renderWithoutBackend(<AnalyticsIndexingHealth />);

        expect(await screen.findByText('Falha ao ler metadados')).toBeInTheDocument();
        expect(screen.getByText('Falha ao varrer')).toBeInTheDocument();
        expect(screen.queryByText('ANALYTICS_NO_ERRORS')).not.toBeInTheDocument();
    });

    it('reindex posts scope all and refetches the health afterwards', async () => {
        mockedGet.mockImplementation((url: string) =>
            url === '/jobs/9'
                ? Promise.resolve({ data: { id: 9, status: 'completed', progress: {} } })
                : Promise.resolve(healthResponse())
        );
        mockedPost.mockResolvedValue({ data: { job_id: 9 } });
        renderWithoutBackend(<AnalyticsIndexingHealth />);

        fireEvent.click(await screen.findByRole('button', { name: 'ANALYTICS_ACTION_REINDEX' }));

        await waitFor(() =>
            expect(mockedPost).toHaveBeenCalledWith('/indexing/reindex', { scope: 'all' })
        );
        await waitFor(() => expect(healthCalls().length).toBeGreaterThan(1));
    });

    it('shows the server message with retry and no reindex when the request fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Saúde indisponível' } } });
        renderWithoutBackend(<AnalyticsIndexingHealth />);

        expect(await screen.findByText('Saúde indisponível')).toBeInTheDocument();
        expect(screen.queryByText('ANALYTICS_ACTION_REINDEX')).not.toBeInTheDocument();

        mockedGet.mockResolvedValueOnce(healthResponse({ errors_last_24h: 3 }));
        fireEvent.click(screen.getByRole('button'));

        expect(await screen.findByText(/ANALYTICS_ERRORS_24H: 3/)).toBeInTheDocument();
        expect(screen.queryByText('Saúde indisponível')).not.toBeInTheDocument();
    });
});
