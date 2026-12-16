import { useInfiniteQuery } from '@tanstack/react-query';
import { listVaultItems } from '@/service/vault';
import { getNextPageNumber } from '@/shared/pagination/getNextPageNumber';
import useReloadInfiniteListFromStart from '@/shared/hooks/useReloadInfiniteListFromStart';
import useRetryFailedPage from '@/shared/hooks/useRetryFailedPage';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { VaultItemDto } from '@/types/vault';
import { vaultItemsQueryKey } from './vaultQueryKeys';
import { useVaultSession } from './vaultSessionContext';
import useVaultRequest from './useVaultRequest';

export const vaultItemsPageSize = 50;

const dedupeById = (items: VaultItemDto[]): VaultItemDto[] => {
    const seenIds = new Set<number>();
    return items.filter((item) => {
        if (seenIds.has(item.id)) return false;
        seenIds.add(item.id);
        return true;
    });
};

const useVaultItems = (searchText: string) => {
    const { sessionToken } = useVaultSession();
    const runVaultRequest = useVaultRequest();
    const itemsQueryKey = [...vaultItemsQueryKey, searchText];

    const itemsQuery = useInfiniteQuery({
        queryKey: itemsQueryKey,
        queryFn: ({ pageParam = 1 }) =>
            runVaultRequest((token) =>
                listVaultItems(searchText, pageParam, vaultItemsPageSize, token)
            ),
        initialPageParam: 1,
        getNextPageParam: getNextPageNumber,
        enabled: Boolean(sessionToken),
        retry: false,
        refetchOnWindowFocus: false,
    });

    const retryFailedPage = useRetryFailedPage(itemsQuery);
    const reloadFromStart = useReloadInfiniteListFromStart(itemsQueryKey, itemsQuery);

    return {
        items: dedupeById(itemsQuery.data?.pages.flatMap((page) => page?.items ?? []) ?? []),
        isLoading: itemsQuery.isPending,
        isError: itemsQuery.isError,
        isNextPageError: itemsQuery.isFetchNextPageError,
        hasNextPage: Boolean(itemsQuery.hasNextPage),
        isFetchingNextPage: itemsQuery.isFetchingNextPage,
        errorMessage: extractBackendErrorMessage(itemsQuery.error),
        fetchNextPage: () => {
            void itemsQuery.fetchNextPage();
        },
        retryFailedPage,
        reload: () => {
            void reloadFromStart();
        },
    };
};

export default useVaultItems;
