import { FileType } from '@/utils';
import {
    keepPreviousData,
    useInfiniteQuery,
    useMutation,
    useQuery,
    useQueryClient,
} from '@tanstack/react-query';
import { useCallback, useEffect, useMemo, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import {
    copyFile as copyFileService,
    createFolder as createFolderService,
    deleteFile as deleteFileService,
    getFileByPath,
    getFilesTree,
    getRecentAccessByFileId,
    getRecentlyAccessedFiles,
    getRecentlyChangedFiles,
    getStarredFiles,
    moveFile as moveFileService,
    renameFile as renameFileService,
    setFileStarred,
    setFilesStarred as setFilesStarredService,
    type StarredKind,
    type StarredSort,
} from '@/service/files';
import { promoteFileToHot as promoteFileToHotService } from '@/service/tiering';
import {
    FileContextProvider,
    FileContextType,
    FileData,
    FileListCategoryType,
    FilesSort,
    PaginationResponse,
} from './fileContext';
import FileSelectionProvider from '../../selection/fileSelectionProvider';
import { loadFilesSort, saveFilesSort } from './filesSortPreference';
import { loadStarredSort, saveStarredSort } from './starredSortPreference';
import {
    addChildrenToTree,
    extractFilePath,
    findItemInTree,
    findTrailByIdInTree,
} from './fileProviderUtils';
import { buildBrowserUrl, getFileBrowserRootPath } from '@/app/routes';
import useExpandTreeAlongAncestors from './useExpandTreeAlongAncestors';
import { extractBackendErrorMessage } from '../../fileActions/bulkOutcome';
import { allFileQueryKeys, searchQueryKey } from '@/shared/queryKeys/fileQueryKeys';
import { listingStaleTimeMs } from '@/components/providers/queryFreshness';
import { invalidateStarredViews } from '@/shared/queryKeys/invalidateStarredViews';
import useRetryFailedPage from '@/shared/hooks/useRetryFailedPage';
import useReindexJob from '@/shared/hooks/useReindexJob';
import { invalidateStorageRootDependentViews } from '@/shared/queryKeys/invalidateStorageRootDependentViews';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useSnackbar } from 'notistack';
import {
    applyStarredToFile,
    applyStarredToListing,
    type FileListingCache,
} from './fileStarredCache';

const pageSize = 60;

const listingQueryKey = ['files'] as const;
const openedItemQueryKey = ['files-path'] as const;

type StarredVariables = { fileId: number; isStarred: boolean };
type StarredBatchVariables = { fileIds: number[]; isStarred: boolean };
type StarredCacheSnapshot = [readonly unknown[], unknown];

const joinPath = (parentPath: string | undefined, name: string | undefined) =>
    `${parentPath === '/' ? '' : (parentPath ?? '')}/${name ?? ''}`;

const isGlobalListing = (filter: FileListCategoryType, parentId: number | null) =>
    parentId === null && filter !== 'all';

type StarredListingParams = { kind: StarredKind; sort: StarredSort };

const fetchGlobalListing = (
    filter: FileListCategoryType,
    page: number,
    starredListing: StarredListingParams | null
): Promise<PaginationResponse> => {
    const params = { page, pageSize };
    if (filter === 'starred') return getStarredFiles({ ...params, ...starredListing });
    if (filter === 'changed') return getRecentlyChangedFiles(params);
    return getRecentlyAccessedFiles(params);
};

const FileProvider = ({ children }: { children: React.ReactNode }) => {
    const location = useLocation();
    const navigate = useNavigate();
    const queryClient = useQueryClient();
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();

    const browserRootPath = getFileBrowserRootPath(location.pathname);
    const currentFilePath = extractFilePath(location.pathname);

    const { data: resolvedItem } = useQuery({
        queryKey: ['files-path', currentFilePath],
        queryFn: () => getFileByPath(currentFilePath),
        enabled: currentFilePath.length > 0,
        staleTime: 30_000,
        placeholderData: keepPreviousData,
    });

    const selectedItemId = currentFilePath ? (resolvedItem?.id ?? null) : null;

    const [accumulatedFileTree, setFileTree] = useState<FileData[]>([]);
    const [fileListFilter, setFileListFilter] = useState<FileListCategoryType>('all');
    const [filesSort, setFilesSortState] = useState<FilesSort>(loadFilesSort);

    const setFilesSort = useCallback((nextSort: FilesSort) => {
        saveFilesSort(nextSort);
        setFilesSortState(nextSort);
    }, []);

    const [starredKind, setStarredKind] = useState<StarredKind>('all');
    const [starredSort, setStarredSortState] = useState<StarredSort>(loadStarredSort);

    const setStarredSort = useCallback((nextSort: StarredSort) => {
        saveStarredSort(nextSort);
        setStarredSortState(nextSort);
    }, []);

    useExpandTreeAlongAncestors({ selectedItemId, filesSort, setFileTree });

    // Snapshot derived from resolvedItem — no state/effect needed
    const selectedItemSnapshot = currentFilePath ? (resolvedItem ?? null) : null;

    const queryParams = useMemo(
        () => ({
            page_size: pageSize,
            file_parent: selectedItemId ?? undefined,
        }),
        [selectedItemId]
    );

    const starredListing = useMemo<StarredListingParams | null>(
        () =>
            fileListFilter === 'starred' && selectedItemId === null
                ? { kind: starredKind, sort: starredSort }
                : null,
        [fileListFilter, selectedItemId, starredKind, starredSort]
    );

    const {
        status,
        error,
        data,
        refetch,
        fetchNextPage,
        hasNextPage,
        isFetchingNextPage,
        isFetchNextPageError,
    } = useInfiniteQuery({
        queryKey: ['files', queryParams, fileListFilter, filesSort, starredListing],
        queryFn: ({ pageParam = 1 }): Promise<PaginationResponse> =>
            isGlobalListing(fileListFilter, selectedItemId)
                ? fetchGlobalListing(fileListFilter, pageParam, starredListing)
                : getFilesTree({
                      page: pageParam,
                      pageSize,
                      fileParent: selectedItemId ?? undefined,
                      category: selectedItemId ? 'all' : fileListFilter,
                      sort: filesSort,
                  }),
        initialPageParam: 1,
        getNextPageParam: (lastPage) => {
            if (lastPage.pagination.has_next) {
                return lastPage.pagination.page + 1;
            }
            return undefined;
        },
        staleTime: listingStaleTimeMs,
    });

    const retryListing = useRetryFailedPage({ isFetchNextPageError, fetchNextPage, refetch });

    const loadedItems = useMemo(
        () => data?.pages.flatMap((page) => page?.items ?? []) ?? [],
        [data]
    );

    const fileTree = useMemo(
        () =>
            selectedItemId && data
                ? addChildrenToTree(accumulatedFileTree, selectedItemId, loadedItems)
                : accumulatedFileTree,
        [accumulatedFileTree, selectedItemId, data, loadedItems]
    );

    const { data: fileAccessData, isLoading: isLoadingAccessData } = useQuery({
        queryKey: ['filesRecent', 'tree', selectedItemId],
        queryFn: async () => {
            if (!selectedItemId) return [];
            const fromTree = findItemInTree(fileTree, selectedItemId);
            const item = fromTree ?? selectedItemSnapshot;
            if (item?.type !== FileType.File) return [];

            return getRecentAccessByFileId(selectedItemId);
        },
        staleTime: 0,
    });

    const applyStarredToCaches = useCallback(
        (fileIds: readonly number[], isStarred: boolean) => {
            queryClient
                .getQueriesData<FileListingCache>({ queryKey: listingQueryKey })
                .forEach(([queryKey, cache]) => {
                    queryClient.setQueryData(
                        queryKey,
                        applyStarredToListing(cache, queryKey, fileIds, isStarred)
                    );
                });
            queryClient
                .getQueriesData<FileData | null>({ queryKey: openedItemQueryKey })
                .forEach(([queryKey, cachedFile]) => {
                    queryClient.setQueryData(
                        queryKey,
                        applyStarredToFile(cachedFile, fileIds, isStarred)
                    );
                });
        },
        [queryClient]
    );

    const snapshotStarredCaches = useCallback(async () => {
        await queryClient.cancelQueries({ queryKey: listingQueryKey });
        await queryClient.cancelQueries({ queryKey: openedItemQueryKey });
        return [
            ...queryClient.getQueriesData({ queryKey: listingQueryKey }),
            ...queryClient.getQueriesData({ queryKey: openedItemQueryKey }),
        ];
    }, [queryClient]);

    const restoreStarredCaches = useCallback(
        (snapshots: StarredCacheSnapshot[] | undefined) => {
            snapshots?.forEach(([queryKey, cache]) => {
                queryClient.setQueryData(queryKey, cache);
            });
        },
        [queryClient]
    );

    const notifyStarredFailure = useCallback(
        (error: unknown) => {
            enqueueSnackbar(extractBackendErrorMessage(error) ?? t('ERROR_FAVORITE_FAILED'), {
                variant: 'error',
            });
        },
        [enqueueSnackbar, t]
    );

    const refreshStarredViews = useCallback(() => {
        queryClient.invalidateQueries({ queryKey: listingQueryKey });
        queryClient.invalidateQueries({ queryKey: [searchQueryKey] });
        invalidateStarredViews(queryClient);
    }, [queryClient]);

    const { mutate: updateStarredFile } = useMutation({
        mutationFn: ({ fileId, isStarred }: StarredVariables) => setFileStarred(fileId, isStarred),
        onMutate: async ({ fileId, isStarred }) => {
            const snapshots = await snapshotStarredCaches();
            applyStarredToCaches([fileId], isStarred);
            return { snapshots };
        },
        onSuccess: (starredState) => {
            applyStarredToCaches([starredState.id], starredState.starred);
        },
        onError: (error, _variables, context) => {
            restoreStarredCaches(context?.snapshots);
            notifyStarredFailure(error);
        },
        onSettled: refreshStarredViews,
    });

    const { mutateAsync: updateFilesStarred } = useMutation({
        mutationFn: ({ fileIds, isStarred }: StarredBatchVariables) =>
            setFilesStarredService(fileIds, isStarred),
        onMutate: async ({ fileIds, isStarred }) => {
            const snapshots = await snapshotStarredCaches();
            applyStarredToCaches(fileIds, isStarred);
            return { snapshots };
        },
        onSuccess: (batchResult, _variables, context) => {
            if (batchResult.not_found_ids.length === 0) return;
            restoreStarredCaches(context?.snapshots);
            applyStarredToCaches(batchResult.updated_ids, batchResult.starred);
        },
        onError: (_error, _variables, context) => {
            restoreStarredCaches(context?.snapshots);
        },
        onSettled: refreshStarredViews,
    });

    const setFilesStarred = useCallback(
        async (fileIds: number[], isStarred: boolean) => {
            const batchResult = await updateFilesStarred({ fileIds, isStarred });
            return batchResult.updated_ids;
        },
        [updateFilesStarred]
    );

    const invalidateFileQueries = useCallback(async () => {
        await Promise.all(
            allFileQueryKeys.map((queryKey) =>
                queryClient.invalidateQueries({ queryKey: [queryKey] })
            )
        );
    }, [queryClient]);

    const promoteFileToHot = useCallback(
        async (id: number) => {
            await promoteFileToHotService(id);
            await invalidateFileQueries();
        },
        [invalidateFileQueries]
    );

    const {
        start: startReindex,
        isRunning: isReindexing,
        progress: reindexProgressPercent,
    } = useReindexJob({
        onFinished: () => {
            void invalidateStorageRootDependentViews(queryClient);
        },
    });

    const openedFolderId =
        selectedItemSnapshot?.type === FileType.Directory ? selectedItemSnapshot.id : undefined;
    const canReindexOpenedFolder = openedFolderId !== undefined;

    const reindexOpenedFolder = useCallback(() => {
        if (openedFolderId === undefined) return;
        void startReindex({ scope: 'folder', folderId: openedFolderId });
    }, [openedFolderId, startReindex]);

    const createFolder = useCallback(
        async (name: string, parentId?: number) => {
            await createFolderService(name, parentId);
            await refetch();
        },
        [refetch]
    );

    const openedItemId = currentFilePath ? resolvedItem?.id : undefined;
    const openedItemParentPath = resolvedItem?.parent_path;
    const openedItemName = resolvedItem?.name;

    const discardOpenedItemPathQuery = useCallback(() => {
        queryClient.removeQueries({ queryKey: ['files-path', currentFilePath] });
    }, [queryClient, currentFilePath]);

    const moveFile = useCallback(
        async (sourceId: number, destinationFolderId?: number, destinationPath?: string) => {
            const movedPath = await moveFileService(sourceId, destinationFolderId, destinationPath);
            if (sourceId === openedItemId) {
                discardOpenedItemPathQuery();
                navigate(buildBrowserUrl(browserRootPath, movedPath));
            }
            await invalidateFileQueries();
        },
        [openedItemId, browserRootPath, discardOpenedItemPathQuery, navigate, invalidateFileQueries]
    );

    const copyFile = useCallback(
        async (
            sourceId: number,
            destinationFolderId?: number,
            destinationPath?: string,
            newName?: string
        ) => {
            await copyFileService(sourceId, destinationFolderId, destinationPath, newName);
            await refetch();
        },
        [refetch]
    );

    const renameFile = useCallback(
        async (id: number, newName: string) => {
            const renamedPath = await renameFileService(id, newName);
            if (id === openedItemId) {
                discardOpenedItemPathQuery();
                navigate(
                    buildBrowserUrl(
                        browserRootPath,
                        renamedPath || joinPath(openedItemParentPath, newName || openedItemName)
                    )
                );
            }
            await invalidateFileQueries();
        },
        [
            openedItemId,
            openedItemParentPath,
            openedItemName,
            browserRootPath,
            discardOpenedItemPathQuery,
            navigate,
            invalidateFileQueries,
        ]
    );

    const deleteFile = useCallback(
        async (id: number, permanent = false) => {
            await deleteFileService(id, permanent);
            if (id === openedItemId) {
                discardOpenedItemPathQuery();
                navigate(
                    buildBrowserUrl(
                        browserRootPath,
                        openedItemParentPath === '/' ? '' : (openedItemParentPath ?? '')
                    )
                );
            }
            await invalidateFileQueries();
        },
        [
            openedItemId,
            openedItemParentPath,
            browserRootPath,
            discardOpenedItemPathQuery,
            navigate,
            invalidateFileQueries,
        ]
    );

    // Update file tree when data arrives (deferred to avoid cascading renders)
    useEffect(() => {
        if (!data) return;
        const nextItems = loadedItems;
        let cancelled = false;
        if (selectedItemId) {
            queueMicrotask(() => {
                if (cancelled) return;
                setFileTree((currentTree) =>
                    addChildrenToTree(currentTree, selectedItemId, nextItems)
                );
            });
            return () => {
                cancelled = true;
            };
        }
        queueMicrotask(() => {
            if (!cancelled) {
                setFileTree(nextItems);
            }
        });
        return () => {
            cancelled = true;
        };
    }, [data, loadedItems, selectedItemId]);

    // Compute expanded items from the selected item's trail in the tree (derived, not state)
    const expandedItems = useMemo(() => {
        if (!selectedItemId) return [];
        const trail = findTrailByIdInTree(fileTree, selectedItemId);
        if (trail && trail.length > 0) {
            return trail.map((item) => item.id);
        }
        return [];
    }, [selectedItemId, fileTree]);

    // Build effective selected item: tree lookup → snapshot with children
    const effectiveSelectedItem = useMemo(() => {
        if (!selectedItemId) return null;

        const fromTree = findItemInTree(fileTree, selectedItemId);
        if (fromTree) return fromTree;

        if (selectedItemSnapshot && selectedItemSnapshot.type === FileType.Directory && data) {
            return { ...selectedItemSnapshot, file_children: loadedItems };
        }

        return selectedItemSnapshot;
    }, [selectedItemId, fileTree, selectedItemSnapshot, data, loadedItems]);

    // Navigate via URL (push for browser history)
    const handleSelectItem = useCallback(
        (item: FileData | null) => {
            if (!item) {
                navigate(buildBrowserUrl(browserRootPath, ''));
                return;
            }
            navigate(buildBrowserUrl(browserRootPath, item.path));
        },
        [navigate, browserRootPath]
    );

    const handleStarredItem = useCallback(
        (itemId: number) => {
            const currentFile =
                findItemInTree(fileTree, itemId) ??
                (selectedItemSnapshot?.id === itemId ? selectedItemSnapshot : null);
            updateStarredFile({ fileId: itemId, isStarred: !currentFile?.starred });
        },
        [updateStarredFile, fileTree, selectedItemSnapshot]
    );

    const contextValue: FileContextType = useMemo(
        () => ({
            files: fileTree || [],
            status: status,
            listingErrorMessage: extractBackendErrorMessage(error),
            retryListing,
            browserRootPath,
            selectedItem: effectiveSelectedItem,
            handleSelectItem,
            expandedItems,
            recentAccessFiles: fileAccessData || [],
            isLoadingAccessData: isLoadingAccessData,
            fileListFilter,
            setFileListFilter,
            filesSort,
            setFilesSort,
            starredKind,
            setStarredKind,
            starredSort,
            setStarredSort,
            handleStarredItem,
            setFilesStarred,
            createFolder,
            moveFile,
            copyFile,
            renameFile,
            deleteFile,
            promoteFileToHot,
            reindexOpenedFolder,
            canReindexOpenedFolder,
            isReindexing,
            reindexProgressPercent,
            fetchNextPage: () => {
                fetchNextPage();
            },
            hasNextPage: Boolean(hasNextPage),
            isFetchingNextPage: Boolean(isFetchingNextPage),
            isFetchNextPageError: Boolean(isFetchNextPageError),
        }),
        [
            fileTree,
            status,
            error,
            retryListing,
            browserRootPath,
            effectiveSelectedItem,
            handleSelectItem,
            expandedItems,
            fileAccessData,
            isLoadingAccessData,
            fileListFilter,
            filesSort,
            setFilesSort,
            starredKind,
            starredSort,
            setStarredSort,
            handleStarredItem,
            setFilesStarred,
            createFolder,
            moveFile,
            copyFile,
            renameFile,
            deleteFile,
            promoteFileToHot,
            reindexOpenedFolder,
            canReindexOpenedFolder,
            isReindexing,
            reindexProgressPercent,
            fetchNextPage,
            hasNextPage,
            isFetchingNextPage,
            isFetchNextPageError,
        ]
    );
    const selectionScopeKey = `${selectedItemId ?? 'root'}:${fileListFilter}`;

    return (
        <FileContextProvider value={contextValue}>
            <FileSelectionProvider scopeKey={selectionScopeKey}>{children}</FileSelectionProvider>
        </FileContextProvider>
    );
};

export default FileProvider;
