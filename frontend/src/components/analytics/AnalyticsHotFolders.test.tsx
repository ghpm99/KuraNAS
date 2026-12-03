import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import {
    AnalyticsContext,
    type AnalyticsContextType,
} from '@/components/providers/analyticsProvider/analyticsContext';
import AnalyticsHotFolders from './AnalyticsHotFolders';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;

const analyticsContextValue: AnalyticsContextType = {
    period: '30d',
    data: null,
    loading: false,
    error: '',
    setPeriod: jest.fn(),
    refresh: jest.fn().mockResolvedValue(undefined),
};

const hotFolder = {
    path: '/media/music',
    new_files: 1500,
    added_bytes: 4096,
    last_event: '2026-03-16',
};

const renderHotFolders = () =>
    renderWithoutBackend(
        <AnalyticsContext.Provider value={analyticsContextValue}>
            <AnalyticsHotFolders />
        </AnalyticsContext.Provider>
    );

describe('AnalyticsHotFolders', () => {
    beforeEach(() => mockedGet.mockReset());

    it('sends the period and renders each folder as a link that opens it in Files', async () => {
        mockedGet.mockResolvedValue({ data: [hotFolder] });
        renderHotFolders();

        const link = await screen.findByRole('link', { name: '/media/music' });

        expect(link).toHaveAttribute('href', '/files/media/music');
        expect(screen.getByText((1500).toLocaleString())).toBeInTheDocument();
        expect(screen.getByText('4.0 KB')).toBeInTheDocument();
        expect(mockedGet).toHaveBeenCalledWith('/analytics/hot-folders', {
            params: { period: '30d' },
        });
    });

    it('shows the empty state without zeros', async () => {
        mockedGet.mockResolvedValue({ data: [] });
        renderHotFolders();

        expect(await screen.findByText('ANALYTICS_EMPTY')).toBeInTheDocument();
        expect(screen.queryByRole('table')).not.toBeInTheDocument();
    });

    it('shows the server message with retry when the request fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Falha nas hot' } } });
        renderHotFolders();

        expect(await screen.findByText('Falha nas hot')).toBeInTheDocument();

        mockedGet.mockResolvedValueOnce({ data: [hotFolder] });
        fireEvent.click(screen.getByRole('button'));

        await waitFor(() => expect(screen.getByRole('link')).toBeInTheDocument());
        expect(screen.queryByText('Falha nas hot')).not.toBeInTheDocument();
    });
});
