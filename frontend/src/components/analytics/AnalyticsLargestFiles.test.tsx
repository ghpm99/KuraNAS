import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsLargestFiles from './AnalyticsLargestFiles';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;

const buildLargeFile = (id: number) => ({
    id,
    name: `movie-${id}.mp4`,
    path: `/media/My Videos/movie-${id}.mp4`,
    parent_path: '/media/My Videos',
    format: '.mp4',
    size: 2048,
});

const tenFiles = Array.from({ length: 10 }, (_, index) => buildLargeFile(index + 1));

describe('AnalyticsLargestFiles', () => {
    beforeEach(() => mockedGet.mockReset());

    it('requests page 1 with page size 10 and renders ten rows with translated type', async () => {
        mockedGet.mockResolvedValue({ data: { items: tenFiles } });
        renderWithoutBackend(<AnalyticsLargestFiles />);

        expect(await screen.findByRole('link', { name: 'movie-1.mp4' })).toBeInTheDocument();

        expect(mockedGet).toHaveBeenCalledWith('/files/top-files-by-size', {
            params: { page: 1, page_size: 10 },
        });
        const bodyRows = screen.getAllByRole('row').slice(1);
        expect(bodyRows).toHaveLength(10);
        expect(within(bodyRows[0]!).getByText('FILES_SEARCH_KIND_VIDEO')).toBeInTheDocument();
        expect(within(bodyRows[0]!).getByText('2.0 KB')).toBeInTheDocument();
    });

    it('opens the file and its folder in Files and links to the full largest screen', async () => {
        mockedGet.mockResolvedValue({ data: { items: [buildLargeFile(1)] } });
        renderWithoutBackend(<AnalyticsLargestFiles />);

        expect(await screen.findByRole('link', { name: 'movie-1.mp4' })).toHaveAttribute(
            'href',
            '/files/media/My%20Videos/movie-1.mp4'
        );
        expect(screen.getByRole('link', { name: '/media/My Videos' })).toHaveAttribute(
            'href',
            '/files/media/My%20Videos'
        );
        expect(screen.getByRole('link', { name: 'ANALYTICS_VIEW_ALL' })).toHaveAttribute(
            'href',
            '/analytics/largest'
        );
    });

    it('shows the empty state without zeros or the view all link', async () => {
        mockedGet.mockResolvedValue({ data: { items: [] } });
        renderWithoutBackend(<AnalyticsLargestFiles />);

        expect(await screen.findByText('ANALYTICS_EMPTY')).toBeInTheDocument();
        expect(screen.queryByRole('table')).not.toBeInTheDocument();
        expect(screen.queryByRole('link')).not.toBeInTheDocument();
    });

    it('shows the server message with retry when the request fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Falha nos arquivos' } } });
        renderWithoutBackend(<AnalyticsLargestFiles />);

        expect(await screen.findByText('Falha nos arquivos')).toBeInTheDocument();

        mockedGet.mockResolvedValueOnce({ data: { items: [buildLargeFile(1)] } });
        fireEvent.click(screen.getByRole('button'));

        await waitFor(() =>
            expect(screen.getByRole('link', { name: 'movie-1.mp4' })).toBeInTheDocument()
        );
        expect(screen.queryByText('Falha nos arquivos')).not.toBeInTheDocument();
    });
});
