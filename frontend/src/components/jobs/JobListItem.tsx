import { Box, Typography } from '@mui/material';
import { Link } from 'react-router-dom';
import { buildJobDetailUrl } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import useCurrentTimeMs from '@/shared/hooks/useCurrentTimeMs';
import { formatRemainingTime } from '@/shared/transfer/formatRemainingTime';
import { useFormatRelativeDate } from '@/shared/hooks/useFormatRelativeDate';
import type { Job } from '@/types/jobs';
import JobActions from './JobActions';
import JobProgressBar from './JobProgressBar';
import { buildJobStatusKey, isJobInProgress } from './jobStatus';
import { calculateDurationSeconds, calculateElapsedSeconds } from './jobTiming';

type JobListItemProps = {
    job: Job;
};

export default function JobListItem({ job }: JobListItemProps) {
    const { t } = useI18n();
    const formatRelativeDate = useFormatRelativeDate();
    const isInProgress = isJobInProgress(job);
    const isRunning = job.status === 'running';
    const currentTimeMs = useCurrentTimeMs({ isTicking: isRunning });

    const renderElapsedTime = () => {
        if (isRunning) {
            const elapsedSeconds = calculateElapsedSeconds(job.started_at, currentTimeMs);
            if (elapsedSeconds === null) return null;
            return t('JOBS_ELAPSED', { time: formatRemainingTime(elapsedSeconds, t) });
        }
        const durationSeconds = calculateDurationSeconds(job.started_at, job.ended_at);
        if (durationSeconds === null) return null;
        return t('JOBS_DURATION', { time: formatRemainingTime(durationSeconds, t) });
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
            {isInProgress ? <JobProgressBar progress={job.progress} /> : null}
            {elapsedTimeText ? (
                <Typography variant="caption" color="text.secondary">
                    {elapsedTimeText}
                </Typography>
            ) : null}
            <JobActions job={job} />
        </Box>
    );
}
