import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ExternalDependenciesPanel from './ExternalDependenciesPanel';
import { apiBase } from '@/service';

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

    it('survives a payload that is not a list without crashing', async () => {
        const getSpy = jest.spyOn(apiBase, 'get').mockResolvedValue({ data: {} });

        renderPanel();

        await waitFor(() => expect(getSpy).toHaveBeenCalledWith('/configuration/dependencies'));
        expect(screen.queryByText(/undefined|NaN/)).not.toBeInTheDocument();
        getSpy.mockRestore();
    });

    it('survives a dependency that arrives with only its name', async () => {
        const getSpy = jest.spyOn(apiBase, 'get').mockResolvedValue({ data: [{ name: 'ffmpeg' }] });

        renderPanel();

        expect(await screen.findByText('DEPENDENCY_NOT_INSTALLED')).toBeInTheDocument();
        expect(screen.queryByText(/undefined|NaN/)).not.toBeInTheDocument();
        getSpy.mockRestore();
    });
});
