import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { apiBase } from '@/service';
import SystemMonitorSettingsSection from './SystemMonitorSettingsSection';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, variables?: Record<string, string>) =>
            variables ? `${key} ${Object.values(variables).join(' ')}` : key,
    }),
}));

const mockedGet = apiBase.get as unknown as jest.Mock;

const healthyStatus = {
    monitoring_since: '2026-12-28T17:00:00Z',
    components: [
        { id: 'network', label: 'Rede', state: 'ongoing_problem', last_incident_at: null },
        { id: 'server', label: 'Servidor', state: 'healthy', last_incident_at: null },
    ],
    sources: [
        { id: 'heartbeat', label: 'Relógio', is_available: true, reason: '' },
        { id: 'system_log', label: 'Log do sistema', is_available: false, reason: 'Só no Windows' },
    ],
};

const linkIncident = {
    id: 7,
    kind: 'link_down',
    kind_label: 'Rede sem link',
    severity: 'warning',
    severity_label: 'Atenção',
    component: 'Ethernet',
    title: 'A placa perdeu o link',
    started_at: '2026-12-28T17:18:21Z',
    ended_at: null,
    duration_ms: 15000,
    duration_label: '15 s',
    occurrence_count: 3,
};

const evidence = {
    observed_at: '2026-12-28T17:18:22Z',
    source: 'e1dexpress 27',
    description: 'Network link is disconnected',
    raw_text: 'Intel(R) Ethernet\nNetwork link is disconnected',
};

const answers: Record<string, unknown> = {};

const renderSection = () =>
    render(
        <QueryClientProvider client={new QueryClient()}>
            <SnackbarProvider>
                <SystemMonitorSettingsSection />
            </SnackbarProvider>
        </QueryClientProvider>
    );

describe('components/settings/SystemMonitorSettingsSection (seam)', () => {
    beforeEach(() => {
        mockedGet.mockReset();
        Object.assign(answers, {
            '/system-monitor/status': healthyStatus,
            '/system-monitor/summary': {
                kinds: [{ kind: 'link_down', kind_label: 'Rede sem link', incident_count: 5 }],
                downtime_ms: 75000,
                downtime_label: '1 min 15 s',
            },
            '/system-monitor/incidents': {
                items: [linkIncident],
                pagination: { page: 1, page_size: 30, has_next: false, has_prev: false },
            },
            '/system-monitor/incidents/7/evidence': [evidence],
        });
        mockedGet.mockImplementation((url: string) =>
            answers[url] ? Promise.resolve({ data: answers[url] }) : Promise.reject(new Error(url))
        );
    });

    it('shows the status, the blind source, the summary and the ongoing incident', async () => {
        renderSection();

        expect(await screen.findByText('SYSTEM_MONITOR_STATE_ONGOING_PROBLEM')).toBeInTheDocument();
        expect(screen.getByText('SYSTEM_MONITOR_STATE_HEALTHY')).toBeInTheDocument();
        expect(screen.getByText('Só no Windows')).toBeInTheDocument();
        expect(
            await screen.findByText('SYSTEM_MONITOR_SUMMARY_DOWNTIME 1 min 15 s')
        ).toBeInTheDocument();
        expect(await screen.findByText('A placa perdeu o link')).toBeInTheDocument();
        expect(screen.getByText('SYSTEM_MONITOR_INCIDENT_ONGOING')).toBeInTheDocument();
        expect(screen.getByText(/SYSTEM_MONITOR_INCIDENT_OCCURRENCES 3/)).toBeInTheDocument();
    });

    it('opens the evidence with the original event text and copies the details', async () => {
        const writeText = jest
            .fn()
            .mockResolvedValueOnce(undefined)
            .mockRejectedValueOnce(new Error());
        Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
        renderSection();

        fireEvent.click(await screen.findByRole('button', { name: /A placa perdeu o link/ }));
        expect(await screen.findByText('Network link is disconnected')).toBeInTheDocument();
        expect(screen.getByText(/Intel\(R\) Ethernet/)).toBeInTheDocument();

        const copyButton = screen.getByRole('button', { name: 'SYSTEM_MONITOR_COPY_DETAILS' });
        fireEvent.click(copyButton);
        expect(await screen.findByText('SYSTEM_MONITOR_COPY_SUCCESS')).toBeInTheDocument();
        expect(writeText.mock.calls[0][0]).toContain(
            '[e1dexpress 27] Network link is disconnected'
        );
        fireEvent.click(copyButton);
        expect(await screen.findByText('SYSTEM_MONITOR_COPY_ERROR')).toBeInTheDocument();
    });

    it('sends the chosen filters to the server', async () => {
        renderSection();
        const choose = async (label: string, option: string) => {
            fireEvent.mouseDown(screen.getByRole('combobox', { name: new RegExp(label) }));
            fireEvent.click(within(await screen.findByRole('listbox')).getByText(option));
        };
        await choose('SYSTEM_MONITOR_FILTER_KIND', 'SYSTEM_MONITOR_KIND_DISK_ERROR');
        await choose('SYSTEM_MONITOR_FILTER_SEVERITY', 'SYSTEM_MONITOR_SEVERITY_CRITICAL');
        await choose('SYSTEM_MONITOR_FILTER_PERIOD', 'SYSTEM_MONITOR_PERIOD_ALL');

        await waitFor(() =>
            expect(mockedGet).toHaveBeenLastCalledWith('/system-monitor/incidents', {
                params: {
                    kind: 'disk_error',
                    severity: 'critical',
                    from: undefined,
                    page: 1,
                    page_size: 30,
                },
            })
        );
    });

    it('says since when nothing happened', async () => {
        answers['/system-monitor/incidents'] = {
            items: [],
            pagination: { page: 1, page_size: 30, has_next: false, has_prev: false },
        };
        answers['/system-monitor/summary'] = { kinds: [], downtime_ms: 0, downtime_label: '0 s' };
        renderSection();
        expect(await screen.findByText('SYSTEM_MONITOR_EMPTY_FILTERED')).toBeInTheDocument();

        fireEvent.mouseDown(screen.getByRole('combobox', { name: /SYSTEM_MONITOR_FILTER_PERIOD/ }));
        fireEvent.click(await screen.findByRole('option', { name: 'SYSTEM_MONITOR_PERIOD_ALL' }));
        expect(await screen.findByText(/SYSTEM_MONITOR_EMPTY_SINCE/)).toBeInTheDocument();
    });

    it('shows each failure in its own place and retries it', async () => {
        const recoveredStatus = answers['/system-monitor/status'];
        Object.keys(answers).forEach((url) => delete answers[url]);
        renderSection();

        expect(await screen.findByText('SYSTEM_MONITOR_STATUS_LOAD_ERROR')).toBeInTheDocument();
        expect(await screen.findByText('SYSTEM_MONITOR_SUMMARY_LOAD_ERROR')).toBeInTheDocument();
        expect(await screen.findByText('SYSTEM_MONITOR_INCIDENTS_LOAD_ERROR')).toBeInTheDocument();

        answers['/system-monitor/status'] = recoveredStatus;
        screen
            .getAllByRole('button', { name: 'SETTINGS_SECTION_RETRY' })
            .forEach((retryButton) => fireEvent.click(retryButton));
        expect(await screen.findByText('SYSTEM_MONITOR_STATE_HEALTHY')).toBeInTheDocument();
    });

    it('shows when the evidence fails to load', async () => {
        delete answers['/system-monitor/incidents/7/evidence'];
        renderSection();
        fireEvent.click(await screen.findByRole('button', { name: /A placa perdeu o link/ }));
        expect(await screen.findByText('SYSTEM_MONITOR_EVIDENCE_LOAD_ERROR')).toBeInTheDocument();
    });
});
