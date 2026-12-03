import { fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { MemoryRouter } from 'react-router-dom';
import { apiBase } from '@/service';
import AnalyticsReindexAction from './AnalyticsReindexAction';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn(), post: jest.fn() } }));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

const renderAction = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <SnackbarProvider>
                <MemoryRouter>
                    <AnalyticsReindexAction onFinished={jest.fn()} />
                </MemoryRouter>
            </SnackbarProvider>
        </QueryClientProvider>
    );
};

describe('components/analytics/AnalyticsReindexAction', () => {
    it('renders without any service mock and offers an enabled reindex button', () => {
        const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
        render(
            <QueryClientProvider client={client}>
                <SnackbarProvider>
                    <MemoryRouter>
                        <AnalyticsReindexAction onFinished={jest.fn()} />
                    </MemoryRouter>
                </SnackbarProvider>
            </QueryClientProvider>
        );

        expect(screen.getByRole('button', { name: 'ANALYTICS_ACTION_REINDEX' })).toBeEnabled();
    });

    it('shows the task link only after a reindex job is started', async () => {
        (apiBase.post as jest.Mock).mockResolvedValue({ data: { job_id: 42 } });
        (apiBase.get as jest.Mock).mockResolvedValue({
            data: { id: 42, status: 'running', progress: { progress: 10 } },
        });
        renderAction();

        expect(screen.queryByRole('link', { name: 'JOBS_VIEW_TASK' })).toBeNull();

        fireEvent.click(screen.getByRole('button', { name: /ANALYTICS_ACTION_REINDEX/ }));

        const link = await screen.findByRole('link', { name: 'JOBS_VIEW_TASK' });
        expect(link).toHaveAttribute('href', '/jobs/42');
    });
});
