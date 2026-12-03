import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsRecentFiles from './AnalyticsRecentFiles';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;

const recentFile = {
    id: 1,
    name: 'song.mp3',
    path: '/music/song.mp3',
    parent_path: '/music',
    format: 'audio/mp3',
    size_bytes: 5000,
    created_at: '2026-03-16T10:00:00Z',
    updated_at: '2026-03-16T10:00:00Z',
};

describe('AnalyticsRecentFiles', () => {
    beforeEach(() => mockedGet.mockReset());

    it('lists the recent files with name and folder', async () => {
        mockedGet.mockResolvedValue({ data: [recentFile] });
        renderWithoutBackend(<AnalyticsRecentFiles />);

        expect(await screen.findByText('song.mp3')).toBeInTheDocument();
        expect(screen.getByText('/music')).toBeInTheDocument();
        expect(mockedGet).toHaveBeenCalledWith('/analytics/recent-files', expect.anything());
    });

    it('shows the empty state when there are no recent files', async () => {
        mockedGet.mockResolvedValue({ data: [] });
        renderWithoutBackend(<AnalyticsRecentFiles />);

        expect(await screen.findByText('ANALYTICS_EMPTY')).toBeInTheDocument();
        expect(screen.queryByRole('table')).not.toBeInTheDocument();
    });

    it('shows the server message with retry when the request fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Falha nos recentes' } } });
        renderWithoutBackend(<AnalyticsRecentFiles />);

        expect(await screen.findByText('Falha nos recentes')).toBeInTheDocument();

        mockedGet.mockResolvedValueOnce({ data: [recentFile] });
        fireEvent.click(screen.getByRole('button'));

        await waitFor(() => expect(screen.getByText('song.mp3')).toBeInTheDocument());
        expect(screen.queryByText('Falha nos recentes')).not.toBeInTheDocument();
    });
});
