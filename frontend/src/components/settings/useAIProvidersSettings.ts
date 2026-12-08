import useI18n from '@/components/i18n/provider/i18nContext';
import { getAIProviders } from '@/service/aiProviders';
import { getJob } from '@/service/jobs';
import { deleteOllamaModel, getOllamaStatus, pullOllamaModel } from '@/service/ollama';
import { isJobFinished } from '@/types/jobs';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import { useCallback, useEffect, useMemo, useState } from 'react';
import { settingsStaleTimeMs } from '@/components/providers/queryFreshness';

const useAIProvidersSettings = () => {
	const { t } = useI18n();
	const { enqueueSnackbar } = useSnackbar();
	const queryClient = useQueryClient();

	const providersQuery = useQuery({
		queryKey: ['ai-providers'],
		staleTime: settingsStaleTimeMs,
		refetchOnWindowFocus: false,
		queryFn: getAIProviders,
		retry: false,
	});

	const [pullJobId, setPullJobId] = useState<number | null>(null);
	const [lastPullJobId, setLastPullJobId] = useState<number | null>(null);

	const ollamaQuery = useQuery({
		queryKey: ['ollama-status'],
		queryFn: getOllamaStatus,
		retry: false,
		refetchInterval: pullJobId ? 5000 : false,
	});

	const jobQuery = useQuery({
		queryKey: ['job', pullJobId],
		queryFn: () => getJob(pullJobId as number),
		enabled: pullJobId !== null,
		refetchInterval: pullJobId ? 1500 : false,
	});

	const pullMutation = useMutation({ mutationFn: pullOllamaModel });
	const deleteMutation = useMutation({ mutationFn: deleteOllamaModel });

	const [pullModelName, setPullModelName] = useState('');

	const providers = useMemo(
		() => (Array.isArray(providersQuery.data) ? providersQuery.data : []),
		[providersQuery.data]
	);

	const handlePull = useCallback(async () => {
		const model = pullModelName.trim();
		if (!model) return;
		try {
			const response = await pullMutation.mutateAsync(model);
			setPullJobId(response.job_id);
			setLastPullJobId(response.job_id);
			enqueueSnackbar(t('AI_OLLAMA_PULL_STARTED'), { variant: 'info' });
		} catch {
			enqueueSnackbar(t('AI_OLLAMA_PULL_ERROR'), { variant: 'error' });
		}
	}, [enqueueSnackbar, pullModelName, pullMutation, t]);

	const handleDeleteModel = useCallback(
		async (name: string) => {
			try {
				await deleteMutation.mutateAsync(name);
				enqueueSnackbar(t('AI_OLLAMA_MODEL_DELETED'), { variant: 'success' });
				await queryClient.invalidateQueries({ queryKey: ['ollama-status'] });
			} catch {
				enqueueSnackbar(t('AI_OLLAMA_MODEL_DELETE_ERROR'), { variant: 'error' });
			}
		},
		[deleteMutation, enqueueSnackbar, queryClient, t]
	);

	useEffect(() => {
		const job = jobQuery.data;
		if (!job || pullJobId === null) return;
		if (!isJobFinished(job.status)) return;

		setPullJobId(null);
		setPullModelName('');
		void queryClient.invalidateQueries({ queryKey: ['ollama-status'] });
		if (job.status === 'completed') {
			enqueueSnackbar(t('AI_OLLAMA_PULL_COMPLETED'), { variant: 'success' });
		} else {
			enqueueSnackbar(t('AI_OLLAMA_PULL_ERROR'), {
				variant: job.status === 'partial_fail' ? 'warning' : 'error',
			});
		}
	}, [jobQuery.data, pullJobId, queryClient, enqueueSnackbar, t]);

	return {
		t,
		providers,
		isLoading: providersQuery.isLoading,
		hasError: providersQuery.isError,
		ollamaStatus: ollamaQuery.data,
		ollamaLoading: ollamaQuery.isLoading,
		pullModelName,
		setPullModelName,
		handlePull,
		isPulling: pullMutation.isPending || pullJobId !== null,
		lastPullJobId,
		pullProgress: jobQuery.data?.progress.progress ?? 0,
		handleDeleteModel,
		isDeleting: deleteMutation.isPending,
	};
};

export default useAIProvidersSettings;
