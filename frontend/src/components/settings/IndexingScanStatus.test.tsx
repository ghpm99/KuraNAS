import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import IndexingScanStatus from './IndexingScanStatus';
import { apiBase } from '@/service';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, variables?: Record<string, string>) =>
            variables ? `${key} ${JSON.stringify(variables)}` : key,
    }),
}));

const scanStatusPayload = (overrides: Record<string, unknown> = {}) => ({
    state: 'up_to_date',
    active_job_id: null,
    last_full_scan_at: null,
    last_full_scan_status: null,
    next_scan_at: null,
    scan_interval_hours: 24,
    ...overrides,
});

const mockScanStatus = (payload: Record<string, unknown>, job: Record<string, unknown> = {}) =>
    jest.spyOn(apiBase, 'get').mockImplementation(async (url: string) => {
        if (url === '/indexing/scan-status') return { data: payload };
        return { data: job };
    });

const renderStatus = () =>
    render(
        <QueryClientProvider client={new QueryClient()}>
            <IndexingScanStatus />
        </QueryClientProvider>
    );

describe('components/settings/IndexingScanStatus', () => {
    afterEach(() => jest.restoreAllMocks());

    it('renders without a mocked backend and shows a recoverable error', async () => {
        renderStatus();

        expect(screen.getByText('SETTINGS_INDEXING_STATUS_LOADING')).toBeInTheDocument();
        expect(await screen.findByText('SETTINGS_INDEXING_STATUS_ERROR')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'SETTINGS_INDEXING_RETRY' })).toBeInTheDocument();
    });

    it('shows the up to date state with never-run and not-scheduled texts', async () => {
        mockScanStatus(scanStatusPayload());
        renderStatus();

        expect(await screen.findByText('SETTINGS_INDEXING_STATE_UP_TO_DATE')).toBeInTheDocument();
        expect(
            screen.getByText('SETTINGS_INDEXING_LAST_SCAN {"date":"SETTINGS_INDEXING_NEVER"}')
        ).toBeInTheDocument();
        expect(
            screen.getByText(
                'SETTINGS_INDEXING_NEXT_SCAN {"date":"SETTINGS_INDEXING_NOT_SCHEDULED"}'
            )
        ).toBeInTheDocument();
    });

    it('shows the error state', async () => {
        mockScanStatus(scanStatusPayload({ state: 'error' }));
        renderStatus();

        expect(await screen.findByText('SETTINGS_INDEXING_STATE_ERROR')).toBeInTheDocument();
    });

    it('shows a neutral label for an unknown state', async () => {
        mockScanStatus(scanStatusPayload({ state: 'whatever' }));
        renderStatus();

        expect(await screen.findByText('SETTINGS_INDEXING_STATE_UNKNOWN')).toBeInTheDocument();
    });

    it('shows formatted dates and the last scan result', async () => {
        mockScanStatus(
            scanStatusPayload({
                last_full_scan_at: '2026-12-01T10:00:00Z',
                last_full_scan_status: 'partial_fail',
                next_scan_at: '2026-12-02T10:00:00Z',
            })
        );
        renderStatus();

        const lastScan = await screen.findByText(/SETTINGS_INDEXING_LAST_SCAN /);
        expect(lastScan).toHaveTextContent('(SETTINGS_INDEXING_LAST_SCAN_RESULT_PARTIAL_FAIL)');
        expect(lastScan).not.toHaveTextContent('SETTINGS_INDEXING_NEVER');
        expect(screen.getByText(/SETTINGS_INDEXING_NEXT_SCAN /)).not.toHaveTextContent(
            'SETTINGS_INDEXING_NOT_SCHEDULED'
        );
    });

    it('shows the progress percentage of the active job while indexing', async () => {
        const getSpy = mockScanStatus(scanStatusPayload({ state: 'indexing', active_job_id: 77 }), {
            status: 'running',
            progress: { progress: 40 },
        });
        renderStatus();

        expect(
            await screen.findByText('SETTINGS_INDEXING_STATE_INDEXING {"percent":"40"}')
        ).toBeInTheDocument();
        expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '40');
        expect(getSpy).toHaveBeenCalledWith('/jobs/77');
    });

    it('shows an indeterminate bar when indexing without an active job', async () => {
        mockScanStatus(scanStatusPayload({ state: 'indexing' }));
        renderStatus();

        expect(
            await screen.findByText('SETTINGS_INDEXING_STATE_INDEXING {"percent":"0"}')
        ).toBeInTheDocument();
        expect(screen.getByRole('progressbar')).not.toHaveAttribute('aria-valuenow');
    });

    it('shows the backend message on failure and refetches on retry', async () => {
        const getSpy = jest
            .spyOn(apiBase, 'get')
            .mockRejectedValueOnce({ response: { data: { error: 'banco indisponível' } } })
            .mockResolvedValue({ data: scanStatusPayload() });
        renderStatus();

        expect(await screen.findByText('banco indisponível')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_INDEXING_RETRY' }));

        expect(await screen.findByText('SETTINGS_INDEXING_STATE_UP_TO_DATE')).toBeInTheDocument();
        await waitFor(() => expect(getSpy).toHaveBeenCalledTimes(2));
    });
});
