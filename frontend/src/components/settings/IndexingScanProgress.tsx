import LinearProgress from '@mui/material/LinearProgress';
import { useQuery } from '@tanstack/react-query';
import useI18n from '@/components/i18n/provider/i18nContext';
import { getJob } from '@/service/jobs';
import type { Job } from '@/types/jobs';
import rootStyles from './StorageRootsSettingsSection.module.css';

const JOB_POLLING_INTERVAL_MS = 2000;

type IndexingScanProgressProps = {
    jobId: number | null;
};

const progressPercentOf = (job: Job | undefined): number => {
    const percent = job?.progress?.progress;
    return typeof percent === 'number' && Number.isFinite(percent) ? percent : 0;
};

const IndexingScanProgress = ({ jobId }: IndexingScanProgressProps) => {
    const { t } = useI18n();
    const jobQuery = useQuery({
        queryKey: ['indexing', 'scan-job', jobId],
        queryFn: () => getJob(jobId as number),
        enabled: jobId !== null,
        retry: false,
        refetchInterval: JOB_POLLING_INTERVAL_MS,
    });
    const percent = progressPercentOf(jobQuery.data);

    return (
        <div className={rootStyles.indexing} role="status">
            <span>{t('SETTINGS_INDEXING_STATE_INDEXING', { percent: String(percent) })}</span>
            <LinearProgress
                variant={percent > 0 ? 'determinate' : 'indeterminate'}
                value={percent}
            />
        </div>
    );
};

export default IndexingScanProgress;
