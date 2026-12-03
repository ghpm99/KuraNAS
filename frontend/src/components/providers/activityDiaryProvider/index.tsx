import {
    InfiniteData,
    useInfiniteQuery,
    useMutation,
    useQuery,
    useQueryClient,
} from '@tanstack/react-query';
import {
    ChangeEvent,
    FormEvent,
    useCallback,
    useEffect,
    useMemo,
    useReducer,
    useState,
} from 'react';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import useRetryFailedPage from '@/shared/hooks/useRetryFailedPage';
import useI18n from '@/components/i18n/provider/i18nContext';
import {
    createActivityDiaryEntry,
    deleteActivityDiaryEntry,
    duplicateActivityDiaryEntry,
    getActivityDiaryEntries,
    getActivityDiarySummary,
    stopActivityDiaryEntry,
    updateActivityDiaryEntry,
} from '@/service/activityDiary';
import {
    ActivityDiaryContextProvider,
    ActivityDiaryData,
    ActivityDiaryEdition,
    ActivityDiaryFormData,
    ActivityDiaryType,
    messageType,
} from './ActivityDiaryContext';
import { findActivityFormErrorKey } from './activityFormValidation';
import { useSnackbar } from 'notistack';
import { shiftDiaryDay, toDiaryDayKey } from './diaryDay';

const DIARY_PAGE_SIZE = 20;
const RUNNING_ACTIVITY_QUERY_KEY = ['activity-diary-running'];
const LIST_QUERY_KEY = ['activity-diary-list'];
const SUMMARY_QUERY_KEY = ['activity-diary-summary'];

type DiaryEntriesPage = Awaited<ReturnType<typeof getActivityDiaryEntries>> | undefined;
type DiaryListPages = InfiniteData<DiaryEntriesPage>;

const removeEntryFromPage = (page: DiaryEntriesPage, entryId: number): DiaryEntriesPage =>
    page?.items ? { ...page, items: page.items.filter((entry) => entry.id !== entryId) } : page;

const findRunningActivity = (page: DiaryEntriesPage): ActivityDiaryData | undefined => {
    const latestEntry = page?.items?.[0];
    return latestEntry && latestEntry.ended_at === null ? latestEntry : undefined;
};

const initialFormState: ActivityDiaryFormData = {
    name: '',
    description: '',
};

export type FormAction =
    | { type: 'SET_NAME'; payload: string }
    | { type: 'SET_DESCRIPTION'; payload: string }
    | { type: 'RESET' };

const reducerFormData = (
    state: ActivityDiaryFormData,
    action: FormAction
): ActivityDiaryFormData => {
    switch (action.type) {
        case 'SET_NAME':
            return { ...state, name: action.payload };
        case 'SET_DESCRIPTION':
            return { ...state, description: action.payload };
        case 'RESET':
            return initialFormState;
        default:
            throw new Error(`Unknown action: ${action}`);
    }
};

const ActivityDiaryProvider = ({ children }: { children: React.ReactNode }) => {
    const [currentTime, setCurrentTime] = useState(new Date());
    const [selectedDay, setSelectedDay] = useState(() => toDiaryDayKey(new Date()));
    const [formData, setFormData] = useReducer(reducerFormData, initialFormState);
    const [message, setMessage] = useState<{ text: string; type: messageType } | undefined>(
        undefined
    );
    const { enqueueSnackbar } = useSnackbar();
    const { t } = useI18n();
    const queryClient = useQueryClient();

    const {
        data: summaryData,
        error: summaryError,
        isLoading: isSummaryLoading,
        refetch: refetchSummary,
    } = useQuery({
        queryKey: [...SUMMARY_QUERY_KEY, selectedDay],
        queryFn: () => getActivityDiarySummary({ date: selectedDay }),
    });

    const {
        data: diaryPages,
        error,
        isLoading: isEntriesLoading,
        hasNextPage: hasMoreEntries,
        isFetchingNextPage: isFetchingMoreEntries,
        isFetchNextPageError,
        fetchNextPage,
        refetch: refetchList,
    } = useInfiniteQuery({
        queryKey: [...LIST_QUERY_KEY, selectedDay],
        queryFn: ({ pageParam }) =>
            getActivityDiaryEntries({
                page: pageParam,
                pageSize: DIARY_PAGE_SIZE,
                dateFrom: selectedDay,
                dateTo: selectedDay,
            }),
        initialPageParam: 1,
        getNextPageParam: (lastPage) =>
            lastPage?.pagination?.has_next ? lastPage.pagination.page + 1 : undefined,
    });

    const { data: runningPage } = useQuery({
        queryKey: RUNNING_ACTIVITY_QUERY_KEY,
        queryFn: () => getActivityDiaryEntries({ page: 1, pageSize: 1 }),
    });

    const todayKey = toDiaryDayKey(currentTime);
    const isShowingToday = selectedDay === todayKey;

    const showPreviousDay = useCallback(() => {
        setSelectedDay((day) => shiftDiaryDay(day, -1));
    }, []);

    const showNextDay = useCallback(() => {
        setSelectedDay((day) => (day >= todayKey ? day : shiftDiaryDay(day, 1)));
    }, [todayKey]);

    const showToday = useCallback(() => {
        setSelectedDay(todayKey);
    }, [todayKey]);

    const runningActivity = useMemo(() => findRunningActivity(runningPage), [runningPage]);

    const diaryData = useMemo(() => {
        const loadedPages = diaryPages?.pages ?? [];
        const lastPage = loadedPages[loadedPages.length - 1];
        if (!lastPage) return undefined;
        return {
            items: loadedPages.flatMap((page) => page?.items ?? []),
            pagination: lastPage.pagination,
        };
    }, [diaryPages]);

    const loadMoreEntries = useCallback(() => {
        void fetchNextPage();
    }, [fetchNextPage]);

    const reloadEntries = useRetryFailedPage({
        isFetchNextPageError,
        fetchNextPage,
        refetch: refetchList,
    });

    const createDiaryMutation = useMutation({
        mutationFn: (form: ActivityDiaryFormData): Promise<ActivityDiaryData> =>
            createActivityDiaryEntry(form),
        onSuccess: () => {
            enqueueSnackbar(t('ACTIVITY_CREATE_SUCCESS'), { variant: 'success' });
            refetchList();
            refetchSummary();
            void queryClient.invalidateQueries({ queryKey: RUNNING_ACTIVITY_QUERY_KEY });
        },
        onError: (createError) => {
            enqueueSnackbar(extractBackendErrorMessage(createError) ?? t('ACTIVITY_CREATE_ERROR'), {
                variant: 'error',
            });
        },
    });

    const duplicateDiaryMutation = useMutation({
        mutationFn: (diaryId: number): Promise<ActivityDiaryData> =>
            duplicateActivityDiaryEntry(diaryId),
        onSuccess: () => {
            enqueueSnackbar(t('ACTIVITY_DUPLICATE_SUCCESS'), { variant: 'success' });
            refetchList();
            refetchSummary();
            void queryClient.invalidateQueries({ queryKey: RUNNING_ACTIVITY_QUERY_KEY });
        },
        onError: (duplicateError) => {
            enqueueSnackbar(
                extractBackendErrorMessage(duplicateError) ?? t('ACTIVITY_DUPLICATE_ERROR'),
                { variant: 'error' }
            );
        },
    });

    const stopDiaryMutation = useMutation({
        mutationFn: (): Promise<ActivityDiaryData> => stopActivityDiaryEntry(),
        onMutate: async () => {
            await queryClient.cancelQueries({ queryKey: RUNNING_ACTIVITY_QUERY_KEY });
            const previousRunningPage = queryClient.getQueryData<DiaryEntriesPage>(
                RUNNING_ACTIVITY_QUERY_KEY
            );
            queryClient.setQueryData<DiaryEntriesPage>(RUNNING_ACTIVITY_QUERY_KEY, undefined);
            return { previousRunningPage };
        },
        onError: (stopError, _variables, mutationContext) => {
            queryClient.setQueryData<DiaryEntriesPage>(
                RUNNING_ACTIVITY_QUERY_KEY,
                mutationContext?.previousRunningPage
            );
            enqueueSnackbar(extractBackendErrorMessage(stopError) ?? t('ACTIVITY_STOP_ERROR'), {
                variant: 'error',
            });
        },
        onSuccess: () => {
            enqueueSnackbar(t('ACTIVITY_STOP_SUCCESS'), { variant: 'success' });
        },
        onSettled: () => {
            void queryClient.invalidateQueries({ queryKey: RUNNING_ACTIVITY_QUERY_KEY });
            void queryClient.invalidateQueries({ queryKey: LIST_QUERY_KEY });
            void queryClient.invalidateQueries({ queryKey: SUMMARY_QUERY_KEY });
        },
    });

    const deleteDiaryMutation = useMutation({
        mutationFn: (activity: ActivityDiaryData): Promise<void> =>
            deleteActivityDiaryEntry(activity.id),
        onMutate: async (activity) => {
            const listQueryKey = [...LIST_QUERY_KEY, selectedDay];
            await queryClient.cancelQueries({ queryKey: listQueryKey });
            await queryClient.cancelQueries({ queryKey: RUNNING_ACTIVITY_QUERY_KEY });
            const previousListPages = queryClient.getQueryData<DiaryListPages>(listQueryKey);
            const previousRunningPage = queryClient.getQueryData<DiaryEntriesPage>(
                RUNNING_ACTIVITY_QUERY_KEY
            );
            queryClient.setQueryData<DiaryListPages>(listQueryKey, (currentPages) =>
                currentPages
                    ? {
                          ...currentPages,
                          pages: currentPages.pages.map((page) =>
                              removeEntryFromPage(page, activity.id)
                          ),
                      }
                    : currentPages
            );
            queryClient.setQueryData<DiaryEntriesPage>(
                RUNNING_ACTIVITY_QUERY_KEY,
                (currentRunningPage) => removeEntryFromPage(currentRunningPage, activity.id)
            );
            return { listQueryKey, previousListPages, previousRunningPage };
        },
        onError: (deleteError, _activity, mutationContext) => {
            if (mutationContext) {
                queryClient.setQueryData<DiaryListPages>(
                    mutationContext.listQueryKey,
                    mutationContext.previousListPages
                );
                queryClient.setQueryData<DiaryEntriesPage>(
                    RUNNING_ACTIVITY_QUERY_KEY,
                    mutationContext.previousRunningPage
                );
            }
            enqueueSnackbar(extractBackendErrorMessage(deleteError) ?? t('ACTIVITY_DELETE_ERROR'), {
                variant: 'error',
            });
        },
        onSuccess: () => {
            enqueueSnackbar(t('ACTIVITY_DELETE_SUCCESS'), { variant: 'success' });
        },
        onSettled: () => {
            void queryClient.invalidateQueries({ queryKey: LIST_QUERY_KEY });
            void queryClient.invalidateQueries({ queryKey: SUMMARY_QUERY_KEY });
            void queryClient.invalidateQueries({ queryKey: RUNNING_ACTIVITY_QUERY_KEY });
        },
    });

    const editDiaryMutation = useMutation({
        mutationFn: (variables: {
            activityId: number;
            edition: ActivityDiaryEdition;
        }): Promise<ActivityDiaryData> =>
            updateActivityDiaryEntry(variables.activityId, variables.edition),
        onSuccess: () => {
            enqueueSnackbar(t('ACTIVITY_EDIT_SUCCESS'), { variant: 'success' });
            void queryClient.invalidateQueries({ queryKey: LIST_QUERY_KEY });
            void queryClient.invalidateQueries({ queryKey: SUMMARY_QUERY_KEY });
            void queryClient.invalidateQueries({ queryKey: RUNNING_ACTIVITY_QUERY_KEY });
        },
    });

    const { mutateAsync: editMutation, isPending: isEditingActivity } = editDiaryMutation;

    const editActivity = useCallback(
        async (activityId: number, edition: ActivityDiaryEdition): Promise<void> => {
            await editMutation({ activityId, edition });
        },
        [editMutation]
    );

    const { mutate: deleteMutation, isPending: isDeletingActivity } = deleteDiaryMutation;
    const deletingActivityId = isDeletingActivity ? deleteDiaryMutation.variables?.id : undefined;

    const deleteActivity = useCallback(
        (activity: ActivityDiaryData) => {
            if (isDeletingActivity && deletingActivityId === activity.id) return;
            deleteMutation(activity);
        },
        [isDeletingActivity, deletingActivityId, deleteMutation]
    );

    const { mutate: stopMutation, isPending: isStoppingActivity } = stopDiaryMutation;

    const stopRunningActivity = useCallback(() => {
        if (isStoppingActivity) return;
        stopMutation();
    }, [isStoppingActivity, stopMutation]);

    useEffect(() => {
        const timer = setInterval(() => {
            setCurrentTime(new Date());
        }, 1000);

        return () => clearInterval(timer);
    }, []);

    const handleSubmit = useCallback(
        (e: FormEvent) => {
            e.preventDefault();
            const formErrorKey = findActivityFormErrorKey(formData);
            if (formErrorKey) {
                setMessage({ text: t(formErrorKey), type: 'error' });
                return;
            }
            if (message) {
                setMessage(undefined);
            }
            createDiaryMutation.mutate({
                name: formData.name.trim(),
                description: formData.description,
            });

            setFormData({ type: 'RESET' });
        },
        [formData, createDiaryMutation, message, t]
    );

    const handleNameChange = (activityName: string) => {
        setFormData({ type: 'SET_NAME', payload: activityName });
    };

    const handleDescriptionChange = ({ target }: ChangeEvent<HTMLTextAreaElement>) => {
        setFormData({ type: 'SET_DESCRIPTION', payload: target.value });
    };

    const getCurrentDuration = useCallback(
        (dateString: string): number => {
            const date = new Date(dateString);
            return Math.floor((currentTime.getTime() - date.getTime()) / 1000);
        },
        [currentTime]
    );

    const copyActivity = useCallback(
        (activity: ActivityDiaryData) => {
            duplicateDiaryMutation.mutate(activity.id);
        },
        [duplicateDiaryMutation]
    );

    const retrySummary = useCallback(() => {
        void refetchSummary();
    }, [refetchSummary]);

    const reloadDiary = useCallback(() => {
        void queryClient.invalidateQueries({ queryKey: SUMMARY_QUERY_KEY });
        void queryClient.invalidateQueries({ queryKey: LIST_QUERY_KEY });
        void queryClient.invalidateQueries({ queryKey: RUNNING_ACTIVITY_QUERY_KEY });
    }, [queryClient]);

    const contextValue: ActivityDiaryType = useMemo(
        () => ({
            form: formData,
            handleSubmit,
            handleNameChange,
            handleDescriptionChange,
            loading: createDiaryMutation.isPending || duplicateDiaryMutation.isPending,
            message: message,
            data: {
                entries: diaryData || {
                    items: [],
                    pagination: {
                        page: 1,
                        has_next: false,
                        has_prev: false,
                        page_size: 10,
                    },
                },
                summary: summaryData,
            },
            getCurrentDuration,
            error: error?.message || summaryError?.message,
            isSummaryLoading,
            hasSummaryError: Boolean(summaryError),
            summaryErrorMessage: extractBackendErrorMessage(summaryError),
            retrySummary,
            reloadDiary,
            isEntriesLoading,
            hasEntriesError: Boolean(error),
            entriesErrorMessage: extractBackendErrorMessage(error),
            hasMoreEntries,
            isFetchingMoreEntries,
            isEntriesNextPageError: isFetchNextPageError,
            loadMoreEntries,
            reloadEntries,
            currentTime,
            copyActivity,
            deleteActivity,
            deletingActivityId,
            editActivity,
            isEditingActivity,
            runningActivity,
            stopRunningActivity,
            isStoppingActivity,
            selectedDay,
            isShowingToday,
            showPreviousDay,
            showNextDay,
            showToday,
        }),
        [
            summaryError,
            isSummaryLoading,
            retrySummary,
            reloadDiary,
            formData,
            getCurrentDuration,
            handleSubmit,
            message,
            diaryData,
            summaryData,
            currentTime,
            copyActivity,
            deleteActivity,
            deletingActivityId,
            editActivity,
            isEditingActivity,
            error,
            isEntriesLoading,
            hasMoreEntries,
            isFetchingMoreEntries,
            isFetchNextPageError,
            loadMoreEntries,
            reloadEntries,
            createDiaryMutation.isPending,
            duplicateDiaryMutation.isPending,
            runningActivity,
            stopRunningActivity,
            isStoppingActivity,
            selectedDay,
            isShowingToday,
            showPreviousDay,
            showNextDay,
            showToday,
        ]
    );

    return (
        <ActivityDiaryContextProvider value={contextValue}>{children}</ActivityDiaryContextProvider>
    );
};

export default ActivityDiaryProvider;
