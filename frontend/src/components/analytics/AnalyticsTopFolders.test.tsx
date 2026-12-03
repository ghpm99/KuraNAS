import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsTopFolders from './AnalyticsTopFolders';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;

const folderUsage = {
    path: '/media/My Videos',
    files: 150,
    bytes: 2048,
    last_modified: '2026-03-16T10:00:00Z',
};

describe('AnalyticsTopFolders', () => {
    beforeEach(() => mockedGet.mockReset());

    it('renders each folder as a link that opens it in Files', async () => {
        mockedGet.mockResolvedValue({ data: [folderUsage] });
        renderWithoutBackend(<AnalyticsTopFolders />);

        const link = await screen.findByRole('link', { name: '/media/My Videos' });

        expect(link).toHaveAttribute('href', '/files/media/My%20Videos');
        expect(screen.getByText('2.0 KB')).toBeInTheDocument();
        expect(mockedGet).toHaveBeenCalledWith('/analytics/top-folders', { params: undefined });
    });

    it('shows the empty state without zeros', async () => {
        mockedGet.mockResolvedValue({ data: [] });
        renderWithoutBackend(<AnalyticsTopFolders />);

        expect(await screen.findByText('ANALYTICS_EMPTY')).toBeInTheDocument();
        expect(screen.queryByRole('table')).not.toBeInTheDocument();
    });

    it('shows the server message with retry when the request fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Falha nas pastas' } } });
        renderWithoutBackend(<AnalyticsTopFolders />);

        expect(await screen.findByText('Falha nas pastas')).toBeInTheDocument();

        mockedGet.mockResolvedValueOnce({ data: [folderUsage] });
        fireEvent.click(screen.getByRole('button'));

        await waitFor(() => expect(screen.getByRole('link')).toBeInTheDocument());
        expect(screen.queryByText('Falha nas pastas')).not.toBeInTheDocument();
    });
});
