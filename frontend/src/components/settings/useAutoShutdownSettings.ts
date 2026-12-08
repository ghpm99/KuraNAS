import useI18n from '@/components/i18n/provider/i18nContext';
import {
	getAutoShutdownSettings,
	getSuggestedShutdownTime,
	updateAutoShutdownSettings,
} from '@/service/autoShutdown';
import type { AutoShutdownSettings, SuggestedShutdownTime } from '@/types/autoShutdown';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import { useCallback, useState } from 'react';
import { isGracePeriodInRange } from './autoShutdownGraceRange';
import { settingsStaleTimeMs } from '@/components/providers/queryFreshness';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import useSectionAutoSave from './useSectionAutoSave';

export const isAutoShutdownSettings = (settings: unknown): settings is AutoShutdownSettings => {
	const candidate = settings as Partial<AutoShutdownSettings> | null | undefined;
	return (
		typeof candidate?.enabled === 'boolean' &&
		typeof candidate.time === 'string' &&
		typeof candidate.grace_period_seconds === 'number'
	);
};

const autoShutdownSettingsFields: readonly string[] = ['enabled', 'time', 'grace_period_seconds'];

const clockTimePattern = /^([01]\d|2[0-3]):[0-5]\d$/;

const isAutoShutdownFieldValueValid = (field: string, value: unknown): boolean => {
	if (field === 'time') return typeof value === 'string' && clockTimePattern.test(value);
	if (field === 'grace_period_seconds') return isGracePeriodInRange(value as number);
	return true;
};

const useAutoShutdownSettings = () => {
	const { t } = useI18n();
	const { enqueueSnackbar } = useSnackbar();
	const queryClient = useQueryClient();
	const [suggestion, setSuggestion] = useState<SuggestedShutdownTime | null>(null);

	const settingsQuery = useQuery({
		queryKey: ['auto-shutdown-settings'],
		staleTime: settingsStaleTimeMs,
		refetchOnWindowFocus: false,
		queryFn: getAutoShutdownSettings,
		retry: false,
	});

	const saveMutation = useMutation({
		mutationFn: updateAutoShutdownSettings,
		onSuccess: (savedSettings: AutoShutdownSettings) => {
			queryClient.setQueryData(['auto-shutdown-settings'], savedSettings);
		},
	});

	const suggestMutation = useMutation({
		mutationFn: getSuggestedShutdownTime,
	});

	const storedSettings = isAutoShutdownSettings(settingsQuery.data) ? settingsQuery.data : null;

	const autoSave = useSectionAutoSave<AutoShutdownSettings>({
		storedValues: storedSettings,
		saveValues: saveMutation.mutateAsync,
		isFieldValueValid: isAutoShutdownFieldValueValid,
		knownFields: autoShutdownSettingsFields,
		fallbackErrorMessage: t('SETTINGS_AUTO_SHUTDOWN_SAVE_ERROR'),
	});

	const { changeField } = autoSave;

	const handleSuggest = useCallback(async () => {
		try {
			const suggestedTime = await suggestMutation.mutateAsync();
			setSuggestion(suggestedTime);
			if (suggestedTime.available) {
				changeField('time', suggestedTime.time);
			}
		} catch (error) {
			const backendMessage = extractBackendErrorMessage(error);
			enqueueSnackbar(backendMessage ?? t('SETTINGS_AUTO_SHUTDOWN_LOAD_ERROR'), {
				variant: 'error',
			});
		}
	}, [changeField, enqueueSnackbar, suggestMutation, t]);

	return {
		t,
		form: autoSave.values,
		nextRunAt: storedSettings?.next_run_at ?? null,
		suggestion,
		isLoading: settingsQuery.isLoading,
		isSuggesting: suggestMutation.isPending,
		hasError: !settingsQuery.isLoading && storedSettings === null,
		loadError: settingsQuery.error,
		retryLoad: () => {
			void settingsQuery.refetch();
		},
		saveStatus: autoSave.saveStatus,
		sectionError: autoSave.sectionError,
		getFieldError: autoSave.getFieldError,
		changeField: autoSave.changeField,
		changeTextField: autoSave.changeTextField,
		flushPendingValues: autoSave.flushPendingValues,
		handleSuggest,
	};
};

export default useAutoShutdownSettings;
