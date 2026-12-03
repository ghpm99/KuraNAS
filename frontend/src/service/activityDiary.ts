import {
    ActivityDiaryData,
    ActivityDiaryEdition,
    ActivityDiaryFormData,
    ActivityDiarySummary,
} from '@/components/providers/activityDiaryProvider/ActivityDiaryContext';
import { Pagination } from '@/types/pagination';
import { apiBase } from '.';

type ActivityDiarySummaryParams = {
    date?: string;
};

export const getActivityDiarySummary = async ({
    date,
}: ActivityDiarySummaryParams = {}): Promise<ActivityDiarySummary> => {
    const response = await apiBase.get<ActivityDiarySummary>('/diary/summary', {
        params: date ? { date } : {},
    });
    return { ...response.data, activities: response.data?.activities ?? [] };
};

type ListActivityDiaryEntriesParams = {
    page?: number;
    pageSize?: number;
    dateFrom?: string;
    dateTo?: string;
};

export const getActivityDiaryEntries = async ({
    page = 1,
    pageSize = 20,
    dateFrom,
    dateTo,
}: ListActivityDiaryEntriesParams = {}): Promise<Pagination<ActivityDiaryData>> => {
    const response = await apiBase.get<Pagination<ActivityDiaryData>>('/diary/', {
        params: {
            page,
            page_size: pageSize,
            ...(dateFrom ? { date_from: dateFrom } : {}),
            ...(dateTo ? { date_to: dateTo } : {}),
        },
    });
    return response.data;
};

export const getActivityDiaryNames = async (searchText: string): Promise<string[]> => {
    const response = await apiBase.get<{ names?: string[] }>('/diary/names', {
        params: { q: searchText },
    });
    return response.data?.names ?? [];
};

export const createActivityDiaryEntry = async (
    form: ActivityDiaryFormData
): Promise<ActivityDiaryData> => {
    const response = await apiBase.post<ActivityDiaryData>('/diary/', {
        name: form.name,
        description: form.description,
    });
    return response.data;
};

export const duplicateActivityDiaryEntry = async (diaryId: number): Promise<ActivityDiaryData> => {
    const response = await apiBase.post<ActivityDiaryData>('/diary/copy', {
        id: diaryId,
    });
    return response.data;
};

export const stopActivityDiaryEntry = async (): Promise<ActivityDiaryData> => {
    const response = await apiBase.post<ActivityDiaryData>('/diary/stop');
    return response.data;
};

export const updateActivityDiaryEntry = async (
    diaryId: number,
    edition: ActivityDiaryEdition
): Promise<ActivityDiaryData> => {
    const response = await apiBase.put<ActivityDiaryData>(`/diary/${diaryId}`, {
        name: edition.name,
        description: edition.description,
        start_time: edition.start_time,
        ended_at: edition.ended_at,
    });
    return response.data;
};

export const deleteActivityDiaryEntry = async (diaryId: number): Promise<void> => {
    await apiBase.delete(`/diary/${diaryId}`);
};
