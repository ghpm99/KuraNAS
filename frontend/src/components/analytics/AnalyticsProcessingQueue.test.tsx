import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsProcessingQueue from './AnalyticsProcessingQueue';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;

const processingResponse = {
    metadata_pending: 3,
    metadata_failed: 4,
    thumbnail_pending: 2,
    thumbnail_failed: 0,
    recurring_timeouts: 7,
};

describe('AnalyticsProcessingQueue', () => {
    beforeEach(() => mockedGet.mockReset());

    it('shows pending and failed per task and the recurring timeouts', async () => {
        mockedGet.mockResolvedValue({ data: processingResponse });
        renderWithoutBackend(<AnalyticsProcessingQueue />);

        expect(await screen.findByText('ANALYTICS_METADATA_LABEL')).toBeInTheDocument();
        expect(screen.getByText('ANALYTICS_THUMBNAIL_LABEL')).toBeInTheDocument();
        expect(screen.getByText('3')).toBeInTheDocument();
        expect(screen.getByText('2')).toBeInTheDocument();
        expect(screen.getByText(/ANALYTICS_RECURRING_TIMEOUTS/)).toHaveTextContent(': 7');
        expect(mockedGet).toHaveBeenCalledWith('/analytics/processing');
    });

    it('links non-zero failed counts to the failures block with the stage and keeps zero as text', async () => {
        mockedGet.mockResolvedValue({ data: processingResponse });
        renderWithoutBackend(<AnalyticsProcessingQueue />);

        const failedLink = await screen.findByRole('link', { name: '4' });

        expect(failedLink).toHaveAttribute(
            'href',
            '/analytics/library?stage=metadata#processing-failures'
        );
        expect(screen.getAllByRole('link')).toHaveLength(1);
        expect(screen.getByText('0')).toBeInTheDocument();
    });

    it('shows the server message with retry when the request fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Falha na fila' } } });
        renderWithoutBackend(<AnalyticsProcessingQueue />);

        expect(await screen.findByText('Falha na fila')).toBeInTheDocument();

        mockedGet.mockResolvedValueOnce({ data: processingResponse });
        fireEvent.click(screen.getByRole('button'));

        await waitFor(() =>
            expect(screen.getByText('ANALYTICS_METADATA_LABEL')).toBeInTheDocument()
        );
        expect(screen.queryByText('Falha na fila')).not.toBeInTheDocument();
    });
});
