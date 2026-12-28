import { useInfiniteQuery } from '@tanstack/react-query';
import { listSystemMonitorIncidents } from '@/service/systemMonitor';
import { getNextPageNumber } from '@/shared/pagination/getNextPageNumber';
import useRetryFailedPage from '@/shared/hooks/useRetryFailedPage';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { SystemMonitorFilters, SystemMonitorIncident } from '@/types/systemMonitor';

const incidentsPageSize = 30;

const dedupeById = (incidents: SystemMonitorIncident[]): SystemMonitorIncident[] => [
    ...new Map(incidents.map((incident) => [incident.id, incident])).values(),
];

const useSystemMonitorIncidents = (filters: SystemMonitorFilters) => {
    const incidentsQuery = useInfiniteQuery({
        queryKey: ['system-monitor', 'incidents', filters],
        queryFn: ({ pageParam }) =>
            listSystemMonitorIncidents(filters, pageParam, incidentsPageSize),
        initialPageParam: 1,
        getNextPageParam: getNextPageNumber,
        retry: false,
    });
    const retryFailedPage = useRetryFailedPage(incidentsQuery);

    return {
        incidents: dedupeById(
            incidentsQuery.data?.pages.flatMap((page) => page?.items ?? []) ?? []
        ),
        isLoading: incidentsQuery.isPending,
        isError: incidentsQuery.isError,
        isNextPageError: incidentsQuery.isFetchNextPageError,
        errorMessage: extractBackendErrorMessage(incidentsQuery.error),
        hasNextPage: Boolean(incidentsQuery.hasNextPage),
        isFetchingNextPage: incidentsQuery.isFetchingNextPage,
        loadMore: () => {
            void incidentsQuery.fetchNextPage();
        },
        retryFailedPage,
    };
};

export default useSystemMonitorIncidents;
