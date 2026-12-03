import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsDuplicatesPreview from './AnalyticsDuplicatesPreview';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;

const duplicateGroup = {
    signature: 'abc',
    copies: 2,
    size_bytes: 1024,
    reclaimable_size: 1024,
    paths: ['/media/My Videos/a.mp4', '/backup/a.mp4'],
    files: [
        { id: 1, path: '/media/My Videos/a.mp4', updated_at: '2026-01-01T00:00:00Z', tier: 'hot' },
        { id: 2, path: '/backup/a.mp4', updated_at: '2026-01-02T00:00:00Z', tier: 'hot' },
    ],
};

describe('AnalyticsDuplicatesPreview', () => {
    beforeEach(() => mockedGet.mockReset());

    it('requests the first groups with an explicit page size', async () => {
        mockedGet.mockResolvedValue({ data: { items: [duplicateGroup] } });
        renderWithoutBackend(<AnalyticsDuplicatesPreview />);

        expect(await screen.findByText('/backup/a.mp4')).toBeInTheDocument();
        expect(mockedGet).toHaveBeenCalledWith('/analytics/duplicates/groups', {
            params: { page: 1, page_size: 3 },
        });
    });

    it('renders every copy path as a link to the file in Files', async () => {
        mockedGet.mockResolvedValue({ data: { items: [duplicateGroup] } });
        renderWithoutBackend(<AnalyticsDuplicatesPreview />);

        expect(await screen.findByRole('link', { name: '/media/My Videos/a.mp4' })).toHaveAttribute(
            'href',
            '/files/media/My%20Videos/a.mp4'
        );
        expect(screen.getByRole('link', { name: '/backup/a.mp4' })).toHaveAttribute(
            'href',
            '/files/backup/a.mp4'
        );
    });

    it('shows the empty state when there are no groups', async () => {
        mockedGet.mockResolvedValue({ data: { items: [] } });
        renderWithoutBackend(<AnalyticsDuplicatesPreview />);

        expect(await screen.findByText('ANALYTICS_DUPLICATES_EMPTY')).toBeInTheDocument();
        expect(screen.queryByRole('link')).not.toBeInTheDocument();
    });

    it('shows the server message with retry when the request fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Falha nos grupos' } } });
        renderWithoutBackend(<AnalyticsDuplicatesPreview />);

        expect(await screen.findByText('Falha nos grupos')).toBeInTheDocument();

        mockedGet.mockResolvedValueOnce({ data: { items: [duplicateGroup] } });
        fireEvent.click(screen.getByRole('button'));

        await waitFor(() =>
            expect(screen.getByRole('link', { name: '/backup/a.mp4' })).toBeInTheDocument()
        );
        expect(screen.queryByText('Falha nos grupos')).not.toBeInTheDocument();
    });
});
