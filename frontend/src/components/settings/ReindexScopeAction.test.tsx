import { fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { MemoryRouter } from 'react-router-dom';
import { apiBase } from '@/service';
import ReindexScopeAction from './ReindexScopeAction';

const renderAction = () =>
    render(
        <QueryClientProvider client={new QueryClient()}>
            <SnackbarProvider>
                <MemoryRouter>
                    <ReindexScopeAction
                        scope={{ scope: 'all' }}
                        actionLabelKey="SETTINGS_REINDEX_ALL"
                        confirmTitleKey="SETTINGS_REINDEX_ALL_TITLE"
                        confirmMessageKey="SETTINGS_REINDEX_ALL_MESSAGE"
                    />
                </MemoryRouter>
            </SnackbarProvider>
        </QueryClientProvider>
    );

jest.mock('@/service', () => ({ apiBase: { get: jest.fn(), post: jest.fn() } }));

describe('components/settings/ReindexScopeAction', () => {
    it('renders the action enabled and no dialog without any mock', () => {
        renderAction();

        expect(screen.getByRole('button', { name: 'SETTINGS_REINDEX_ALL' })).toBeEnabled();
        expect(screen.queryByText('SETTINGS_REINDEX_ALL_MESSAGE')).not.toBeInTheDocument();
    });

    it('closes the dialog on cancel', async () => {
        renderAction();

        fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_REINDEX_ALL' }));
        expect(screen.getByText('SETTINGS_REINDEX_ALL_MESSAGE')).toBeInTheDocument();
        fireEvent.click(screen.getByText('ACTION_CANCEL'));

        expect(await screen.findByRole('button', { name: 'SETTINGS_REINDEX_ALL' })).toBeEnabled();
    });

    it('shows the task link only after the reindex job is started', async () => {
        (apiBase.post as jest.Mock).mockResolvedValue({ data: { job_id: 7 } });
        (apiBase.get as jest.Mock).mockResolvedValue({
            data: { id: 7, status: 'running', progress: { progress: 10 } },
        });
        renderAction();

        expect(screen.queryByRole('link', { name: 'JOBS_VIEW_TASK' })).toBeNull();

        fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_REINDEX_ALL' }));
        fireEvent.click(screen.getByText('SETTINGS_REINDEX_CONFIRM'));

        const link = await screen.findByRole('link', { name: 'JOBS_VIEW_TASK' });
        expect(link).toHaveAttribute('href', '/jobs/7');
    });
});
