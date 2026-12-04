import useI18n from '@/components/i18n/provider/i18nContext';
import {
    getBackupLastRunReport,
    getBackupPending,
    getBackupSettings,
    getBackupStatus,
    updateBackupSettings,
} from '@/service/backup';
import { extractBackendErrorField } from '@/shared/utils/extractBackendErrorField';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { BackupPending, BackupSettings, BackupStatus } from '@/types/backup';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import { useCallback, useState } from 'react';
import { settingsStaleTimeMs } from '@/components/providers/queryFreshness';
import {
    isBackupNumericField,
    isBackupNumbersValid,
    type BackupNumericField,
} from './backupSettingsRanges';
import { withoutFieldError } from './withoutFieldError';
import { runStatusRefetchInterval, useRefreshWhenRunFinishes } from './runStatusPolling';

const isFiniteNumber = (candidate: unknown): candidate is number =>
    typeof candidate === 'number' && Number.isFinite(candidate);

export const isBackupSettings = (settings: unknown): settings is BackupSettings => {
    const candidate = settings as Partial<BackupSettings> | null | undefined;
    return (
        typeof candidate?.enabled === 'boolean' &&
        typeof candidate.destination_path === 'string' &&
        isFiniteNumber(candidate.retention_days) &&
        isFiniteNumber(candidate.interval_hours)
    );
};

export const isBackupStatus = (status: unknown): status is BackupStatus => {
    const candidate = status as Partial<BackupStatus> | null | undefined;
    return (
        typeof candidate?.has_run === 'boolean' &&
        typeof candidate.status === 'string' &&
        typeof candidate.last_error === 'string'
    );
};

export const isBackupPending = (pending: unknown): pending is BackupPending =>
    isFiniteNumber((pending as Partial<BackupPending> | null | undefined)?.pending_files);

const statusKeyByValue: Record<string, string> = {
    queued: 'SETTINGS_BACKUP_STATUS_QUEUED',
    running: 'SETTINGS_BACKUP_STATUS_RUNNING',
    completed: 'SETTINGS_BACKUP_STATUS_COMPLETED',
    failed: 'SETTINGS_BACKUP_STATUS_FAILED',
    partial_fail: 'SETTINGS_BACKUP_STATUS_PARTIAL_FAIL',
    canceled: 'SETTINGS_BACKUP_STATUS_CANCELED',
};

export const backupStatusKey = (status: string): string =>
    statusKeyByValue[status] ?? 'SETTINGS_BACKUP_STATUS_QUEUED';

const extractBackendError = (error: unknown): string | undefined => {
    if (typeof error === 'object' && error !== null && 'response' in error) {
        const response = (error as { response?: { data?: { error?: string } } }).response;
        return response?.data?.error;
    }
    return undefined;
};

const useBackupSettings = () => {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const queryClient = useQueryClient();
    const [draft, setDraft] = useState<BackupSettings | null>(null);
    const [serverFieldErrors, setServerFieldErrors] = useState<
        Partial<Record<BackupNumericField, string>>
    >({});

    const settingsQuery = useQuery({
        queryKey: ['backup-settings'],
        staleTime: settingsStaleTimeMs,
        refetchOnWindowFocus: false,
        queryFn: getBackupSettings,
        retry: false,
    });
    const statusQuery = useQuery({
        queryKey: ['backup-status'],
        queryFn: getBackupStatus,
        refetchInterval: runStatusRefetchInterval,
        retry: false,
    });
    const pendingQuery = useQuery({
        queryKey: ['backup-pending'],
        queryFn: getBackupPending,
        retry: false,
    });

    const lastRunReportQuery = useQuery({
        queryKey: ['backup-last-run-report'],
        queryFn: getBackupLastRunReport,
        retry: false,
    });

    const refreshPendingAndReport = useCallback(() => {
        void queryClient.invalidateQueries({ queryKey: ['backup-pending'] });
        void queryClient.invalidateQueries({ queryKey: ['backup-last-run-report'] });
    }, [queryClient]);
    useRefreshWhenRunFinishes(
        isBackupStatus(statusQuery.data) ? statusQuery.data.status : undefined,
        refreshPendingAndReport
    );

    const persistedSettings = isBackupSettings(settingsQuery.data) ? settingsQuery.data : null;
    const form = draft ?? persistedSettings;
    const hasLoadError = settingsQuery.isError || (!settingsQuery.isLoading && form === null);

    const setField = useCallback(
        <K extends keyof BackupSettings>(field: K, value: BackupSettings[K]) => {
            if (form === null) return;
            setDraft({ ...form, [field]: value });
            setServerFieldErrors((currentErrors) => withoutFieldError(currentErrors, field));
        },
        [form]
    );

    const saveMutation = useMutation({
        mutationFn: updateBackupSettings,
        onSuccess: () => {
            void queryClient.invalidateQueries({ queryKey: ['backup-settings'] });
            void queryClient.invalidateQueries({ queryKey: ['backup-status'] });
            void queryClient.invalidateQueries({ queryKey: ['backup-pending'] });
            void queryClient.invalidateQueries({ queryKey: ['backup-last-run-report'] });
        },
    });

    const handleSave = useCallback(async () => {
        if (form === null) return;
        try {
            await saveMutation.mutateAsync(form);
            setDraft(null);
            setServerFieldErrors({});
            enqueueSnackbar(t('SETTINGS_BACKUP_SAVED'), { variant: 'success' });
        } catch (error) {
            const backendMessage = extractBackendError(error);
            const rejectedField = extractBackendErrorField(error);
            if (
                backendMessage !== undefined &&
                rejectedField !== undefined &&
                isBackupNumericField(rejectedField)
            ) {
                setServerFieldErrors({ [rejectedField]: backendMessage });
                return;
            }
            enqueueSnackbar(backendMessage ?? t('SETTINGS_BACKUP_SAVE_ERROR'), {
                variant: 'error',
            });
        }
    }, [enqueueSnackbar, form, saveMutation, t]);

    return {
        t,
        form,
        statusQuery,
        pendingQuery,
        lastRunReportQuery,
        isLoading: settingsQuery.isLoading,
        isSaving: saveMutation.isPending,
        hasLoadError,
        loadErrorMessage: extractBackendErrorMessage(settingsQuery.error),
        refetchSettings: settingsQuery.refetch,
        hasUnsavedChanges: draft !== null,
        isFormValid: form !== null && isBackupNumbersValid(form),
        serverFieldErrors,
        setField,
        handleSave,
    };
};

export default useBackupSettings;
