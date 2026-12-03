import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsExtensionDistribution from './AnalyticsExtensionDistribution';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;

describe('AnalyticsExtensionDistribution', () => {
    beforeEach(() => mockedGet.mockReset());

    it('shows extensions with a dot and the no-extension sentinel translated', async () => {
        mockedGet.mockResolvedValue({
            data: [
                { ext: 'mp4', count: 3, bytes: 2048 },
                { ext: '<none>', count: 2, bytes: 1024 },
            ],
        });
        renderWithoutBackend(<AnalyticsExtensionDistribution />);

        expect(await screen.findByText('.mp4')).toBeInTheDocument();
        expect(screen.getByText('ANALYTICS_NO_EXTENSION')).toBeInTheDocument();
        expect(screen.queryByText('<none>')).not.toBeInTheDocument();
        expect(screen.getByText('2.0 KB')).toBeInTheDocument();
        expect(mockedGet).toHaveBeenCalledWith('/analytics/extensions', { params: undefined });
    });

    it('shows the empty state without zeros', async () => {
        mockedGet.mockResolvedValue({ data: [] });
        renderWithoutBackend(<AnalyticsExtensionDistribution />);

        expect(await screen.findByText('ANALYTICS_EMPTY')).toBeInTheDocument();
        expect(screen.queryByRole('table')).not.toBeInTheDocument();
    });

    it('shows the server message with retry when the request fails', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'Falha nas extensões' } } });
        renderWithoutBackend(<AnalyticsExtensionDistribution />);

        expect(await screen.findByText('Falha nas extensões')).toBeInTheDocument();

        mockedGet.mockResolvedValueOnce({ data: [{ ext: 'pdf', count: 1, bytes: 512 }] });
        fireEvent.click(screen.getByRole('button'));

        await waitFor(() => expect(screen.getByText('.pdf')).toBeInTheDocument());
        expect(screen.queryByText('Falha nas extensões')).not.toBeInTheDocument();
    });
});
