import useI18n from '@/components/i18n/provider/i18nContext';
import {
	createStorageRoot,
	deleteStorageRoot,
	getStorageRoots,
	updateStorageRoot,
} from '@/service/storageRoots';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import { useCallback, useState } from 'react';
import { settingsStaleTimeMs } from '@/components/providers/queryFreshness';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { StorageRootDto } from '@/types/storageRoots';

const useStorageRootsSettings = () => {
	const { t } = useI18n();
	const { enqueueSnackbar } = useSnackbar();
	const queryClient = useQueryClient();
	const [path, setPath] = useState('');
	const [label, setLabel] = useState('');
	const [rootPendingRemoval, setRootPendingRemoval] = useState<StorageRootDto | null>(null);
	const [indexingJobIdsByRootId, setIndexingJobIdsByRootId] = useState<Record<number, number>>({});

	const trackIndexingJob = useCallback((savedRoot: StorageRootDto | undefined) => {
		const indexingJobId = savedRoot?.indexing_job_id;
		if (savedRoot === undefined || typeof indexingJobId !== 'number') {
			return;
		}
		setIndexingJobIdsByRootId((current) => ({ ...current, [savedRoot.id]: indexingJobId }));
	}, []);

	const rootsQuery = useQuery({
		queryKey: ['storage-roots'],
		staleTime: settingsStaleTimeMs,
		refetchOnWindowFocus: false,
		queryFn: getStorageRoots,
		retry: false,
	});

	const invalidate = useCallback(() => {
		void queryClient.invalidateQueries({ queryKey: ['storage-roots'] });
		void queryClient.invalidateQueries({ queryKey: ['files'] });
	}, [queryClient]);

	const notifyError = useCallback(
		(error: unknown) => {
			const backendMessage = extractBackendErrorMessage(error);
			enqueueSnackbar(backendMessage ?? t('SETTINGS_STORAGE_ROOTS_SAVE_ERROR'), {
				variant: 'error',
			});
		},
		[enqueueSnackbar, t]
	);

	const createMutation = useMutation({
		mutationFn: createStorageRoot,
		onSuccess: invalidate,
	});
	const updateMutation = useMutation({
		mutationFn: ({ id, enabled }: { id: number; enabled: boolean }) =>
			updateStorageRoot(id, { enabled }),
		onSuccess: invalidate,
	});
	const deleteMutation = useMutation({
		mutationFn: deleteStorageRoot,
		onSuccess: invalidate,
	});

	const handleAdd = useCallback(async () => {
		const trimmedPath = path.trim();
		if (trimmedPath.length === 0) {
			return;
		}
		try {
			const createdRoot = await createMutation.mutateAsync({ path: trimmedPath, label: label.trim() });
			trackIndexingJob(createdRoot);
			setPath('');
			setLabel('');
			enqueueSnackbar(t('SETTINGS_STORAGE_ROOTS_SAVED'), { variant: 'success' });
		} catch (error) {
			notifyError(error);
		}
	}, [createMutation, enqueueSnackbar, label, notifyError, path, t, trackIndexingJob]);

	const handleToggle = useCallback(
		async (id: number, enabled: boolean) => {
			try {
				const updatedRoot = await updateMutation.mutateAsync({ id, enabled });
				trackIndexingJob(updatedRoot);
				enqueueSnackbar(t('SETTINGS_STORAGE_ROOTS_SAVED'), { variant: 'success' });
			} catch (error) {
				notifyError(error);
			}
		},
		[enqueueSnackbar, notifyError, t, trackIndexingJob, updateMutation]
	);

	const requestRemoval = useCallback((root: StorageRootDto) => setRootPendingRemoval(root), []);
	const cancelRemoval = useCallback(() => setRootPendingRemoval(null), []);

	const confirmRemoval = useCallback(async () => {
		if (rootPendingRemoval === null) {
			return;
		}
		try {
			await deleteMutation.mutateAsync(rootPendingRemoval.id);
			enqueueSnackbar(t('SETTINGS_STORAGE_ROOTS_REMOVED'), { variant: 'success' });
		} catch (error) {
			notifyError(error);
		} finally {
			setRootPendingRemoval(null);
		}
	}, [deleteMutation, enqueueSnackbar, notifyError, rootPendingRemoval, t]);

	const hasInvalidPayload = rootsQuery.isSuccess === true && !Array.isArray(rootsQuery.data);
	const roots = Array.isArray(rootsQuery.data) ? rootsQuery.data : [];

	return {
		t,
		roots,
		primaryRootId: roots[0]?.id,
		isLoading: rootsQuery.isLoading,
		isSaving: createMutation.isPending || updateMutation.isPending || deleteMutation.isPending,
		hasError: rootsQuery.isError === true || hasInvalidPayload,
		loadErrorMessage: extractBackendErrorMessage(rootsQuery.error),
		retryLoad: () => void rootsQuery.refetch(),
		path,
		label,
		setPath,
		setLabel,
		handleAdd,
		handleToggle,
		indexingJobIdsByRootId,
		rootPendingRemoval,
		isRemoving: deleteMutation.isPending === true,
		requestRemoval,
		cancelRemoval,
		confirmRemoval,
	};
};

export default useStorageRootsSettings;
