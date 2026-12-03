jest.mock('./index', () => ({
    apiBase: {
        get: jest.fn(),
        post: jest.fn(),
        put: jest.fn(),
        delete: jest.fn(),
    },
}));

import { apiBase } from './index';
import {
    getActivityDiarySummary,
    getActivityDiaryEntries,
    createActivityDiaryEntry,
    duplicateActivityDiaryEntry,
    getActivityDiaryNames,
    stopActivityDiaryEntry,
    updateActivityDiaryEntry,
    deleteActivityDiaryEntry,
} from './activityDiary';

const mockedApi = apiBase as unknown as {
    get: jest.Mock;
    post: jest.Mock;
    put: jest.Mock;
    delete: jest.Mock;
};

describe('service/activityDiary', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it.each([
        {
            name: 'gets activity diary summary',
            fn: () => getActivityDiarySummary(),
            method: 'get' as const,
            url: '/diary/summary',
            payload: { params: {} },
            response: { total_activities: 1, activities: [{ name: 'A', duration_seconds: 5, occurrences: 1 }] },
        },
        {
            name: 'gets activity diary entries',
            fn: () => getActivityDiaryEntries(),
            method: 'get' as const,
            url: '/diary/',
            payload: { params: { page: 1, page_size: 20 } },
            response: { items: [{ id: 1, name: 'Entry 1' }], total: 1 },
        },
        {
            name: 'creates activity diary entry',
            fn: () => createActivityDiaryEntry({ name: 'Workout', description: 'Leg day' }),
            method: 'post' as const,
            url: '/diary/',
            payload: { name: 'Workout', description: 'Leg day' },
            response: { id: 1, name: 'Workout', description: 'Leg day' },
        },
        {
            name: 'duplicates activity diary entry',
            fn: () => duplicateActivityDiaryEntry(1),
            method: 'post' as const,
            url: '/diary/copy',
            payload: { id: 1 },
            response: { id: 2, name: 'Workout copy' },
        },
    ])('$name', async ({ fn, method, url, payload, response }) => {
        mockedApi[method].mockResolvedValue({ data: response });

        const result = await fn();

        if (payload) {
            expect(mockedApi[method]).toHaveBeenCalledWith(url, payload);
        } else {
            expect(mockedApi[method]).toHaveBeenCalledWith(url);
        }
        expect(result).toEqual(response);
    });

    it('sends the requested page and page size to the diary list', async () => {
        mockedApi.get.mockResolvedValue({ data: { items: [] } });

        await getActivityDiaryEntries({ page: 3, pageSize: 10 });

        expect(mockedApi.get).toHaveBeenCalledWith('/diary/', {
            params: { page: 3, page_size: 10 },
        });
    });

    it('asks the summary of the selected day', async () => {
        mockedApi.get.mockResolvedValue({ data: { activities: [] } });

        await getActivityDiarySummary({ date: '2026-12-02' });

        expect(mockedApi.get).toHaveBeenCalledWith('/diary/summary', { params: { date: '2026-12-02' } });
    });

    it('fills a missing activities list in the summary', async () => {
        mockedApi.get.mockResolvedValue({ data: { total_activities: 0 } });

        const summary = await getActivityDiarySummary();

        expect(summary.activities).toEqual([]);
    });

    it('filters the diary list by day', async () => {
        mockedApi.get.mockResolvedValue({ data: { items: [] } });

        await getActivityDiaryEntries({ page: 2, pageSize: 20, dateFrom: '2026-12-01', dateTo: '2026-12-03' });

        expect(mockedApi.get).toHaveBeenCalledWith('/diary/', {
            params: { page: 2, page_size: 20, date_from: '2026-12-01', date_to: '2026-12-03' },
        });
    });

    it('asks the recent activity names and tolerates a missing list', async () => {
        mockedApi.get.mockResolvedValueOnce({ data: { names: ['Estudo'] } }).mockResolvedValueOnce({ data: {} });

        await expect(getActivityDiaryNames('est')).resolves.toEqual(['Estudo']);
        await expect(getActivityDiaryNames('')).resolves.toEqual([]);
        expect(mockedApi.get).toHaveBeenCalledWith('/diary/names', { params: { q: 'est' } });
    });

    it('stops the running activity without a body', async () => {
        mockedApi.post.mockResolvedValue({ data: { id: 4 } });

        await stopActivityDiaryEntry();

        expect(mockedApi.post).toHaveBeenCalledWith('/diary/stop');
    });

    it('sends every edited field as JSON to the activity', async () => {
        mockedApi.put.mockResolvedValue({ data: { id: 7 } });

        await updateActivityDiaryEntry(7, {
            name: 'Estudo',
            description: 'Go',
            start_time: '2026-12-03T09:00:00-03:00',
            ended_at: null,
        });

        expect(mockedApi.put).toHaveBeenCalledWith('/diary/7', {
            name: 'Estudo',
            description: 'Go',
            start_time: '2026-12-03T09:00:00-03:00',
            ended_at: null,
        });
    });

    it('deletes the activity by id', async () => {
        mockedApi.delete.mockResolvedValue({ status: 204 });

        await deleteActivityDiaryEntry(7);

        expect(mockedApi.delete).toHaveBeenCalledWith('/diary/7');
    });
});
