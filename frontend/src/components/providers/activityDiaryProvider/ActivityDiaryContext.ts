import { Optional } from '@/types/optional';
import { Pagination } from '@/types/pagination';
import { ChangeEvent, createContext, FormEvent, useContext } from 'react';

export type ActivityDiaryFormData = {
    name: string;
    description?: string;
};

export type ActivityDiaryData = {
    id: number;
    name: string;
    description: string;
    start_time: string;
    end_time: Optional<string>;
    ended_at: string | null;
    duration: number | undefined;
};

export type ActivityDiaryEdition = {
    name: string;
    description: string;
    start_time: string;
    ended_at: string | null;
};

export type ActivityTimeSpent = {
    name: string;
    duration_seconds: number;
    occurrences: number;
};

export type ActivityDiarySummary = {
    date: string;
    total_activities: number;
    total_time_spent_seconds: number;
    activities: ActivityTimeSpent[];
    longest_activity?: {
        name: string;
        duration_seconds: number;
        duration_formatted: string;
    };
};

export type ActivityDiaryResponse = {
    summary: ActivityDiarySummary | undefined;
    entries: Pagination<ActivityDiaryData>;
};

export type messageType = 'success' | 'error' | 'info';

export type ActivityDiaryType = {
    form: ActivityDiaryFormData;
    handleSubmit: (e: FormEvent) => void;
    handleNameChange: (activityName: string) => void;
    handleDescriptionChange: (e: ChangeEvent<HTMLTextAreaElement>) => void;
    loading: boolean;
    message?: { text: string; type: messageType };
    error?: string;
    isSummaryLoading?: boolean;
    hasSummaryError?: boolean;
    summaryErrorMessage?: string;
    retrySummary?: () => void;
    reloadDiary?: () => void;
    data: ActivityDiaryResponse | null;
    getCurrentDuration: (dateString: string) => number;
    currentTime: Date;
    copyActivity: (activity: ActivityDiaryData) => void;
    deleteActivity?: (activity: ActivityDiaryData) => void;
    deletingActivityId?: number;
    editActivity?: (activityId: number, edition: ActivityDiaryEdition) => Promise<void>;
    isEditingActivity?: boolean;
    runningActivity?: ActivityDiaryData;
    stopRunningActivity?: () => void;
    isStoppingActivity?: boolean;
    selectedDay?: string;
    isShowingToday?: boolean;
    showPreviousDay?: () => void;
    showNextDay?: () => void;
    showToday?: () => void;
    isEntriesLoading?: boolean;
    hasEntriesError?: boolean;
    entriesErrorMessage?: string;
    hasMoreEntries?: boolean;
    isFetchingMoreEntries?: boolean;
    isEntriesNextPageError?: boolean;
    loadMoreEntries?: () => void;
    reloadEntries?: () => void;
};

const ActivityDiaryContext = createContext<ActivityDiaryType | undefined>(undefined);

export const ActivityDiaryContextProvider = ActivityDiaryContext.Provider;

export const useActivityDiary = () => {
    const context = useContext(ActivityDiaryContext);
    if (!context) {
        throw new Error('useActivityDiary must be used within a ActivityDiaryProvider');
    }

    return context;
};
