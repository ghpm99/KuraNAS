import useI18n from '@/components/i18n/provider/i18nContext';
import {
    getTieringLastRunReport,
    getTieringSettings,
    getTieringStatus,
    getTieringUsage,
    updateTieringSettings,
} from '@/service/tiering';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { TieringSettings, TieringStatus, TieringUsage } from '@/types/tiering';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback } from 'react';
import { settingsStaleTimeMs } from '@/components/providers/queryFreshness';
import {
    bytesToMib,
    isIntervalHoursValid,
    isMinAgeDaysValid,
    isMinSizeMibValid,
} from './tieringSettingsRanges';
import useSectionAutoSave from './useSectionAutoSave';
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

const tieringSettingsFields: readonly string[] = [
    'enabled',
    'cold_dir_path',
    'min_age_days',
    'min_size_bytes',
    'interval_hours',
];

const isTieringFieldValueValid = (field: string, value: unknown): boolean => {
    if (field === 'min_age_days') return isMinAgeDaysValid(value as number);
    if (field === 'min_size_bytes') return isMinSizeMibValid(bytesToMib(value as number));
    if (field === 'interval_hours') return isIntervalHoursValid(value as number);
    return true;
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

const useTieringSettings = () => {
    const { t } = useI18n();
    const queryClient = useQueryClient();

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

    const storedSettings = isTieringSettings(settingsQuery.data) ? settingsQuery.data : null;
    const hasLoadError =
        settingsQuery.isError || (!settingsQuery.isLoading && storedSettings === null);

    const saveMutation = useMutation({
        mutationFn: updateTieringSettings,
        onSuccess: async () => {
            void queryClient.invalidateQueries({ queryKey: ['tiering-status'] });
            void queryClient.invalidateQueries({ queryKey: ['tiering-usage'] });
            void queryClient.invalidateQueries({ queryKey: ['tiering-last-run-report'] });
            await queryClient.invalidateQueries({ queryKey: ['tiering-settings'] });
        },
    });

    const autoSave = useSectionAutoSave<TieringSettings>({
        storedValues: storedSettings,
        saveValues: saveMutation.mutateAsync,
        isFieldValueValid: isTieringFieldValueValid,
        knownFields: tieringSettingsFields,
        fallbackErrorMessage: t('SETTINGS_TIERING_SAVE_ERROR'),
    });

    return {
        t,
        form: autoSave.values,
        statusQuery,
        usageQuery,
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

export default useTieringSettings;
