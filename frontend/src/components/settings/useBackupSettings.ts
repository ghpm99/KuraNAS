import useI18n from '@/components/i18n/provider/i18nContext';
import {
    getBackupLastRunReport,
    getBackupPending,
    getBackupSettings,
    getBackupStatus,
    updateBackupSettings,
} from '@/service/backup';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { BackupPending, BackupSettings, BackupStatus } from '@/types/backup';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback } from 'react';
import { settingsStaleTimeMs } from '@/components/providers/queryFreshness';
import { isIntervalHoursValid, isRetentionDaysValid } from './backupSettingsRanges';
import useSectionAutoSave from './useSectionAutoSave';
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

const backupSettingsFields: readonly string[] = [
    'enabled',
    'destination_path',
    'retention_days',
    'interval_hours',
];

const isBackupFieldValueValid = (field: string, value: unknown): boolean => {
    if (field === 'retention_days') return isRetentionDaysValid(value as number);
    if (field === 'interval_hours') return isIntervalHoursValid(value as number);
    return true;
};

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

const useBackupSettings = () => {
    const { t } = useI18n();
    const queryClient = useQueryClient();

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

    const storedSettings = isBackupSettings(settingsQuery.data) ? settingsQuery.data : null;
    const hasLoadError =
        settingsQuery.isError || (!settingsQuery.isLoading && storedSettings === null);

    const saveMutation = useMutation({
        mutationFn: updateBackupSettings,
        onSuccess: async () => {
            void queryClient.invalidateQueries({ queryKey: ['backup-status'] });
            void queryClient.invalidateQueries({ queryKey: ['backup-pending'] });
            void queryClient.invalidateQueries({ queryKey: ['backup-last-run-report'] });
            await queryClient.invalidateQueries({ queryKey: ['backup-settings'] });
        },
    });

    const autoSave = useSectionAutoSave<BackupSettings>({
        storedValues: storedSettings,
        saveValues: saveMutation.mutateAsync,
        isFieldValueValid: isBackupFieldValueValid,
        knownFields: backupSettingsFields,
        fallbackErrorMessage: t('SETTINGS_BACKUP_SAVE_ERROR'),
    });

    return {
        t,
        form: autoSave.values,
        statusQuery,
        pendingQuery,
        lastRunReportQuery,
        isLoading: settingsQuery.isLoading,
        hasLoadError,
        loadErrorMessage: extractBackendErrorMessage(settingsQuery.error),
        refetchSettings: settingsQuery.refetch,
        saveStatus: autoSave.saveStatus,
        sectionError: autoSave.sectionError,
        getFieldError: autoSave.getFieldError,
        changeField: autoSave.changeField,
        changeTextField: autoSave.changeTextField,
        flushPendingValues: autoSave.flushPendingValues,
    };
};

export default useBackupSettings;
