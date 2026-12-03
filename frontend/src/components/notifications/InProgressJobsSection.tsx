import { Box, Button, Typography } from '@mui/material';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { appRoutes, buildJobDetailUrl } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import JobProgressBar from '@/components/jobs/JobProgressBar';
import { isJobInProgress, JOBS_REFRESH_INTERVAL_MS } from '@/components/jobs/jobStatus';
import { listJobs } from '@/service/jobs';

export const IN_PROGRESS_JOBS_QUERY_KEY = 'in-progress-jobs-panel';
export const IN_PROGRESS_JOBS_PAGE_SIZE = 5;

type InProgressJobsSectionProps = {
    onNavigate: () => void;
};

export default function InProgressJobsSection({ onNavigate }: InProgressJobsSectionProps) {
    const { t } = useI18n();
    const jobsQuery = useQuery({
        queryKey: [IN_PROGRESS_JOBS_QUERY_KEY],
        queryFn: () => listJobs({ page: 1, pageSize: IN_PROGRESS_JOBS_PAGE_SIZE }),
        refetchInterval: (query) =>
            (query.state.data?.items ?? []).some(isJobInProgress) ? JOBS_REFRESH_INTERVAL_MS : false,
    });

    const inProgressJobs = (jobsQuery.data?.items ?? []).filter(isJobInProgress);

    if (jobsQuery.isError) {
        return (
            <Box sx={{ p: 1.5, display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <Typography variant="caption" color="error">
                    {t('JOBS_IN_PROGRESS_LOAD_ERROR')}
                </Typography>
                <Button
                    size="small"
                    onClick={() => void jobsQuery.refetch()}
                    sx={{ textTransform: 'none', fontSize: '0.75rem' }}
                >
                    {t('JOBS_RELOAD')}
                </Button>
            </Box>
        );
    }

    if (inProgressJobs.length === 0) return null;

    return (
        <Box sx={{ p: 1.5, display: 'flex', flexDirection: 'column', gap: 1 }}>
            <Typography variant="subtitle2" sx={{ fontWeight: 600 }}>
                {t('JOBS_IN_PROGRESS_TITLE')}
            </Typography>
            {inProgressJobs.map((job) => (
                <Box
                    key={job.id}
                    component={Link}
                    to={buildJobDetailUrl(job.id)}
                    onClick={onNavigate}
                    sx={{
                        display: 'flex',
                        flexDirection: 'column',
                        gap: 0.5,
                        color: 'inherit',
                        textDecoration: 'none',
                    }}
                >
                    <Typography variant="body2" noWrap>
                        {job.type_label}
                    </Typography>
                    <Typography variant="caption" color="text.secondary" noWrap>
                        {job.target_label}
                    </Typography>
                    <JobProgressBar progress={job.progress} />
                </Box>
            ))}
            <Button
                component={Link}
                to={appRoutes.jobs}
                onClick={onNavigate}
                size="small"
                sx={{ textTransform: 'none', fontSize: '0.75rem', alignSelf: 'center' }}
            >
                {t('JOBS_VIEW_ALL')}
            </Button>
        </Box>
    );
}
