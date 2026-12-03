import { Link } from '@mui/material';
import { Link as RouterLink } from 'react-router-dom';
import { buildJobDetailUrl } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';

interface JobDetailLinkProps {
    jobId?: number | null;
}

const JobDetailLink = ({ jobId }: JobDetailLinkProps) => {
    const { t } = useI18n();

    if (jobId === null || jobId === undefined) return null;

    return (
        <Link
            component={RouterLink}
            to={buildJobDetailUrl(jobId)}
            variant="body2"
            sx={{ alignSelf: 'flex-start' }}
        >
            {t('JOBS_VIEW_TASK')}
        </Link>
    );
};

export default JobDetailLink;
