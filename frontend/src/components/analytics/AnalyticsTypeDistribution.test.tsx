import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsTypeDistribution from './AnalyticsTypeDistribution';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;

describe('AnalyticsTypeDistribution', () => {
    beforeEach(() => mockedGet.mockReset());

    it('shows a translated label for each of the five categories', async () => {
        mockedGet.mockResolvedValue({
            data: [
                { type: 'video', count: 10, bytes: 4096 },
                { type: 'image', count: 9, bytes: 2048 },
                { type: 'audio', count: 8, bytes: 1024 },
                { type: 'document', count: 7, bytes: 512 },
                { type: 'other', count: 6, bytes: 256 },
            ],
        });
        renderWithoutBackend(<AnalyticsTypeDistribution />);

        expect(await screen.findByText('FILES_SEARCH_KIND_VIDEO')).toBeInTheDocument();
        expect(screen.getByText('FILES_SEARCH_KIND_IMAGE')).toBeInTheDocument();
        expect(screen.getByText('FILES_SEARCH_KIND_AUDIO')).toBeInTheDocument();
        expect(screen.getByText('FILES_SEARCH_KIND_DOCUMENT')).toBeInTheDocument();
        expect(screen.getByText('FILES_SEARCH_KIND_OTHER')).toBeInTheDocument();
        expect(screen.queryByText('other')).not.toBeInTheDocument();
        expect(screen.queryByText('video')).not.toBeInTheDocument();
        expect(screen.getByText('4.0 KB')).toBeInTheDocument();
        expect(mockedGet).toHaveBeenCalledWith('/analytics/types');
    });

    it('shows the empty state without zeros', async () => {
        mockedGet.mockResolvedValue({ data: [] });
        renderWithoutBackend(<AnalyticsTypeDistribution />);

        expect(await screen.findByText('ANALYTICS_EMPTY')).toBeInTheDocument();
        expect(screen.queryByRole('table')).not.toBeInTheDocument();
    });

    it('shows the server message with retry when the request fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Falha nos tipos' } } });
        renderWithoutBackend(<AnalyticsTypeDistribution />);

        expect(await screen.findByText('Falha nos tipos')).toBeInTheDocument();

        mockedGet.mockResolvedValueOnce({ data: [{ type: 'audio', count: 1, bytes: 512 }] });
        fireEvent.click(screen.getByRole('button'));

        await waitFor(() =>
            expect(screen.getByText('FILES_SEARCH_KIND_AUDIO')).toBeInTheDocument()
        );
        expect(screen.queryByText('Falha nos tipos')).not.toBeInTheDocument();
    });
});
