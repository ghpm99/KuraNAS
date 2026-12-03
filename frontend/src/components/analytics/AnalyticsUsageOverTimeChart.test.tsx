import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import {
    AnalyticsContext,
    type AnalyticsContextType,
} from '@/components/providers/analyticsProvider/analyticsContext';
import AnalyticsUsageOverTimeChart from './AnalyticsUsageOverTimeChart';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    ...jest.requireActual('@/components/i18n/provider/i18nContext'),
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

const mockedGet = apiBase.get as jest.Mock;

const analyticsContextValue: AnalyticsContextType = {
    period: '30d',
    data: null,
    loading: false,
    error: '',
    setPeriod: jest.fn(),
    refresh: jest.fn().mockResolvedValue(undefined),
};

const renderChart = () =>
    renderWithoutBackend(
        <AnalyticsContext.Provider value={analyticsContextValue}>
            <AnalyticsUsageOverTimeChart />
        </AnalyticsContext.Provider>
    );

describe('AnalyticsUsageOverTimeChart', () => {
    beforeEach(() => mockedGet.mockReset());

    it('renders the chart with its accessible label and the latest value as text', async () => {
        mockedGet.mockResolvedValue({
            data: [
                { date: '2026-03-15', used_bytes: 1024 },
                { date: '2026-03-16', used_bytes: 2048 },
            ],
        });
        renderChart();

        expect(await screen.findByLabelText('ANALYTICS_TIMESERIES_CHART_LABEL')).toBeInTheDocument();
        expect(screen.getByText(/ANALYTICS_TIMESERIES_LATEST: 2\.0 KB/)).toBeInTheDocument();
        expect(mockedGet).toHaveBeenCalledWith('/analytics/timeseries', {
            params: { period: '30d' },
        });
    });

    it('shows the empty state when there are no points', async () => {
        mockedGet.mockResolvedValue({ data: [] });
        renderChart();

        expect(await screen.findByText('ANALYTICS_EMPTY')).toBeInTheDocument();
        expect(screen.queryByLabelText('ANALYTICS_TIMESERIES_CHART_LABEL')).not.toBeInTheDocument();
    });

    it('shows the server message with retry and no zeros when the request fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Série indisponível' } } });
        renderChart();

        expect(await screen.findByText('Série indisponível')).toBeInTheDocument();
        expect(screen.queryByText(/0 B/)).not.toBeInTheDocument();

        mockedGet.mockResolvedValueOnce({ data: [{ date: '2026-03-16', used_bytes: 2048 }] });
        fireEvent.click(screen.getByRole('button'));

        await waitFor(() => expect(screen.getByText(/ANALYTICS_TIMESERIES_LATEST: 2\.0 KB/)).toBeInTheDocument());
        expect(screen.queryByText('Série indisponível')).not.toBeInTheDocument();
    });
});
