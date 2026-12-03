import { Box, Button as MuiButton, CircularProgress, TextField, Typography } from '@mui/material';
import { useInfiniteQuery } from '@tanstack/react-query';
import { ListChecks, RefreshCw } from 'lucide-react';
import { useSnackbar } from 'notistack';
import { useMemo } from 'react';
import { useSearchParams } from 'react-router-dom';
import EmptyState from '@/components/emptyState/emptyState';
import useI18n from '@/components/i18n/provider/i18nContext';
import ListFeedback from '@/components/listFeedback/ListFeedback';
import Button from '@/components/ui/Button/Button';
import { listJobs } from '@/service/jobs';
import { getNextPageNumber } from '@/shared/pagination/getNextPageNumber';
import useReloadInfiniteListFromStart from '@/shared/hooks/useReloadInfiniteListFromStart';
import useRetryFailedPage from '@/shared/hooks/useRetryFailedPage';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { Job } from '@/types/jobs';
import {
    emptyJobsFilters,
    hasActiveJobsFilters,
    JOB_STATUS_FILTER_VALUES,
    JOB_TYPE_FILTER_VALUES,
    parseJobsFilters,
    writeJobsFilters,
    type JobsFilters,
} from './jobsFilters';
import JobListItem from './JobListItem';
import { buildJobStatusKey, isJobInProgress, JOBS_LIST_QUERY_KEY } from './jobStatus';

export const JOBS_PAGE_SIZE = 50;
export const JOBS_REFRESH_INTERVAL_MS = 3000;

const dedupeJobsById = (jobs: Job[]): Job[] => {
    const seenIds = new Set<number>();
    return jobs.filter((job) => {
        if (seenIds.has(job.id)) return false;
        seenIds.add(job.id);
        return true;
    });
};

const buildJobTypeKey = (jobType: string): string => `JOB_TYPE_${jobType.toUpperCase()}`;

export default function JobsList() {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const [searchParams, setSearchParams] = useSearchParams();
    const filters = useMemo(() => parseJobsFilters(searchParams), [searchParams]);

    const jobsQueryKey = useMemo(
        () => [JOBS_LIST_QUERY_KEY, filters.status, filters.type],
        [filters.status, filters.type]
    );
    const jobsQuery = useInfiniteQuery({
        queryKey: jobsQueryKey,
        queryFn: ({ pageParam }) =>
            listJobs({
                status: filters.status || undefined,
                type: filters.type || undefined,
                page: pageParam,
                pageSize: JOBS_PAGE_SIZE,
            }),
        initialPageParam: 1,
        getNextPageParam: getNextPageNumber,
        refetchInterval: (query) => {
            const loadedJobs = query.state.data?.pages.flatMap((page) => page.items) ?? [];
            return loadedJobs.some(isJobInProgress) ? JOBS_REFRESH_INTERVAL_MS : false;
        },
    });

    const {
        data,
        isLoading,
        isError,
        isFetchNextPageError,
        isRefetching,
        error,
        refetch,
        fetchNextPage,
        hasNextPage,
        isFetchingNextPage,
    } = jobsQuery;
    const isReloading = isRefetching && !isFetchingNextPage;

    const reloadFromStart = useReloadInfiniteListFromStart(jobsQueryKey, jobsQuery);

    const reload = async () => {
        const { isReloadFailed, reloadError } = await reloadFromStart();
        if (!isReloadFailed) return;
        enqueueSnackbar(extractBackendErrorMessage(reloadError) ?? t('JOBS_RELOAD_ERROR'), {
            variant: 'error',
        });
    };

    const retryFailedPage = useRetryFailedPage({ isFetchNextPageError, fetchNextPage, refetch });

    const jobs = useMemo(
        () => dedupeJobsById(data?.pages.flatMap((page) => page.items) ?? []),
        [data]
    );

    const isListFullyLoaded = jobs.length > 0 && !hasNextPage && !isFetchNextPageError;

    const applyFilters = (changes: Partial<JobsFilters>) => {
        setSearchParams(
            (currentParams) =>
                writeJobsFilters(currentParams, { ...parseJobsFilters(currentParams), ...changes }),
            { replace: true }
        );
    };

    const clearFilters = () => applyFilters(emptyJobsFilters);

    const renderFilters = () => (
        <Box sx={{ display: 'flex', gap: 2, flexWrap: 'wrap', alignItems: 'center', mb: 2 }}>
            <TextField
                select
                size="small"
                label={t('JOBS_FILTER_STATUS')}
                value={filters.status}
                onChange={(event) => applyFilters({ status: event.target.value })}
                sx={{ minWidth: 200 }}
                slotProps={{ select: { native: true }, inputLabel: { shrink: true } }}
            >
                <option value="">{t('JOBS_FILTER_ALL')}</option>
                {JOB_STATUS_FILTER_VALUES.map((status) => (
                    <option key={status} value={status}>
                        {t(buildJobStatusKey(status))}
                    </option>
                ))}
            </TextField>
            <TextField
                select
                size="small"
                label={t('JOBS_FILTER_TYPE')}
                value={filters.type}
                onChange={(event) => applyFilters({ type: event.target.value })}
                sx={{ minWidth: 260 }}
                slotProps={{ select: { native: true }, inputLabel: { shrink: true } }}
            >
                <option value="">{t('JOBS_FILTER_ALL')}</option>
                {JOB_TYPE_FILTER_VALUES.map((jobType) => (
                    <option key={jobType} value={jobType}>
                        {t(buildJobTypeKey(jobType))}
                    </option>
                ))}
            </TextField>
            <MuiButton
                size="small"
                startIcon={<RefreshCw size={14} />}
                disabled={isLoading || isReloading}
                onClick={() => void reload()}
            >
                {t('JOBS_RELOAD')}
            </MuiButton>
        </Box>
    );

    const renderEmptyState = () => {
        if (hasActiveJobsFilters(filters)) {
            return (
                <EmptyState
                    title={t('JOBS_FILTER_EMPTY')}
                    icon={<ListChecks size={32} aria-hidden="true" />}
                    actions={<Button onClick={clearFilters}>{t('JOBS_FILTER_CLEAR')}</Button>}
                />
            );
        }
        return (
            <EmptyState
                title={t('JOBS_EMPTY')}
                icon={<ListChecks size={32} aria-hidden="true" />}
            />
        );
    };

    const renderBody = () => {
        if (isLoading) {
            return (
                <Box sx={{ display: 'flex', justifyContent: 'center', p: 4 }}>
                    <CircularProgress size={24} role="progressbar" aria-label={t('LOADING')} />
                </Box>
            );
        }
        return (
            <ListFeedback
                isEmpty={jobs.length === 0}
                isError={isError}
                isNextPageError={isFetchNextPageError}
                errorTitle={t('JOBS_LOAD_ERROR')}
                errorMessage={extractBackendErrorMessage(error)}
                onRetry={retryFailedPage}
                hasNextPage={hasNextPage}
                isFetchingNextPage={isFetchingNextPage}
                onLoadMore={() => void fetchNextPage()}
                emptyState={renderEmptyState()}
            >
                <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
                    {jobs.map((job) => (
                        <JobListItem key={job.id} job={job} />
                    ))}
                </Box>
                {isListFullyLoaded ? (
                    <Typography
                        variant="body2"
                        color="text.secondary"
                        sx={{ textAlign: 'center', mt: 1.5 }}
                    >
                        {t('JOBS_TOTAL', { count: String(jobs.length) })}
                    </Typography>
                ) : null}
            </ListFeedback>
        );
    };

    return (
        <>
            {renderFilters()}
            {renderBody()}
        </>
    );
}
