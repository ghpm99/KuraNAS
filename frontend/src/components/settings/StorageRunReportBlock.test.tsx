import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query';
import type { StorageRunReport } from '@/types/storageRunReport';
import StorageRunReportBlock, { type StorageRunKind } from './StorageRunReportBlock';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, variables?: Record<string, string>) =>
            variables ? `${key} ${JSON.stringify(variables)}` : key,
    }),
}));

const emptyReport: StorageRunReport = {
    has_report: false,
    outcome: '',
    started_at: null,
    ended_at: null,
    duration_ms: 0,
    copied: 0,
    versioned: 0,
    purged: 0,
    demoted: 0,
    promoted: 0,
    failures: 0,
    failed_items: [],
};

const completedReport: StorageRunReport = {
    ...emptyReport,
    has_report: true,
    outcome: 'completed',
    started_at: '2026-06-12T10:00:00Z',
    ended_at: '2026-06-12T10:05:00Z',
    duration_ms: 125000,
    copied: 11,
    versioned: 3,
    purged: 2,
    demoted: 7,
    promoted: 5,
};

type HarnessProps = {
    fetchReport: () => Promise<StorageRunReport>;
    kind?: StorageRunKind;
};

const Harness = ({ fetchReport, kind = 'tiering' }: HarnessProps) => {
    const query = useQuery({ queryKey: ['run-report'], queryFn: fetchReport, retry: false });
    return <StorageRunReportBlock query={query} kind={kind} />;
};

const renderBlock = (props: HarnessProps) =>
    render(
        <QueryClientProvider client={new QueryClient()}>
            <Harness {...props} />
        </QueryClientProvider>
    );

describe('components/settings/StorageRunReportBlock', () => {
    it('renders without a backend: loading first, then the fallback error', async () => {
        renderBlock({ fetchReport: () => Promise.reject(new Error('offline')) });

        expect(screen.getByLabelText('LOADING')).toBeInTheDocument();
        expect(await screen.findByText('SETTINGS_RUN_REPORT_ERROR')).toBeInTheDocument();
    });

    it('shows nothing when there is no report yet', async () => {
        const { container } = renderBlock({ fetchReport: () => Promise.resolve(emptyReport) });

        await waitFor(() => expect(screen.queryByLabelText('LOADING')).not.toBeInTheDocument());
        expect(container).toBeEmptyDOMElement();
    });

    it('shows the tiering counters, duration and when it ended', async () => {
        renderBlock({ fetchReport: () => Promise.resolve(completedReport) });

        expect(
            await screen.findByText(/SETTINGS_RUN_REPORT_OUTCOME_COMPLETED · /)
        ).toBeInTheDocument();
        expect(
            screen.getByText('SETTINGS_RUN_REPORT_DURATION {"duration":"2:05"}')
        ).toBeInTheDocument();
        expect(screen.getByText('SETTINGS_RUN_REPORT_DEMOTED {"count":"7"}')).toBeInTheDocument();
        expect(screen.getByText('SETTINGS_RUN_REPORT_PROMOTED {"count":"5"}')).toBeInTheDocument();
        expect(screen.getByText('SETTINGS_RUN_REPORT_FAILURES {"count":"0"}')).toBeInTheDocument();
        expect(screen.queryByText(/SETTINGS_RUN_REPORT_COPIED/)).not.toBeInTheDocument();
        expect(screen.queryByText(/SETTINGS_RUN_REPORT_VIEW_FAILURES/)).not.toBeInTheDocument();
    });

    it('shows the backup counters instead of the tiering ones', async () => {
        renderBlock({ fetchReport: () => Promise.resolve(completedReport), kind: 'backup' });

        expect(
            await screen.findByText('SETTINGS_RUN_REPORT_COPIED {"count":"11"}')
        ).toBeInTheDocument();
        expect(screen.getByText('SETTINGS_RUN_REPORT_VERSIONED {"count":"3"}')).toBeInTheDocument();
        expect(screen.getByText('SETTINGS_RUN_REPORT_PURGED {"count":"2"}')).toBeInTheDocument();
        expect(screen.queryByText(/SETTINGS_RUN_REPORT_DEMOTED/)).not.toBeInTheDocument();
    });

    it('shows the failed outcome and expands the failures with path and reason', async () => {
        renderBlock({
            fetchReport: () =>
                Promise.resolve({
                    ...completedReport,
                    outcome: 'completed_with_failures',
                    failures: 2,
                    failed_items: [
                        { path: '/data/a.mp4', reason: 'permission denied' },
                        { path: '/data/b.mp4', reason: 'no space left' },
                    ],
                }),
        });

        expect(
            await screen.findByText(/SETTINGS_RUN_REPORT_OUTCOME_COMPLETED_WITH_FAILURES/)
        ).toBeInTheDocument();
        expect(screen.queryByText('permission denied')).not.toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: /SETTINGS_RUN_REPORT_VIEW_FAILURES/ }));

        expect(screen.getByText('/data/a.mp4')).toHaveAttribute('title', '/data/a.mp4');
        expect(screen.getByText('permission denied')).toBeInTheDocument();
        expect(screen.getByText('/data/b.mp4')).toBeInTheDocument();
        expect(screen.getByText('no space left')).toBeInTheDocument();
    });

    it('treats an unknown outcome or a missing counter as an invalid report', async () => {
        const { demoted: _omittedDemoted, ...reportWithoutDemoted } = completedReport;
        renderBlock({
            kind: 'tiering',
            fetchReport: () =>
                Promise.resolve({
                    ...completedReport,
                    outcome: 'exploded',
                } as unknown as StorageRunReport),
        });
        expect(await screen.findByText('SETTINGS_RUN_REPORT_ERROR')).toBeInTheDocument();

        cleanup();
        renderBlock({
            kind: 'tiering',
            fetchReport: () => Promise.resolve(reportWithoutDemoted as StorageRunReport),
        });
        expect(await screen.findByText('SETTINGS_RUN_REPORT_ERROR')).toBeInTheDocument();
    });

    it('shows the failed outcome label when the whole run failed', async () => {
        renderBlock({
            fetchReport: () => Promise.resolve({ ...completedReport, outcome: 'failed' }),
        });

        expect(await screen.findByText(/SETTINGS_RUN_REPORT_OUTCOME_FAILED/)).toBeInTheDocument();
    });

    it('treats an invalid payload as an error with retry', async () => {
        renderBlock({
            fetchReport: () =>
                Promise.resolve({ has_report: 'yes' } as unknown as StorageRunReport),
        });

        expect(await screen.findByText('SETTINGS_RUN_REPORT_ERROR')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'TRY_AGAIN' })).toBeInTheDocument();
    });

    it('treats a report with malformed failed items as invalid', async () => {
        renderBlock({
            fetchReport: () =>
                Promise.resolve({
                    ...completedReport,
                    failed_items: [{ path: 3 }],
                } as unknown as StorageRunReport),
        });

        expect(await screen.findByText('SETTINGS_RUN_REPORT_ERROR')).toBeInTheDocument();
    });

    it('shows the server message verbatim when the request fails', async () => {
        renderBlock({
            fetchReport: () => Promise.reject({ response: { data: { error: 'volume offline' } } }),
        });

        expect(await screen.findByText('volume offline')).toBeInTheDocument();
        expect(screen.queryByText('SETTINGS_RUN_REPORT_ERROR')).not.toBeInTheDocument();
    });
});
