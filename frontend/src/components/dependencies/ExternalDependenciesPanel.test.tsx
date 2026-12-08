import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ExternalDependenciesPanel from './ExternalDependenciesPanel';

const renderPanel = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <MemoryRouter>
                <ExternalDependenciesPanel />
            </MemoryRouter>
        </QueryClientProvider>
    );
};

describe('components/dependencies/ExternalDependenciesPanel without mocks', () => {
    it('mounts with the backend absent and offers a retry', async () => {
        renderPanel();

        expect(await screen.findByRole('button', { name: 'TRY_AGAIN' })).toBeInTheDocument();
        expect(screen.getByText('ERROR_DEPENDENCIES_STATUS')).toBeInTheDocument();
    });
});
