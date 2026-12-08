import { render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import { apiBase } from '@/service';
import DownloadsScreen from './DownloadsScreen';

const renderScreen = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <MemoryRouter>
                <DownloadsScreen />
            </MemoryRouter>
        </QueryClientProvider>
    );
};

describe('DownloadsScreen without service mocks', () => {
    afterEach(() => {
        jest.restoreAllMocks();
    });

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

    it('shows the error state with retry, never the empty state, when the payload is not a list', async () => {
        jest.spyOn(apiBase, 'get').mockResolvedValue({ data: {} });

        renderScreen();

        expect(await screen.findByText('DOWNLOADS_RETRY')).toBeInTheDocument();
        expect(screen.queryByText('DOWNLOADS_EMPTY_TITLE')).not.toBeInTheDocument();
    });

    it('renders an item that arrives with only id, name and platform', async () => {
        jest.spyOn(apiBase, 'get').mockResolvedValue({
            data: [{ id: 'unknown-app', name: 'Unknown App', platform: 'desktop' }],
        });

        renderScreen();

        expect(await screen.findByText('Unknown App')).toBeInTheDocument();
        expect(screen.queryByText(/undefined/)).not.toBeInTheDocument();
        expect(screen.queryByText(/NaN/)).not.toBeInTheDocument();
    });
});
