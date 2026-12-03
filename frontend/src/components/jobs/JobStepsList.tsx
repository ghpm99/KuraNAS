import { Box, Typography } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatRemainingTime } from '@/shared/transfer/formatRemainingTime';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import type { JobStep } from '@/types/jobs';
import { buildJobStatusKey, buildJobStepTypeKey } from './jobStatus';
import { calculateDurationSeconds } from './jobTiming';

type JobStepsListProps = {
    steps: JobStep[];
};

function JobStepRow({ step }: { step: JobStep }) {
    const { t } = useI18n();
    const languageTag = useAppLanguageTag();
    const durationSeconds = calculateDurationSeconds(step.started_at, step.ended_at);
    const startedAtText = formatDateTime(step.started_at, languageTag);
    const endedAtText = formatDateTime(step.ended_at, languageTag);

    return (
        <Box
            component="li"
            sx={{
                display: 'flex',
                flexDirection: 'column',
                gap: 0.5,
                p: 1.5,
                border: '1px solid var(--app-color-border-subtle)',
                borderRadius: 'var(--app-radius-lg)',
            }}
        >
            <Box sx={{ display: 'flex', justifyContent: 'space-between', gap: 2 }}>
                <Typography variant="subtitle2">{t(buildJobStepTypeKey(step.type))}</Typography>
                <Typography variant="body2">{t(buildJobStatusKey(step.status))}</Typography>
            </Box>
            <Typography variant="caption" color="text.secondary">
                {t('JOB_STEP_ATTEMPTS', {
                    attempts: String(step.attempts ?? 0),
                    max: String(step.max_attempts ?? 0),
                })}
            </Typography>
            {startedAtText ? (
                <Typography variant="caption" color="text.secondary">
                    {t('JOB_DETAIL_STARTED_AT', { time: startedAtText })}
                </Typography>
            ) : null}
            {endedAtText ? (
                <Typography variant="caption" color="text.secondary">
                    {t('JOB_DETAIL_ENDED_AT', { time: endedAtText })}
                </Typography>
            ) : null}
            {durationSeconds !== null ? (
                <Typography variant="caption" color="text.secondary">
                    {t('JOBS_DURATION', { time: formatRemainingTime(durationSeconds, t) })}
                </Typography>
            ) : null}
            {step.last_error ? (
                <Typography variant="body2" color="error">
                    {step.last_error}
                </Typography>
            ) : null}
        </Box>
    );
}

export default function JobStepsList({ steps }: JobStepsListProps) {
    return (
        <Box
            component="ol"
            sx={{ listStyle: 'none', m: 0, p: 0, display: 'flex', flexDirection: 'column', gap: 1 }}
        >
            {steps.map((step) => (
                <JobStepRow key={step.id} step={step} />
            ))}
        </Box>
    );
}
