import { fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import AnalyticsToolbar from './AnalyticsToolbar';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

const renderToolbar = (route = '/analytics', queryClient = new QueryClient()) =>
    render(
        <QueryClientProvider client={queryClient}>
            <MemoryRouter initialEntries={[route]}>
                <AnalyticsToolbar />
            </MemoryRouter>
        </QueryClientProvider>
    );

describe('AnalyticsToolbar', () => {
    it('shows the period read from the URL', () => {
        renderToolbar('/analytics?period=30d');

        expect(screen.getByRole('combobox')).toHaveTextContent('30d');
    });

    it('falls back to the default period without a period in the URL', () => {
        renderToolbar();

        expect(screen.getByRole('combobox')).toHaveTextContent('7d');
    });

    it('renders all period menu items', () => {
        renderToolbar();

        fireEvent.mouseDown(screen.getByRole('combobox'));

        expect(screen.getByRole('option', { name: '24h' })).toBeInTheDocument();
        expect(screen.getByRole('option', { name: '7d' })).toBeInTheDocument();
        expect(screen.getByRole('option', { name: '30d' })).toBeInTheDocument();
        expect(screen.getByRole('option', { name: '90d' })).toBeInTheDocument();
    });

    it('writes the chosen period back to the URL', () => {
        renderToolbar();

        fireEvent.mouseDown(screen.getByRole('combobox'));
        fireEvent.click(screen.getByRole('option', { name: '90d' }));

        expect(screen.getByRole('combobox')).toHaveTextContent('90d');
    });

    it('invalidates the analytics queries when the refresh button is clicked', () => {
        const queryClient = new QueryClient();
        const invalidateQueries = jest.spyOn(queryClient, 'invalidateQueries');
        renderToolbar('/analytics', queryClient);

        fireEvent.click(screen.getByRole('button', { name: 'ANALYTICS_REFRESH' }));

        expect(invalidateQueries).toHaveBeenCalledWith({
            queryKey: ['analytics'],
            refetchType: 'active',
        });
    });
});
