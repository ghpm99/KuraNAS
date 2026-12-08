import { render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import DownloadsScreen from './DownloadsScreen';

describe('DownloadsScreen without service mocks', () => {
    it('mounts and shows the error state with retry when the backend is absent', async () => {
        const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
        render(
            <QueryClientProvider client={client}>
                <MemoryRouter>
                    <DownloadsScreen />
                </MemoryRouter>
            </QueryClientProvider>
        );

        expect(screen.getByText('DOWNLOADS_PAGE_TITLE')).toBeInTheDocument();
        await waitFor(() => expect(screen.getByText('DOWNLOADS_RETRY')).toBeInTheDocument(), {
            timeout: 5000,
        });
    });
});
