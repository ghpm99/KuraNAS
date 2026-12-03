import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsDuplicatesSummary from './AnalyticsDuplicatesSummary';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;

const summary = { groups: 7, files: 21, reclaimable_size: 2048 };

describe('AnalyticsDuplicatesSummary', () => {
    beforeEach(() => mockedGet.mockReset());

    it('requests the summary and renders groups, files and reclaimable space', async () => {
        mockedGet.mockResolvedValue({ data: summary });
        renderWithoutBackend(<AnalyticsDuplicatesSummary />);

        expect(await screen.findByText('2.0 KB')).toBeInTheDocument();
        expect(screen.getByText('21')).toBeInTheDocument();
        expect(mockedGet).toHaveBeenCalledWith('/analytics/duplicates', { params: undefined });
    });

    it('links the groups count and view all to the duplicates list', async () => {
        mockedGet.mockResolvedValue({ data: summary });
        renderWithoutBackend(<AnalyticsDuplicatesSummary />);

        expect(await screen.findByRole('link', { name: '7' })).toHaveAttribute(
            'href',
            '/analytics/duplicates'
        );
        expect(screen.getByRole('link', { name: 'ANALYTICS_VIEW_ALL' })).toHaveAttribute(
            'href',
            '/analytics/duplicates'
        );
    });

    it('shows the empty state without zeros or links when there are no duplicates', async () => {
        mockedGet.mockResolvedValue({ data: { groups: 0, files: 0, reclaimable_size: 0 } });
        renderWithoutBackend(<AnalyticsDuplicatesSummary />);

        expect(await screen.findByText('ANALYTICS_DUPLICATES_EMPTY')).toBeInTheDocument();
        expect(screen.queryByRole('link')).not.toBeInTheDocument();
        expect(screen.queryByText('0 B')).not.toBeInTheDocument();
    });

    it('shows the server message with retry when the request fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Falha nos duplicados' } } });
        renderWithoutBackend(<AnalyticsDuplicatesSummary />);

        expect(await screen.findByText('Falha nos duplicados')).toBeInTheDocument();

        mockedGet.mockResolvedValueOnce({ data: summary });
        fireEvent.click(screen.getByRole('button'));

        await waitFor(() => expect(screen.getByRole('link', { name: '7' })).toBeInTheDocument());
        expect(screen.queryByText('Falha nos duplicados')).not.toBeInTheDocument();
    });
});
