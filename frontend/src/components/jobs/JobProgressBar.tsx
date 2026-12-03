import { Box, LinearProgress, Typography } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { Job } from '@/types/jobs';

const clampPercent = (percent: number | undefined): number =>
    Math.min(100, Math.max(0, Number.isFinite(percent) ? (percent as number) : 0));

type JobProgressBarProps = {
    progress: Job['progress'] | undefined;
};

export default function JobProgressBar({ progress }: JobProgressBarProps) {
    const { t } = useI18n();

    return (
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5 }}>
            <LinearProgress
                variant="determinate"
                value={clampPercent(progress?.progress)}
                aria-label={t('JOBS_PROGRESS_LABEL')}
                sx={{ flex: 1 }}
            />
            <Typography variant="caption" color="text.secondary" noWrap>
                {t('JOBS_STEPS_PROGRESS', {
                    completed: String(progress?.completed_steps ?? 0),
                    total: String(progress?.total_steps ?? 0),
                })}
            </Typography>
        </Box>
    );
}
