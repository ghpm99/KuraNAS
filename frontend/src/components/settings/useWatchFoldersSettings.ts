import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import { useCallback, useState } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { settingsStaleTimeMs } from '@/components/providers/queryFreshness';
import {
	createWatchFolder,
	deleteWatchFolder,
	getWatchFolders,
	setWatchFolderEnabled,
} from '@/service/watchFolders';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { WatchFolderDto } from '@/types/watchFolders';

const watchFoldersQueryKey = ['watch-folders'];

const useWatchFoldersSettings = () => {
	const { t } = useI18n();
	const { enqueueSnackbar } = useSnackbar();
	const queryClient = useQueryClient();
	const [path, setPathValue] = useState('');
	const [addErrorMessage, setAddErrorMessage] = useState<string | undefined>(undefined);
	const [folderPendingRemoval, setFolderPendingRemoval] = useState<WatchFolderDto | null>(null);
	const [busyFolderIds, setBusyFolderIds] = useState<number[]>([]);

	const foldersQuery = useQuery({
		queryKey: watchFoldersQueryKey,
		staleTime: settingsStaleTimeMs,
		refetchOnWindowFocus: false,
		queryFn: getWatchFolders,
		retry: false,
	});

	const invalidate = useCallback(() => {
		void queryClient.invalidateQueries({ queryKey: watchFoldersQueryKey });
	}, [queryClient]);

	const createMutation = useMutation({ mutationFn: createWatchFolder, onSuccess: invalidate });
	const enabledMutation = useMutation({
		mutationFn: ({ id, enabled }: { id: number; enabled: boolean }) =>
			setWatchFolderEnabled(id, enabled),
		onSuccess: invalidate,
	});
	const deleteMutation = useMutation({ mutationFn: deleteWatchFolder, onSuccess: invalidate });

	const markFolderBusy = useCallback((folderId: number) => {
		setBusyFolderIds((current) => [...current, folderId]);
	}, []);

	const releaseFolderBusy = useCallback((folderId: number) => {
		setBusyFolderIds((current) => current.filter((busyFolderId) => busyFolderId !== folderId));
	}, []);

	const isFolderBusy = useCallback((folderId: number) => busyFolderIds.includes(folderId), [busyFolderIds]);

	const notifyError = useCallback(
		(error: unknown) => {
			enqueueSnackbar(extractBackendErrorMessage(error) ?? t('SETTINGS_WATCH_FOLDERS_SAVE_ERROR'), {
				variant: 'error',
			});
		},
		[enqueueSnackbar, t]
	);

	const setPath = useCallback((nextPath: string) => {
		setPathValue(nextPath);
		setAddErrorMessage(undefined);
	}, []);

	const handleAdd = useCallback(async () => {
		setAddErrorMessage(undefined);
		try {
			await createMutation.mutateAsync({ path: path.trim() });
			setPathValue('');
			enqueueSnackbar(t('SETTINGS_WATCH_FOLDERS_ADDED'), { variant: 'success' });
		} catch (error) {
			setAddErrorMessage(extractBackendErrorMessage(error) ?? t('SETTINGS_WATCH_FOLDERS_SAVE_ERROR'));
		}
	}, [createMutation, enqueueSnackbar, path, t]);

	const handleSetEnabled = useCallback(
		async (folderId: number, enabled: boolean) => {
			markFolderBusy(folderId);
			try {
				await enabledMutation.mutateAsync({ id: folderId, enabled });
				enqueueSnackbar(
					t(enabled ? 'SETTINGS_WATCH_FOLDERS_RESUMED' : 'SETTINGS_WATCH_FOLDERS_PAUSED'),
					{ variant: 'success' }
				);
			} catch (error) {
				notifyError(error);
			} finally {
				releaseFolderBusy(folderId);
			}
		},
		[enabledMutation, enqueueSnackbar, markFolderBusy, notifyError, releaseFolderBusy, t]
	);

	const requestRemoval = useCallback((folder: WatchFolderDto) => setFolderPendingRemoval(folder), []);
	const cancelRemoval = useCallback(() => setFolderPendingRemoval(null), []);

	const confirmRemoval = useCallback(async () => {
		if (folderPendingRemoval === null) {
			return;
		}
		const removedFolderId = folderPendingRemoval.id;
		markFolderBusy(removedFolderId);
		try {
			await deleteMutation.mutateAsync(removedFolderId);
			enqueueSnackbar(t('SETTINGS_WATCH_FOLDERS_REMOVED'), { variant: 'success' });
		} catch (error) {
			notifyError(error);
		} finally {
			releaseFolderBusy(removedFolderId);
			setFolderPendingRemoval(null);
		}
	}, [deleteMutation, enqueueSnackbar, folderPendingRemoval, markFolderBusy, notifyError, releaseFolderBusy, t]);

	return {
		t,
		folders: foldersQuery.data ?? [],
		isLoading: foldersQuery.isLoading,
		hasError: foldersQuery.isError === true,
		loadErrorMessage: extractBackendErrorMessage(foldersQuery.error),
		retryLoad: () => void foldersQuery.refetch(),
		path,
		setPath,
		addErrorMessage,
		isAddingFolder: createMutation.isPending === true,
		handleAdd,
		isFolderBusy,
		handleSetEnabled,
		folderPendingRemoval,
		isRemoving: deleteMutation.isPending === true,
		requestRemoval,
		cancelRemoval,
		confirmRemoval,
	};
};

export default useWatchFoldersSettings;
