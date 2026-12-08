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

const defaultSettings: AutoShutdownSettings = {
	enabled: false,
	time: '03:00',
	grace_period_seconds: 60,
};

const useAutoShutdownSettings = () => {
	const { t } = useI18n();
	const { enqueueSnackbar } = useSnackbar();
	const queryClient = useQueryClient();
	const [draft, setDraft] = useState<AutoShutdownSettings | null>(null);
	const [suggestion, setSuggestion] = useState<SuggestedShutdownTime | null>(null);

	const settingsQuery = useQuery({
		queryKey: ['auto-shutdown-settings'],
		staleTime: settingsStaleTimeMs,
		refetchOnWindowFocus: false,
		queryFn: getAutoShutdownSettings,
		retry: false,
	});

	const form = draft ?? settingsQuery.data ?? defaultSettings;

	const setField = useCallback(
		<K extends keyof AutoShutdownSettings>(field: K, value: AutoShutdownSettings[K]) => {
			setDraft({ ...form, [field]: value });
		},
		[form]
	);

	const saveMutation = useMutation({
		mutationFn: updateAutoShutdownSettings,
		onSuccess: (savedSettings: AutoShutdownSettings) => {
			queryClient.setQueryData(['auto-shutdown-settings'], savedSettings);
		},
	});

	const suggestMutation = useMutation({
		mutationFn: getSuggestedShutdownTime,
	});

	const isGracePeriodInvalid = !isGracePeriodInRange(form.grace_period_seconds);

	const handleSave = useCallback(async () => {
		if (isGracePeriodInvalid) return;
		try {
			await saveMutation.mutateAsync(form);
			setDraft(null);
			enqueueSnackbar(t('SETTINGS_AUTO_SHUTDOWN_SAVE_SUCCESS'), { variant: 'success' });
		} catch (error) {
			const backendMessage = extractBackendErrorMessage(error);
			enqueueSnackbar(backendMessage ?? t('SETTINGS_AUTO_SHUTDOWN_SAVE_ERROR'), {
				variant: 'error',
			});
		}
	}, [enqueueSnackbar, form, isGracePeriodInvalid, saveMutation, t]);

	const handleSuggest = useCallback(async () => {
		try {
			const result = await suggestMutation.mutateAsync();
			setSuggestion(result);
			if (result.available) {
				setField('time', result.time);
			}
		} catch (error) {
			const backendMessage = extractBackendErrorMessage(error);
			enqueueSnackbar(backendMessage ?? t('SETTINGS_AUTO_SHUTDOWN_LOAD_ERROR'), {
				variant: 'error',
			});
		}
	}, [enqueueSnackbar, setField, suggestMutation, t]);

	return {
		t,
		form,
		nextRunAt: settingsQuery.data?.next_run_at ?? null,
		suggestion,
		isLoading: settingsQuery.isLoading,
		isSaving: saveMutation.isPending,
		isSuggesting: suggestMutation.isPending,
		hasError: settingsQuery.isError && settingsQuery.data === undefined,
		loadError: settingsQuery.error,
		retryLoad: () => {
			void settingsQuery.refetch();
		},
		hasUnsavedChanges: draft !== null,
		isGracePeriodInvalid,
		setField,
		handleSave,
		handleSuggest,
	};
};

export default useAutoShutdownSettings;
