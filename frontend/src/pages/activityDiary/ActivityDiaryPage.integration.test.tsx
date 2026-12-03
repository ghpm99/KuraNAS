import { toDiaryDayKey } from '@/components/providers/activityDiaryProvider/diaryDay';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import ActivityDiaryPage from '.';
import { apiBase } from '@/service';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), post: jest.fn() },
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; post: jest.Mock };

const buildEntry = (id: number) => ({
    id,
    name: `Atividade ${id}`,
    description: '',
    start_time: '2026-06-01T10:00:00Z',
    end_time: { HasValue: true, Value: '2026-06-01T11:00:00Z' },
    duration: 3600,
});

const renderPage = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <SnackbarProvider>
                <ActivityDiaryPage />
            </SnackbarProvider>
        </QueryClientProvider>
    );
};

const today = toDiaryDayKey(new Date());

describe('pages/activityDiary (page layout and pagination)', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('renders the single h1 and an error state when the backend is absent', async () => {
        mockedApi.get.mockRejectedValue({ response: { data: { error: 'servidor fora do ar' } } });

        renderPage();

        expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1);
        expect(await screen.findAllByText('servidor fora do ar')).toHaveLength(2);
        expect(screen.getByText('ACTIVITY_DIARY_SUMMARY_LOAD_ERROR')).toBeInTheDocument();
        expect(screen.getByText('ACTIVITY_DIARY_LOAD_ERROR')).toBeInTheDocument();
    });

    it('shows the summary error with the server message and retries only the summary', async () => {
        let summaryAttempts = 0;
        mockedApi.get.mockImplementation((url: string) => {
            if (url === '/diary/summary') {
                summaryAttempts += 1;
                return summaryAttempts === 1
                    ? Promise.reject({ response: { data: { error: 'resumo indisponível' } } })
                    : Promise.resolve({ data: { total_activities: 3, activities: [] } });
            }
            return Promise.resolve({ data: { items: [], pagination: { has_next: false } } });
        });
        renderPage();

        expect(await screen.findByText('resumo indisponível')).toBeInTheDocument();
        expect(screen.getByPlaceholderText('ACTIVITY_NAME_PLACEHOLDER')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'TRY_AGAIN' }));

        await waitFor(() =>
            expect(screen.queryByText('resumo indisponível')).not.toBeInTheDocument()
        );
        expect(screen.getByText('3')).toBeInTheDocument();
    });

    it('reloads the summary, the list and the running activity from the header button', async () => {
        mockedApi.get.mockImplementation((url: string) =>
            url === '/diary/summary'
                ? Promise.resolve({ data: { total_activities: 0, activities: [] } })
                : Promise.resolve({ data: { items: [], pagination: { has_next: false } } })
        );
        renderPage();
        await waitFor(() =>
            expect(mockedApi.get).toHaveBeenCalledWith('/diary/summary', expect.anything())
        );
        const requestsBeforeReload = mockedApi.get.mock.calls.length;

        fireEvent.click(screen.getByRole('button', { name: 'ACTIVITY_DIARY_RELOAD' }));

        await waitFor(() =>
            expect(mockedApi.get.mock.calls.length).toBeGreaterThanOrEqual(requestsBeforeReload + 3)
        );
        const reloadedUrls = mockedApi.get.mock.calls
            .slice(requestsBeforeReload)
            .map(([url]) => url);
        expect(reloadedUrls).toEqual(expect.arrayContaining(['/diary/summary', '/diary/']));
    });

    it('shows the server message when adding an activity fails', async () => {
        mockedApi.get.mockImplementation((url: string) =>
            url === '/diary/summary'
                ? Promise.resolve({ data: { total_activities: 0, activities: [] } })
                : Promise.resolve({ data: { items: [], pagination: { has_next: false } } })
        );
        mockedApi.post.mockRejectedValue({
            response: { data: { error: 'O nome da atividade pode ter no máximo 200 caracteres' } },
        });
        renderPage();

        fireEvent.change(screen.getByPlaceholderText('ACTIVITY_NAME_PLACEHOLDER'), {
            target: { value: 'Treino' },
        });
        fireEvent.click(screen.getByText('ADD_ACTIVITY'));

        expect(
            await screen.findByText('O nome da atividade pode ter no máximo 200 caracteres')
        ).toBeInTheDocument();
    });

    it('requests the first page with page_size and loads the next page on demand', async () => {
        mockedApi.get.mockImplementation((url: string, config?: { params?: { page: number } }) => {
            if (url === '/diary/summary') return Promise.resolve({ data: { total_activities: 0 } });
            const page = config?.params?.page ?? 1;
            return Promise.resolve({
                data: {
                    items: [buildEntry(page)],
                    pagination: { page, page_size: 20, has_next: page === 1, has_prev: page > 1 },
                },
            });
        });

        renderPage();
        await screen.findByText('Atividade 1');
        expect(mockedApi.get).toHaveBeenCalledWith('/diary/', {
            params: { page: 1, page_size: 20, date_from: today, date_to: today },
        });

        fireEvent.click(screen.getByRole('button', { name: 'LOAD_MORE' }));

        await screen.findByText('Atividade 2');
        expect(mockedApi.get).toHaveBeenCalledWith('/diary/', {
            params: { page: 2, page_size: 20, date_from: today, date_to: today },
        });
        await waitFor(() => expect(screen.queryByRole('button', { name: 'LOAD_MORE' })).toBeNull());
    });
});
