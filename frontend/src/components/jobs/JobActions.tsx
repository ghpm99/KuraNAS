import { Box, Button as MuiButton } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { Job } from '@/types/jobs';
import { isJobInProgress } from './jobStatus';
import useJobActions from './useJobActions';

type JobActionsProps = {
    job: Job;
};

export default function JobActions({ job }: JobActionsProps) {
    const { t } = useI18n();
    const { cancelMutation, retryMutation } = useJobActions(job.id);
    const isInProgress = isJobInProgress(job);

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
}
