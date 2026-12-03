import { screen } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsTierIndicators from './AnalyticsTierIndicators';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const thirtyDayPeriodEntries = ['/analytics?period=30d'];

const mockedGet = apiBase.get as jest.Mock;

const storageResponse = {
    storage: { total_bytes: 4096, used_bytes: 3072, free_bytes: 1024, growth_bytes: 0 },
    counts: { files_total: 10, files_added: 1, folders: 2 },
};

describe('AnalyticsTierIndicators', () => {
    beforeEach(() => mockedGet.mockReset());

    it('shows hot and cold bytes from the storage payload', async () => {
        mockedGet.mockResolvedValue({
            data: { ...storageResponse, tiers: { hot_bytes: 2048, cold_bytes: 1024 } },
        });
        renderWithoutBackend(<AnalyticsTierIndicators />, thirtyDayPeriodEntries);

        expect(await screen.findByText('2.0 KB')).toBeInTheDocument();
        expect(screen.getByText('1.0 KB')).toBeInTheDocument();
        expect(mockedGet).toHaveBeenCalledWith('/analytics/storage', {
            params: { period: '30d' },
        });
    });

    it('does not crash when the payload has no tiers', async () => {
        mockedGet.mockResolvedValue({ data: storageResponse });
        renderWithoutBackend(<AnalyticsTierIndicators />, thirtyDayPeriodEntries);

        expect(await screen.findByText('ANALYTICS_EMPTY')).toBeInTheDocument();
        expect(screen.queryByText('0 B')).not.toBeInTheDocument();
    });
});
