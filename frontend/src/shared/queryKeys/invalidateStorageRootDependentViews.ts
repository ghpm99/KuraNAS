import type { InvalidateQueryFilters, QueryClient } from '@tanstack/react-query';
import { allFileQueryKeys } from './fileQueryKeys';
import { invalidateStarredViews } from './invalidateStarredViews';
import { invalidateVideoViews } from './invalidateVideoViews';
import { isMusicMetadataDependentQuery } from './isMusicMetadataDependentQuery';

const indexedContentQueryRoots = [
    'images',
    'analytics',
    'home',
    'global-search',
    'global-search-ai',
    'libraries',
    'documents-search',
    'files-tree-root',
    'files-tree-children',
];

const indexedContentInvalidations: InvalidateQueryFilters[] = [
    ...allFileQueryKeys.map((queryRoot) => ({ queryKey: [queryRoot] })),
    ...indexedContentQueryRoots.map((queryRoot) => ({ queryKey: [queryRoot] })),
    { predicate: isMusicMetadataDependentQuery },
];

export const invalidateStorageRootDependentViews = (queryClient: QueryClient): Promise<unknown> =>
    Promise.all([
        invalidateStarredViews(queryClient),
        invalidateVideoViews(queryClient),
        ...indexedContentInvalidations.map((filters) => queryClient.invalidateQueries(filters)),
    ]);
