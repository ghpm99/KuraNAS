import Button from '@/components/ui/Button/Button';
import useI18n from '@/components/i18n/provider/i18nContext';
import useReindexJob from '@/shared/hooks/useReindexJob';
import { buildJobDetailUrl } from '@/app/routes';
import { Link as RouterLink } from 'react-router-dom';
import { CircularProgress, Link } from '@mui/material';

interface AnalyticsReindexActionProps {
    onFinished: () => void;
}

const AnalyticsReindexAction = ({ onFinished }: AnalyticsReindexActionProps) => {
    const { t } = useI18n();
    const { start, isRunning, jobId } = useReindexJob({ onFinished });

    return (
        <>
            <Button
                variant="secondary"
                disabled={isRunning}
                onClick={() => void start({ scope: 'all' })}
            >
                {isRunning && (
                    <CircularProgress size={16} aria-label={t('ANALYTICS_REINDEX_RUNNING')} />
                )}
                {t('ANALYTICS_ACTION_REINDEX')}
            </Button>
            {jobId !== null && (
                <Link component={RouterLink} to={buildJobDetailUrl(jobId)}>
                    {t('JOBS_VIEW_TASK')}
                </Link>
            )}
        </>
    );
};

export default AnalyticsReindexAction;
