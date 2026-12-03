import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsTrashIndicator from './AnalyticsTrashIndicator';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;

describe('AnalyticsTrashIndicator', () => {
    beforeEach(() => mockedGet.mockReset());

    it('shows trash count, size and a link to the trash screen', async () => {
        mockedGet.mockResolvedValue({ data: { item_count: 1234, size_bytes: 2048 } });
        renderWithoutBackend(<AnalyticsTrashIndicator />);

        expect(await screen.findByText(/1[.,]234/)).toBeInTheDocument();
        expect(screen.getByText(/2\.0 KB/)).toBeInTheDocument();
        expect(screen.getByRole('link')).toHaveAttribute('href', '/trash');
        expect(mockedGet).toHaveBeenCalledWith('/analytics/trash');
    });

    it('shows the server message with retry and no zeros when the request fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Lixeira indisponível' } } });
        renderWithoutBackend(<AnalyticsTrashIndicator />);

        expect(await screen.findByText('Lixeira indisponível')).toBeInTheDocument();
        expect(screen.queryByText('0')).not.toBeInTheDocument();
        expect(screen.queryByRole('link')).not.toBeInTheDocument();

        mockedGet.mockResolvedValueOnce({ data: { item_count: 5, size_bytes: 512 } });
        fireEvent.click(screen.getByRole('button'));

        await waitFor(() => expect(screen.getByText('5')).toBeInTheDocument());
        expect(screen.queryByText('Lixeira indisponível')).not.toBeInTheDocument();
    });
});
