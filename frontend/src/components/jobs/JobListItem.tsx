import { Box, Button as MuiButton, LinearProgress, Typography } from '@mui/material';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import { Link, useNavigate } from 'react-router-dom';
import { buildJobDetailUrl } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { cancelJob, retryJob } from '@/service/jobs';
import useCurrentTimeMs from '@/shared/hooks/useCurrentTimeMs';
import { formatRemainingTime } from '@/shared/transfer/formatRemainingTime';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { formatRelativeDate } from '@/shared/utils/formatRelativeDate';
import type { Job } from '@/types/jobs';
import { buildJobStatusKey, isJobInProgress, JOBS_LIST_QUERY_KEY } from './jobStatus';

const MILLISECONDS_PER_SECOND = 1000;

const toTimestampMs = (isoDate?: string): number | null => {
    if (!isoDate) return null;
    const timestampMs = new Date(isoDate).getTime();
    return Number.isNaN(timestampMs) ? null : timestampMs;
};

const clampPercent = (percent: number | undefined): number =>
    Math.min(100, Math.max(0, Number.isFinite(percent) ? (percent as number) : 0));

type JobListItemProps = {
    job: Job;
};

export default function JobListItem({ job }: JobListItemProps) {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const queryClient = useQueryClient();
    const navigate = useNavigate();

    const isInProgress = isJobInProgress(job);
    const isRunning = job.status === 'running';
    const currentTimeMs = useCurrentTimeMs({ isTicking: isRunning });

    const refreshJobsList = () =>
        queryClient.invalidateQueries({ queryKey: [JOBS_LIST_QUERY_KEY] });

    const cancelMutation = useMutation({
        mutationFn: () => cancelJob(job.id),
        onSuccess: refreshJobsList,
        onError: (error) =>
            enqueueSnackbar(extractBackendErrorMessage(error) ?? t('JOBS_CANCEL_ERROR'), {
                variant: 'error',
            }),
    });

    const retryMutation = useMutation({
        mutationFn: () => retryJob(job.id),
        onSuccess: (retriedJob) => {
            void refreshJobsList();
            navigate(buildJobDetailUrl(retriedJob.id));
        },
        onError: (error) =>
            enqueueSnackbar(extractBackendErrorMessage(error) ?? t('JOBS_RETRY_ERROR'), {
                variant: 'error',
            }),
    });

    const startedAtMs = toTimestampMs(job.started_at);
    const endedAtMs = toTimestampMs(job.ended_at);

    const renderElapsedTime = () => {
        if (startedAtMs === null) return null;
        if (isRunning) {
            const elapsedSeconds = Math.max(0, (currentTimeMs - startedAtMs) / MILLISECONDS_PER_SECOND);
            return t('JOBS_ELAPSED', { time: formatRemainingTime(elapsedSeconds, t) });
        }
        if (endedAtMs === null) return null;
        const durationSeconds = Math.max(0, (endedAtMs - startedAtMs) / MILLISECONDS_PER_SECOND);
        return t('JOBS_DURATION', { time: formatRemainingTime(durationSeconds, t) });
    };

    const renderProgress = () => {
        if (!isInProgress) return null;
        const totalSteps = job.progress?.total_steps ?? 0;
        const completedSteps = job.progress?.completed_steps ?? 0;
        return (
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5 }}>
                <LinearProgress
                    variant="determinate"
                    value={clampPercent(job.progress?.progress)}
                    aria-label={t('JOBS_PROGRESS_LABEL')}
                    sx={{ flex: 1 }}
                />
                <Typography variant="caption" color="text.secondary" noWrap>
                    {t('JOBS_STEPS_PROGRESS', {
                        completed: String(completedSteps),
                        total: String(totalSteps),
                    })}
                </Typography>
            </Box>
        );
    };

    const renderActions = () => {
        if (!isInProgress && !job.retryable) return null;
        return (
            <Box sx={{ display: 'flex', gap: 1 }}>
                {isInProgress ? (
                    <MuiButton
                        size="small"
                        color="error"
                        disabled={cancelMutation.isPending}
                        onClick={() => cancelMutation.mutate()}
                    >
                        {t('JOBS_CANCEL')}
                    </MuiButton>
                ) : null}
                {job.retryable ? (
                    <MuiButton
                        size="small"
                        disabled={retryMutation.isPending}
                        onClick={() => retryMutation.mutate()}
                    >
                        {t('JOBS_RETRY')}
                    </MuiButton>
                ) : null}
            </Box>
        );
    };

    const elapsedTimeText = renderElapsedTime();

    return (
        <Box
            sx={{
                display: 'flex',
                flexDirection: 'column',
                gap: 1,
                p: 1.5,
                border: '1px solid var(--app-color-border-subtle)',
                borderRadius: 'var(--app-radius-lg)',
            }}
        >
            <Box
                component={Link}
                to={buildJobDetailUrl(job.id)}
                sx={{
                    display: 'flex',
                    justifyContent: 'space-between',
                    alignItems: 'center',
                    gap: 2,
                    color: 'inherit',
                    textDecoration: 'none',
                }}
            >
                <Box sx={{ minWidth: 0 }}>
                    <Typography variant="subtitle2" noWrap>
                        {job.type_label}
                    </Typography>
                    <Typography variant="body2" color="text.secondary" noWrap>
                        {job.target_label}
                    </Typography>
                </Box>
                <Box sx={{ textAlign: 'right', flexShrink: 0 }}>
                    <Typography variant="body2">{t(buildJobStatusKey(job.status))}</Typography>
                    <Typography variant="caption" color="text.secondary">
                        {formatRelativeDate(job.created_at)}
                    </Typography>
                </Box>
            </Box>
            {renderProgress()}
            {elapsedTimeText ? (
                <Typography variant="caption" color="text.secondary">
                    {elapsedTimeText}
                </Typography>
            ) : null}
            {renderActions()}
        </Box>
    );
}
