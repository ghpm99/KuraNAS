import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import ActivityDiaryProvider from '@/components/providers/activityDiaryProvider';
import ActivitySummary from '@/components/activityDiary/ActivitySummary';
import { apiBase } from '@/service';
import DaySelector from './DaySelector';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, variables?: Record<string, unknown>) =>
            variables ? `${key}:${JSON.stringify(variables)}` : key,
    }),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock };

const busyDaySummary = {
    total_activities: 3,
    total_time_spent_seconds: 5400,
    activities: [
        { name: 'Estudar Go', duration_seconds: 3600, occurrences: 2 },
        { name: 'Leitura', duration_seconds: 1800, occurrences: 1 },
    ],
};

const mockDiaryApi = () => {
    mockedApi.get.mockImplementation((url: string, config?: { params?: { date?: string } }) => {
        if (url === '/diary/summary') {
            const summary =
                config?.params?.date === '2026-03-10'
                    ? busyDaySummary
                    : { total_activities: 0, total_time_spent_seconds: 0, activities: [] };
            return Promise.resolve({ data: summary });
        }
        return Promise.resolve({ data: { items: [], pagination: { page: 1, has_next: false } } });
    });
};

const renderDiaryDay = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <SnackbarProvider>
                <ActivityDiaryProvider>
                    <DaySelector />
                    <ActivitySummary />
                </ActivityDiaryProvider>
            </SnackbarProvider>
        </QueryClientProvider>
    );
};

describe('components/activityDiary/DaySelector (seam)', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        jest.useFakeTimers({ advanceTimers: true });
        jest.setSystemTime(new Date(2026, 2, 11, 12, 0, 0));
        mockDiaryApi();
    });

    afterEach(() => {
        jest.useRealTimers();
    });

    it('requests the summary and the list of today on mount', async () => {
        renderDiaryDay();

        await waitFor(() =>
            expect(mockedApi.get).toHaveBeenCalledWith('/diary/summary', {
                params: { date: '2026-03-11' },
            })
        );
        expect(mockedApi.get).toHaveBeenCalledWith('/diary/', {
            params: { page: 1, page_size: 20, date_from: '2026-03-11', date_to: '2026-03-11' },
        });
        expect(screen.getByText('ACTIVITY_DIARY_TODAY')).toBeInTheDocument();
        expect(await screen.findByText('ACTIVITY_SUMMARY_EMPTY_DAY')).toBeInTheDocument();
    });

    it('goes to the previous day, shows its per-activity time and returns to today', async () => {
        renderDiaryDay();
        await screen.findByText('ACTIVITY_SUMMARY_EMPTY_DAY');

        fireEvent.click(screen.getByLabelText('ACTIVITY_DIARY_PREVIOUS_DAY'));

        await waitFor(() =>
            expect(mockedApi.get).toHaveBeenCalledWith('/diary/summary', {
                params: { date: '2026-03-10' },
            })
        );
        expect(mockedApi.get).toHaveBeenCalledWith('/diary/', {
            params: { page: 1, page_size: 20, date_from: '2026-03-10', date_to: '2026-03-10' },
        });
        expect(screen.queryByText('ACTIVITY_DIARY_TODAY')).not.toBeInTheDocument();
        expect(screen.getByLabelText('ACTIVITY_DIARY_NEXT_DAY')).toBeEnabled();
        expect(await screen.findByText('Estudar Go')).toBeInTheDocument();
        expect(screen.getByText('Leitura')).toBeInTheDocument();
        expect(screen.getByText(/ACTIVITY_OCCURRENCES:\{"count":"2"\}/)).toBeInTheDocument();
        expect(screen.queryByText(/ACTIVITY_OCCURRENCES:\{"count":"1"\}/)).not.toBeInTheDocument();

        fireEvent.click(screen.getByText('ACTIVITY_DIARY_GO_TO_TODAY'));

        expect(await screen.findByText('ACTIVITY_DIARY_TODAY')).toBeInTheDocument();
        expect(screen.getByLabelText('ACTIVITY_DIARY_NEXT_DAY')).toBeDisabled();
        expect(await screen.findByText('ACTIVITY_SUMMARY_EMPTY_DAY')).toBeInTheDocument();
    });

    it('moves forward one day from a past day until today', async () => {
        renderDiaryDay();
        await screen.findByText('ACTIVITY_SUMMARY_EMPTY_DAY');

        fireEvent.click(screen.getByLabelText('ACTIVITY_DIARY_PREVIOUS_DAY'));
        fireEvent.click(screen.getByLabelText('ACTIVITY_DIARY_NEXT_DAY'));

        expect(await screen.findByText('ACTIVITY_DIARY_TODAY')).toBeInTheDocument();
        expect(screen.getByLabelText('ACTIVITY_DIARY_NEXT_DAY')).toBeDisabled();
    });
});
