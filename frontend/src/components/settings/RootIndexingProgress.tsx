import LinearProgress from '@mui/material/LinearProgress';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { getJob } from '@/service/jobs';
import { invalidateStorageRootDependentViews } from '@/shared/queryKeys/invalidateStorageRootDependentViews';
import { isJobFinished, type Job } from '@/types/jobs';
import styles from './StorageRootsSettingsSection.module.css';

const INDEXING_POLLING_INTERVAL_MS = 2000;

type RootIndexingProgressProps = {
	rootId: number;
	jobId: number;
};

const hasJobShape = (candidate: unknown): candidate is Job =>
	typeof (candidate as Partial<Job> | undefined)?.status === 'string';

const progressPercentOf = (job: Job): number => {
	const percent = job.progress?.progress;
	return typeof percent === 'number' && Number.isFinite(percent) ? percent : 0;
};

const RootIndexingProgress = ({ rootId, jobId }: RootIndexingProgressProps) => {
	const { t } = useI18n();
	const queryClient = useQueryClient();
	const jobQuery = useQuery({
		queryKey: ['storage-root-indexing-job', jobId],
		queryFn: () => getJob(jobId),
		retry: false,
		refetchInterval: (query) =>
			hasJobShape(query.state.data) && isJobFinished(query.state.data.status)
				? false
				: INDEXING_POLLING_INTERVAL_MS,
	});
	const job = hasJobShape(jobQuery.data) ? jobQuery.data : undefined;
	const isFinished = job !== undefined && isJobFinished(job.status);

	useEffect(() => {
		if (isFinished) {
			void queryClient.invalidateQueries({ queryKey: ['storage-roots', rootId] });
			if (job?.status === 'completed') {
				void invalidateStorageRootDependentViews(queryClient);
			}
		}
	}, [isFinished, job?.status, queryClient, rootId]);

	if (jobQuery.isError) {
		return (
			<span className={styles.factError}>{t('SETTINGS_STORAGE_ROOTS_INDEXING_UNKNOWN')}</span>
		);
	}
	if (job === undefined || !isFinished) {
		const percent = job === undefined ? 0 : progressPercentOf(job);
		return (
			<div className={styles.indexing} role="status">
				<span>{t('SETTINGS_STORAGE_ROOTS_INDEXING', { percent: String(percent) })}</span>
				<LinearProgress
					variant={percent > 0 ? 'determinate' : 'indeterminate'}
					value={percent}
				/>
			</div>
		);
	}
	if (job.status === 'completed') {
		return <span role="status">{t('SETTINGS_STORAGE_ROOTS_INDEXING_DONE')}</span>;
	}
	return (
		<span role="status" className={styles.factError}>
			{job.last_error || t('SETTINGS_STORAGE_ROOTS_INDEXING_FAILED')}
		</span>
	);
};

export default RootIndexingProgress;
