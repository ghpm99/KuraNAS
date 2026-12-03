import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import ActivityDiaryProvider from '@/components/providers/activityDiaryProvider';
import RunningActivity from './RunningActivity';
import { apiBase } from '@/service';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), post: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; post: jest.Mock };

const runningEntry = {
    id: 7,
    name: 'Estudar Go',
    description: 'Capítulo 3',
    start_time: '2026-01-01T10:00:00Z',
    ended_at: null,
};

const mockDiaryList = (items: unknown[]) => {
    mockedApi.get.mockImplementation((url: string) => {
        if (url === '/diary/summary') return Promise.resolve({ data: { total_activities: 0 } });
        return Promise.resolve({ data: { items, pagination: { page: 1, has_next: false } } });
    });
};

const renderRunningActivity = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <SnackbarProvider>
                <ActivityDiaryProvider>
                    <RunningActivity />
                </ActivityDiaryProvider>
            </SnackbarProvider>
        </QueryClientProvider>
    );
};

describe('components/activityDiary/RunningActivity (seam)', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('shows the running activity and stops it optimistically with POST /diary/stop', async () => {
        mockDiaryList([runningEntry]);
        mockedApi.post.mockResolvedValue({ data: { ...runningEntry, ended_at: '2026-01-01T11:00:00Z' } });
        renderRunningActivity();

        expect(await screen.findByText('Estudar Go')).toBeInTheDocument();
        mockDiaryList([{ ...runningEntry, ended_at: '2026-01-01T11:00:00Z' }]);
        fireEvent.click(screen.getByText('ACTIVITY_STOP'));

        await waitFor(() => expect(screen.queryByText('Estudar Go')).not.toBeInTheDocument());
        expect(mockedApi.post).toHaveBeenCalledTimes(1);
        expect(mockedApi.post).toHaveBeenCalledWith('/diary/stop');
        expect(await screen.findByText('ACTIVITY_STOP_SUCCESS')).toBeInTheDocument();
    });

    it('restores the activity and shows the server message when stopping fails', async () => {
        mockDiaryList([runningEntry]);
        mockedApi.post.mockRejectedValue({
            response: { data: { error: 'Não há atividade em andamento para encerrar' } },
        });
        renderRunningActivity();

        await screen.findByText('Estudar Go');
        fireEvent.click(screen.getByText('ACTIVITY_STOP'));

        expect(
            await screen.findByText('Não há atividade em andamento para encerrar')
        ).toBeInTheDocument();
        expect(await screen.findByText('Estudar Go')).toBeInTheDocument();
    });

    it('shows no running activity when the latest entry already ended', async () => {
        mockDiaryList([{ ...runningEntry, ended_at: '2026-01-01T11:00:00Z' }]);
        renderRunningActivity();

        expect(await screen.findByText('ACTIVITY_NONE_RUNNING')).toBeInTheDocument();
        expect(screen.queryByText('Estudar Go')).not.toBeInTheDocument();
    });

    it('shows no running activity when the payload has no ended_at', async () => {
        const { ended_at: _omitted, ...entryWithoutEndedAt } = runningEntry;
        mockDiaryList([entryWithoutEndedAt]);
        renderRunningActivity();

        expect(await screen.findByText('ACTIVITY_NONE_RUNNING')).toBeInTheDocument();
        expect(screen.queryByText('Estudar Go')).not.toBeInTheDocument();
    });
});
