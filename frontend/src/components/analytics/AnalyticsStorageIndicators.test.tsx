import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsStorageIndicators from './AnalyticsStorageIndicators';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const thirtyDayPeriodEntries = ['/analytics?period=30d'];

const mockedGet = apiBase.get as jest.Mock;

const storageResponse = {
    storage: {
        total_bytes: 2048,
        used_bytes: 1024,
        free_bytes: 1024,
        growth_bytes: 512,
    },
    counts: { files_total: 1500, files_added: 7, folders: 321 },
};

describe('AnalyticsStorageIndicators', () => {
    beforeEach(() => mockedGet.mockReset());

    it('shows storage, growth, files and folders for the selected period', async () => {
        mockedGet.mockResolvedValue({ data: storageResponse });
        renderWithoutBackend(<AnalyticsStorageIndicators />, thirtyDayPeriodEntries);

        expect(await screen.findByText('1.0 KB / 2.0 KB')).toBeInTheDocument();
        expect(screen.getByText('+512 B')).toBeInTheDocument();
        expect(screen.getByText('7')).toBeInTheDocument();
        expect(screen.getByText('321')).toBeInTheDocument();
        expect(mockedGet).toHaveBeenCalledWith('/analytics/storage', {
            params: { period: '30d' },
        });
    });

    it('shows the server message with retry and no zeros when the block fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Banco indisponível' } } });
        renderWithoutBackend(<AnalyticsStorageIndicators />, thirtyDayPeriodEntries);

        expect(await screen.findByText('Banco indisponível')).toBeInTheDocument();
        expect(screen.queryByText('0 B / 0 B')).not.toBeInTheDocument();
        expect(screen.queryByText('0')).not.toBeInTheDocument();

        mockedGet.mockResolvedValueOnce({ data: storageResponse });
        fireEvent.click(screen.getByRole('button'));

        await waitFor(() => expect(screen.getByText('321')).toBeInTheDocument());
        expect(screen.queryByText('Banco indisponível')).not.toBeInTheDocument();
    });
});
