import useI18n from '@/components/i18n/provider/i18nContext';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { getLibraries, updateLibrary } from '@/service/libraries';
import type { LibraryCategory, LibraryDto } from '@/types/libraries';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import { useCallback, useMemo, useState } from 'react';
import { settingsStaleTimeMs } from '@/components/providers/queryFreshness';

const orderedCategories: LibraryCategory[] = ['images', 'music', 'videos', 'documents'];

const useLibrarySettings = () => {
	const { t } = useI18n();
	const { enqueueSnackbar } = useSnackbar();
	const queryClient = useQueryClient();
	const librariesQuery = useQuery({
		queryKey: ['libraries'],
		staleTime: settingsStaleTimeMs,
		refetchOnWindowFocus: false,
		queryFn: getLibraries,
		retry: false,
	});
	const updateMutation = useMutation({
		mutationFn: ({ category, path }: { category: LibraryCategory; path: string }) =>
			updateLibrary(category, { path }),
		onSuccess: (updatedLibrary) => {
			queryClient.setQueryData<LibraryDto[]>(['libraries'], (currentLibraries = []) => {
				const hasUpdatedCategory = currentLibraries.some(
					(library) => library.category === updatedLibrary.category
				);
				if (!hasUpdatedCategory) {
					return [...currentLibraries, updatedLibrary];
				}
				return currentLibraries.map((library) =>
					library.category === updatedLibrary.category ? updatedLibrary : library
				);
			});
		},
	});
	const [editedPaths, setEditedPaths] = useState<Partial<Record<LibraryCategory, string>>>({});
	const [saveErrorMessages, setSaveErrorMessages] = useState<
		Partial<Record<LibraryCategory, string>>
	>({});
	const [savingCategories, setSavingCategories] = useState<LibraryCategory[]>([]);

	const libraries = useMemo(() => {
		const loadedLibraries = librariesQuery.data ?? [];
		const loadedLibraryByCategory = new Map<LibraryCategory, LibraryDto>();
		for (const library of loadedLibraries) {
			loadedLibraryByCategory.set(library.category, library);
		}
		return orderedCategories.map((category) => ({
			category,
			path: editedPaths[category] ?? loadedLibraryByCategory.get(category)?.path ?? '',
			originalPath: loadedLibraryByCategory.get(category)?.path ?? '',
			saveErrorMessage: saveErrorMessages[category],
		}));
	}, [editedPaths, librariesQuery.data, saveErrorMessages]);

	const getCategoryLabel = useCallback(
		(category: LibraryCategory) => {
			switch (category) {
				case 'images':
					return t('LIBRARY_IMAGES');
				case 'music':
					return t('LIBRARY_MUSIC');
				case 'videos':
					return t('LIBRARY_VIDEOS');
				case 'documents':
					return t('LIBRARY_DOCUMENTS');
				default:
					return category;
			}
		},
		[t]
	);

	const setPath = useCallback((category: LibraryCategory, path: string) => {
		setEditedPaths((current) => ({
			...current,
			[category]: path,
		}));
		setSaveErrorMessages((current) => ({ ...current, [category]: undefined }));
	}, []);

	const handleSave = useCallback(
		async (category: LibraryCategory) => {
			const path =
				(editedPaths[category] ??
					librariesQuery.data?.find((library) => library.category === category)?.path ??
					'').trim();
			setSavingCategories((current) => [...current, category]);
			setSaveErrorMessages((current) => ({ ...current, [category]: undefined }));
			try {
				await updateMutation.mutateAsync({ category, path });
				setEditedPaths((current) => ({
					...current,
					[category]: path,
				}));
				enqueueSnackbar(t('SETTINGS_LIBRARY_SAVED'), { variant: 'success' });
			} catch (error) {
				setSaveErrorMessages((current) => ({
					...current,
					[category]: extractBackendErrorMessage(error) ?? t('SETTINGS_LIBRARY_SAVE_ERROR'),
				}));
			} finally {
				setSavingCategories((current) =>
					current.filter((savingCategory) => savingCategory !== category)
				);
			}
		},
		[editedPaths, enqueueSnackbar, librariesQuery.data, t, updateMutation]
	);

	return {
		t,
		libraries,
		isLoading: librariesQuery.isLoading,
		isCategorySaving: (category: LibraryCategory) => savingCategories.includes(category),
		hasLoadError: librariesQuery.isError,
		loadErrorMessage: extractBackendErrorMessage(librariesQuery.error),
		retryLoad: () => void librariesQuery.refetch(),
		setPath,
		handleSave,
		getCategoryLabel,
	};
};

export default useLibrarySettings;
