import { useInfiniteQuery } from '@tanstack/react-query';
import { listTakeoutImports } from '@/service/takeout';
import type { TakeoutImport } from '@/types/takeout';
import { extractBackendErrorMessage } from '@/features/files/fileActions/bulkOutcome';
import { getNextPageNumber } from '@/shared/pagination/getNextPageNumber';
import useRetryFailedPage from '@/shared/hooks/useRetryFailedPage';

export const takeoutImportHistoryPageSize = 50;

export const takeoutImportHistoryQueryKey = ['takeout-imports', 'history'] as const;

const dedupeById = (takeoutImports: TakeoutImport[]): TakeoutImport[] => {
	const seenIds = new Set<number>();
	return takeoutImports.filter((takeoutImport) => {
		if (seenIds.has(takeoutImport.id)) return false;
		seenIds.add(takeoutImport.id);
		return true;
	});
};

const useTakeoutImportHistory = () => {
	const historyQuery = useInfiniteQuery({
		queryKey: takeoutImportHistoryQueryKey,
		queryFn: ({ pageParam = 1 }) =>
			listTakeoutImports({ page: pageParam, pageSize: takeoutImportHistoryPageSize }),
		initialPageParam: 1,
		getNextPageParam: getNextPageNumber,
	});
	const retry = useRetryFailedPage(historyQuery);

	const takeoutImports = dedupeById(
		historyQuery.data?.pages.flatMap((page) => page?.items ?? []) ?? []
	);

	return {
		takeoutImports,
		isLoading: historyQuery.isPending,
		isError: historyQuery.isError,
		isNextPageError: historyQuery.isFetchNextPageError,
		hasNextPage: Boolean(historyQuery.hasNextPage),
		isFetchingNextPage: historyQuery.isFetchingNextPage,
		fetchNextPage: () => {
			void historyQuery.fetchNextPage();
		},
		errorMessage: extractBackendErrorMessage(historyQuery.error),
		retry,
	};
};

export default useTakeoutImportHistory;
