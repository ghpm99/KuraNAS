import { render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import UpdatePanel from './UpdatePanel';
import { apiBase } from '@/service';

describe('components/update/UpdatePanel without mocks', () => {
    it('mounts with the backend absent and offers a retry', async () => {
        const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });

        render(
            <QueryClientProvider client={client}>
                <UpdatePanel />
            </QueryClientProvider>
        );

        expect(await screen.findByRole('button', { name: 'TRY_AGAIN' })).toBeInTheDocument();
        expect(screen.getByText('ERROR_UPDATE_STATUS')).toBeInTheDocument();
    });

    it('survives an empty status payload without showing undefined or crashing', async () => {
        const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
        const getSpy = jest.spyOn(apiBase, 'get').mockResolvedValue({ data: {} });

        render(
            <QueryClientProvider client={client}>
                <UpdatePanel />
            </QueryClientProvider>
        );

        await waitFor(() => expect(getSpy).toHaveBeenCalledWith('/update/status'));
        expect(await screen.findByText('UPDATE_PANEL_UP_TO_DATE')).toBeInTheDocument();
        expect(screen.queryByText(/undefined|NaN/)).not.toBeInTheDocument();
        getSpy.mockRestore();
    });
});
