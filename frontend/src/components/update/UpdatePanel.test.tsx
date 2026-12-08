import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import UpdatePanel from './UpdatePanel';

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
});
