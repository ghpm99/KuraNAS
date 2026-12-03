import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsLibraryMediaTable from './AnalyticsLibraryMediaTable';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;

describe('AnalyticsLibraryMediaTable', () => {
    beforeEach(() => mockedGet.mockReset());

    it('shows a translated row per media type with the four numbers', async () => {
        mockedGet.mockResolvedValue({
            data: {
                by_media_type: [
                    {
                        media_type: 'audio',
                        total: 1200,
                        with_metadata: 1000,
                        pending: 150,
                        failed: 50,
                    },
                    { media_type: 'video', total: 30, with_metadata: 20, pending: 7, failed: 3 },
                    { media_type: 'image', total: 4, with_metadata: 1, pending: 2, failed: 1 },
                ],
            },
        });
        renderWithoutBackend(<AnalyticsLibraryMediaTable />);

        expect(await screen.findByText('FILES_SEARCH_KIND_AUDIO')).toBeInTheDocument();
        expect(screen.getByText('FILES_SEARCH_KIND_VIDEO')).toBeInTheDocument();
        expect(screen.getByText('FILES_SEARCH_KIND_IMAGE')).toBeInTheDocument();
        expect(screen.queryByText('audio')).not.toBeInTheDocument();
        expect(screen.getByText((1200).toLocaleString())).toBeInTheDocument();
        expect(screen.getByText((1000).toLocaleString())).toBeInTheDocument();
        expect(screen.getByText('150')).toBeInTheDocument();
        expect(screen.getByText('50')).toBeInTheDocument();
        expect(mockedGet).toHaveBeenCalledWith('/analytics/library');
    });

    it('shows the empty state when by_media_type is empty', async () => {
        mockedGet.mockResolvedValue({ data: { by_media_type: [] } });
        renderWithoutBackend(<AnalyticsLibraryMediaTable />);

        expect(await screen.findByText('ANALYTICS_EMPTY')).toBeInTheDocument();
        expect(screen.queryByRole('table')).not.toBeInTheDocument();
    });

    it('treats a payload without by_media_type as empty', async () => {
        mockedGet.mockResolvedValue({ data: { categorized_media: 3 } });
        renderWithoutBackend(<AnalyticsLibraryMediaTable />);

        expect(await screen.findByText('ANALYTICS_EMPTY')).toBeInTheDocument();
    });

    it('shows the server message with retry when the request fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Falha na biblioteca' } } });
        renderWithoutBackend(<AnalyticsLibraryMediaTable />);

        expect(await screen.findByText('Falha na biblioteca')).toBeInTheDocument();

        mockedGet.mockResolvedValueOnce({
            data: {
                by_media_type: [
                    { media_type: 'audio', total: 5, with_metadata: 4, pending: 1, failed: 0 },
                ],
            },
        });
        fireEvent.click(screen.getByRole('button'));

        await waitFor(() =>
            expect(screen.getByText('FILES_SEARCH_KIND_AUDIO')).toBeInTheDocument()
        );
        expect(screen.queryByText('Falha na biblioteca')).not.toBeInTheDocument();
    });

    it('links non-zero failed counts to the failures block without a stage and keeps zero as text', async () => {
        mockedGet.mockResolvedValue({
            data: {
                by_media_type: [
                    { media_type: 'audio', total: 10, with_metadata: 5, pending: 1, failed: 50 },
                    { media_type: 'video', total: 10, with_metadata: 5, pending: 1, failed: 0 },
                ],
            },
        });
        renderWithoutBackend(<AnalyticsLibraryMediaTable />);

        const failedLink = await screen.findByRole('link', { name: '50' });
        expect(failedLink).toHaveAttribute('href', '/analytics/library#processing-failures');
        expect(screen.getAllByRole('link')).toHaveLength(1);
        expect(screen.getByText('0')).toBeInTheDocument();
    });
});
