import { Box, Button as MuiButton, Link as MuiLink, Skeleton, Typography } from '@mui/material';
import { useQuery } from '@tanstack/react-query';
import { Link, useParams } from 'react-router-dom';
import { appRoutes } from '@/app/routes';
import EmptyState from '@/components/emptyState/emptyState';
import ErrorState from '@/components/errorState/errorState';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { getJob, getJobSteps } from '@/service/jobs';
import { resolveTargetRoute } from '@/shared/navigation/targetRoute';
import useCurrentTimeMs from '@/shared/hooks/useCurrentTimeMs';
import { formatRemainingTime } from '@/shared/transfer/formatRemainingTime';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import type { Job } from '@/types/jobs';
import JobActions from './JobActions';
import JobProgressBar from './JobProgressBar';
import JobStepsList from './JobStepsList';
import {
    buildJobStatusKey,
    isJobInProgress,
    JOB_DETAIL_QUERY_KEY,
    JOB_STEPS_QUERY_KEY,
    JOBS_REFRESH_INTERVAL_MS,
} from './jobStatus';
import { calculateDurationSeconds, calculateElapsedSeconds } from './jobTiming';

const NOT_FOUND_STATUS = 404;

const parseJobId = (rawId: string | undefined): number | null => {
    if (!rawId || !/^\d+$/.test(rawId)) return null;
    const jobId = Number(rawId);
    return Number.isSafeInteger(jobId) && jobId > 0 ? jobId : null;
};

const isNotFoundError = (error: unknown): boolean =>
    (error as { response?: { status?: number } } | null)?.response?.status === NOT_FOUND_STATUS;

function BackToJobsLink() {
    const { t } = useI18n();

    return (
        <MuiButton
            component={Link}
            to={appRoutes.jobs}
            size="small"
            sx={{ alignSelf: 'flex-start' }}
        >
            {t('JOB_DETAIL_BACK')}
        </MuiButton>
    );
}

function JobSummary({ job }: { job: Job }) {
    const { t } = useI18n();
    const languageTag = useAppLanguageTag();
    const isRunning = job.status === 'running';
    const currentTimeMs = useCurrentTimeMs({ isTicking: isRunning });

    const durationSeconds = isRunning
        ? calculateElapsedSeconds(job.started_at, currentTimeMs)
        : calculateDurationSeconds(job.started_at, job.ended_at);
    const durationKey = isRunning ? 'JOBS_ELAPSED' : 'JOBS_DURATION';
    const resultRoute = resolveTargetRoute(job.result_target_type, job.result_target_id);

    const timeLines = [
        { key: 'JOB_DETAIL_CREATED_AT', text: formatDateTime(job.created_at, languageTag) },
        { key: 'JOB_DETAIL_STARTED_AT', text: formatDateTime(job.started_at, languageTag) },
        { key: 'JOB_DETAIL_ENDED_AT', text: formatDateTime(job.ended_at, languageTag) },
    ].filter((timeLine) => timeLine.text !== '');

    return (
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
            <Typography variant="h6" component="h2">
                {job.type_label}
            </Typography>
            <Typography variant="body2" color="text.secondary">
                {job.target_label}
            </Typography>
            <Typography variant="body1">{t(buildJobStatusKey(job.status))}</Typography>
            {resultRoute ? (
                <MuiLink component={Link} to={resultRoute} sx={{ alignSelf: 'flex-start' }}>
                    {t('JOB_DETAIL_OPEN_RESULT')}
                </MuiLink>
            ) : null}
            {isJobInProgress(job) ? <JobProgressBar progress={job.progress} /> : null}
            {timeLines.map((timeLine) => (
                <Typography key={timeLine.key} variant="caption" color="text.secondary">
                    {t(timeLine.key, { time: timeLine.text })}
                </Typography>
            ))}
            {durationSeconds !== null ? (
                <Typography variant="caption" color="text.secondary">
                    {t(durationKey, { time: formatRemainingTime(durationSeconds, t) })}
                </Typography>
            ) : null}
            {job.last_error ? (
                <Typography variant="body2" color="error">
                    {job.last_error}
                </Typography>
            ) : null}
            <JobActions job={job} />
        </Box>
    );
}

function JobStepsBlock({
    jobId,
    isJobFinishedOrUnknown,
}: {
    jobId: number;
    isJobFinishedOrUnknown: boolean;
}) {
    const { t } = useI18n();
    const stepsQuery = useQuery({
        queryKey: [JOB_STEPS_QUERY_KEY, jobId],
        queryFn: () => getJobSteps(jobId),
        refetchInterval: isJobFinishedOrUnknown ? false : JOBS_REFRESH_INTERVAL_MS,
    });

    const renderStepsContent = () => {
        if (stepsQuery.isLoading)
            return <Skeleton variant="rounded" height={72} data-testid="job-steps-skeleton" />;
        if (stepsQuery.isError && !stepsQuery.data) {
            return (
                <ErrorState
                    title={t('JOB_STEPS_LOAD_ERROR')}
                    backendMessage={extractBackendErrorMessage(stepsQuery.error)}
                    onRetry={() => void stepsQuery.refetch()}
                />
            );
        }
        if (!stepsQuery.data || stepsQuery.data.length === 0) {
            return <EmptyState title={t('JOB_STEPS_EMPTY')} />;
        }
        return <JobStepsList steps={stepsQuery.data} />;
    };

    return (
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
            <Typography variant="subtitle1" component="h2">
                {t('JOB_STEPS_TITLE')}
            </Typography>
            {renderStepsContent()}
        </Box>
    );
}

export default function JobDetail() {
    const { t } = useI18n();
    const { id: rawJobId } = useParams();
    const jobId = parseJobId(rawJobId);

    const jobQuery = useQuery({
        queryKey: [JOB_DETAIL_QUERY_KEY, jobId],
        queryFn: () => getJob(jobId as number),
        enabled: jobId !== null,
        refetchInterval: (query) => {
            const loadedJob = query.state.data;
            return loadedJob && isJobInProgress(loadedJob) ? JOBS_REFRESH_INTERVAL_MS : false;
        },
    });

    const notFoundState = (
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
            <EmptyState title={t('JOB_DETAIL_NOT_FOUND')} />
            <BackToJobsLink />
        </Box>
    );

    if (jobId === null || isNotFoundError(jobQuery.error)) return notFoundState;

    const renderJobContent = () => {
        if (jobQuery.isLoading)
            return <Skeleton variant="rounded" height={120} data-testid="job-detail-skeleton" />;
        if (!jobQuery.data) {
            return (
                <ErrorState
                    title={t('JOB_DETAIL_LOAD_ERROR')}
                    backendMessage={extractBackendErrorMessage(jobQuery.error)}
                    onRetry={() => void jobQuery.refetch()}
                />
            );
        }
        return <JobSummary job={jobQuery.data} />;
    };

    const isJobFinishedOrUnknown = !jobQuery.data || !isJobInProgress(jobQuery.data);

    return (
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
            <BackToJobsLink />
            {renderJobContent()}
            <JobStepsBlock jobId={jobId} isJobFinishedOrUnknown={isJobFinishedOrUnknown} />
        </Box>
    );
}
