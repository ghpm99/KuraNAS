import { useInfiniteQuery } from '@tanstack/react-query';
import { analyticsStaleTimeMs } from '@/components/providers/queryFreshness';
import { listProcessingFailures } from '@/service/analytics';
import useRetryFailedPage from '@/shared/hooks/useRetryFailedPage';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { getNextPageNumber } from '@/shared/pagination/getNextPageNumber';
import type { ProcessingFailure, ProcessingStage } from '@/types/analytics';

export const processingFailuresPageSize = 50;

export const processingFailuresQueryKey = (stage: ProcessingStage | undefined) =>
    ['analytics', 'processing-failures', stage ?? 'all'] as const;

const dedupeByFileAndStage = (failures: ProcessingFailure[]): ProcessingFailure[] => {
    const seenKeys = new Set<string>();
    return failures.filter((failure) => {
        const failureKey = `${failure.file_id}:${failure.stage}`;
        if (seenKeys.has(failureKey)) return false;
        seenKeys.add(failureKey);
        return true;
    });
};

export const useProcessingFailuresPage = (stage: ProcessingStage | undefined) => {
    const query = useInfiniteQuery({
        queryKey: processingFailuresQueryKey(stage),
        queryFn: ({ pageParam }) =>
            listProcessingFailures({
                page: pageParam,
                pageSize: processingFailuresPageSize,
                stage,
            }),
        initialPageParam: 1,
        getNextPageParam: getNextPageNumber,
        retry: false,
        staleTime: analyticsStaleTimeMs,
    });

    const retry = useRetryFailedPage(query);
    const failures = dedupeByFileAndStage(
        query.data?.pages.flatMap((page) => page?.items ?? []) ?? []
    );

    return {
        failures,
        isPending: query.isPending,
        isError: query.isError,
        isFetchNextPageError: query.isFetchNextPageError,
        isFetchingNextPage: query.isFetchingNextPage,
        hasNextPage: Boolean(query.hasNextPage),
        fetchNextPage: () => void query.fetchNextPage(),
        errorMessage: extractBackendErrorMessage(query.error),
        retry,
    };
};
