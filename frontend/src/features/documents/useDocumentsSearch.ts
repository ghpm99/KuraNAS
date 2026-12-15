import { useInfiniteQuery, useQuery } from '@tanstack/react-query';
import { countDocumentSearch, searchDocuments } from '@/service/documents';
import type { DocumentFilters, DocumentSearchResult } from '@/service/documents';
import { extractBackendErrorMessage } from '@/features/files/fileActions/bulkOutcome';
import { getNextPageNumber } from '@/shared/pagination/getNextPageNumber';
import useRetryFailedPage from '@/shared/hooks/useRetryFailedPage';
import useReloadInfiniteListFromStart from '@/shared/hooks/useReloadInfiniteListFromStart';
import { listingStaleTimeMs } from '@/components/providers/queryFreshness';
import { documentsSearchCountQueryKey, documentsSearchQueryKey } from './documentsQueryKeys';

export const documentsSearchPageSize = 60;

const dedupeByFileId = (results: DocumentSearchResult[]): DocumentSearchResult[] => {
    const seenFileIds = new Set<number>();
    return results.filter((result) => {
        if (seenFileIds.has(result.file_id)) return false;
        seenFileIds.add(result.file_id);
        return true;
    });
};

const useDocumentsSearch = (query: string, filters: DocumentFilters) => {
    const searchQueryKey = documentsSearchQueryKey(query, filters);
    const searchQuery = useInfiniteQuery({
        queryKey: searchQueryKey,
        queryFn: ({ pageParam = 1, signal }) =>
            searchDocuments({
                q: query,
                filters,
                page: pageParam,
                pageSize: documentsSearchPageSize,
                signal,
            }),
        initialPageParam: 1,
        getNextPageParam: getNextPageNumber,
        enabled: query !== '',
        staleTime: listingStaleTimeMs,
    });
    const countQuery = useQuery({
        queryKey: documentsSearchCountQueryKey(query, filters),
        queryFn: () => countDocumentSearch(query, filters),
        enabled: query !== '',
        staleTime: listingStaleTimeMs,
    });
    const retry = useRetryFailedPage(searchQuery);
    const reloadSearchFromStart = useReloadInfiniteListFromStart(searchQueryKey, searchQuery);
    const { refetch: refetchCount } = countQuery;

    return {
        results: dedupeByFileId(searchQuery.data?.pages.flatMap((page) => page?.items ?? []) ?? []),
        total: countQuery.data?.total,
        isLoading: searchQuery.isPending,
        isError: searchQuery.isError,
        isNextPageError: searchQuery.isFetchNextPageError,
        hasNextPage: Boolean(searchQuery.hasNextPage),
        isFetchingNextPage: searchQuery.isFetchingNextPage,
        fetchNextPage: () => {
            void searchQuery.fetchNextPage();
        },
        errorMessage: extractBackendErrorMessage(searchQuery.error),
        retry,
        reload: async () => {
            const [searchOutcome] = await Promise.all([reloadSearchFromStart(), refetchCount()]);
            return searchOutcome;
        },
    };
};

export default useDocumentsSearch;
