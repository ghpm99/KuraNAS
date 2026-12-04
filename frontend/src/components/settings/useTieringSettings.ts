import useI18n from '@/components/i18n/provider/i18nContext';
import {
    getTieringLastRunReport,
    getTieringSettings,
    getTieringStatus,
    getTieringUsage,
    updateTieringSettings,
} from '@/service/tiering';
import { extractBackendErrorField } from '@/shared/utils/extractBackendErrorField';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { TieringSettings, TieringStatus, TieringUsage } from '@/types/tiering';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import { useCallback, useState } from 'react';
import { settingsStaleTimeMs } from '@/components/providers/queryFreshness';
import {
    isTieringNumericField,
    isTieringNumbersValid,
    type TieringNumericField,
} from './tieringSettingsRanges';
import { withoutFieldError } from './withoutFieldError';
import { runStatusRefetchInterval, useRefreshWhenRunFinishes } from './runStatusPolling';

const isFiniteNumber = (candidate: unknown): candidate is number =>
    typeof candidate === 'number' && Number.isFinite(candidate);

export const isTieringSettings = (settings: unknown): settings is TieringSettings => {
    const candidate = settings as Partial<TieringSettings> | null | undefined;
    return (
        typeof candidate?.enabled === 'boolean' &&
        typeof candidate.cold_dir_path === 'string' &&
        isFiniteNumber(candidate.min_age_days) &&
        isFiniteNumber(candidate.min_size_bytes) &&
        isFiniteNumber(candidate.interval_hours)
    );
};

export const isTieringStatus = (status: unknown): status is TieringStatus => {
    const candidate = status as Partial<TieringStatus> | null | undefined;
    return (
        typeof candidate?.has_run === 'boolean' &&
        typeof candidate.status === 'string' &&
        typeof candidate.last_error === 'string'
    );
};

export const isTieringUsage = (usage: unknown): usage is TieringUsage => {
    const candidate = usage as Partial<TieringUsage> | null | undefined;
    return (
        isFiniteNumber(candidate?.hot_files) &&
        isFiniteNumber(candidate?.hot_bytes) &&
        isFiniteNumber(candidate?.cold_files) &&
        isFiniteNumber(candidate?.cold_bytes)
    );
};

const statusKeyByValue: Record<string, string> = {
    queued: 'SETTINGS_TIERING_STATUS_QUEUED',
    running: 'SETTINGS_TIERING_STATUS_RUNNING',
    completed: 'SETTINGS_TIERING_STATUS_COMPLETED',
    failed: 'SETTINGS_TIERING_STATUS_FAILED',
    partial_fail: 'SETTINGS_TIERING_STATUS_PARTIAL_FAIL',
    canceled: 'SETTINGS_TIERING_STATUS_CANCELED',
};

export const tieringStatusKey = (status: string): string =>
    statusKeyByValue[status] ?? 'SETTINGS_TIERING_STATUS_QUEUED';

const extractBackendError = (error: unknown): string | undefined => {
    if (typeof error === 'object' && error !== null && 'response' in error) {
        const response = (error as { response?: { data?: { error?: string } } }).response;
        return response?.data?.error;
    }
    return undefined;
};

const useTieringSettings = () => {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const queryClient = useQueryClient();
    const [draft, setDraft] = useState<TieringSettings | null>(null);
    const [serverFieldErrors, setServerFieldErrors] = useState<
        Partial<Record<TieringNumericField, string>>
    >({});

    const settingsQuery = useQuery({
        queryKey: ['tiering-settings'],
        staleTime: settingsStaleTimeMs,
        refetchOnWindowFocus: false,
        queryFn: getTieringSettings,
        retry: false,
    });
    const statusQuery = useQuery({
        queryKey: ['tiering-status'],
        queryFn: getTieringStatus,
        refetchInterval: runStatusRefetchInterval,
        retry: false,
    });
    const usageQuery = useQuery({
        queryKey: ['tiering-usage'],
        queryFn: getTieringUsage,
        retry: false,
    });

    const lastRunReportQuery = useQuery({
        queryKey: ['tiering-last-run-report'],
        queryFn: getTieringLastRunReport,
        retry: false,
    });

    const refreshUsageAndReport = useCallback(() => {
        void queryClient.invalidateQueries({ queryKey: ['tiering-usage'] });
        void queryClient.invalidateQueries({ queryKey: ['tiering-last-run-report'] });
    }, [queryClient]);
    useRefreshWhenRunFinishes(
        isTieringStatus(statusQuery.data) ? statusQuery.data.status : undefined,
        refreshUsageAndReport
    );

    const persistedSettings = isTieringSettings(settingsQuery.data) ? settingsQuery.data : null;
    const form = draft ?? persistedSettings;
    const hasLoadError = settingsQuery.isError || (!settingsQuery.isLoading && form === null);

    const setField = useCallback(
        <K extends keyof TieringSettings>(field: K, value: TieringSettings[K]) => {
            if (form === null) return;
            setDraft({ ...form, [field]: value });
            setServerFieldErrors((currentErrors) => withoutFieldError(currentErrors, field));
        },
        [form]
    );

    const saveMutation = useMutation({
        mutationFn: updateTieringSettings,
        onSuccess: () => {
            void queryClient.invalidateQueries({ queryKey: ['tiering-settings'] });
            void queryClient.invalidateQueries({ queryKey: ['tiering-status'] });
            void queryClient.invalidateQueries({ queryKey: ['tiering-usage'] });
            void queryClient.invalidateQueries({ queryKey: ['tiering-last-run-report'] });
        },
    });

    const handleSave = useCallback(async () => {
        if (form === null) return;
        try {
            await saveMutation.mutateAsync(form);
            setDraft(null);
            setServerFieldErrors({});
            enqueueSnackbar(t('SETTINGS_TIERING_SAVED'), { variant: 'success' });
        } catch (error) {
            const backendMessage = extractBackendError(error);
            const rejectedField = extractBackendErrorField(error);
            if (
                backendMessage !== undefined &&
                rejectedField !== undefined &&
                isTieringNumericField(rejectedField)
            ) {
                setServerFieldErrors({ [rejectedField]: backendMessage });
                return;
            }
            enqueueSnackbar(backendMessage ?? t('SETTINGS_TIERING_SAVE_ERROR'), {
                variant: 'error',
            });
        }
    }, [enqueueSnackbar, form, saveMutation, t]);

    return {
        t,
        form,
        statusQuery,
        usageQuery,
        lastRunReportQuery,
        isLoading: settingsQuery.isLoading,
        isSaving: saveMutation.isPending,
        hasLoadError,
        loadErrorMessage: extractBackendErrorMessage(settingsQuery.error),
        refetchSettings: settingsQuery.refetch,
        hasUnsavedChanges: draft !== null,
        isFormValid: form !== null && isTieringNumbersValid(form),
        serverFieldErrors,
        setField,
        handleSave,
    };
};

export default useTieringSettings;
