import JobDetailLink from '@/components/jobs/JobDetailLink';
import ErrorState from '@/components/errorState/errorState';
import useI18n from '@/components/i18n/provider/i18nContext';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import LinearProgress from '@mui/material/LinearProgress';
import Typography from '@mui/material/Typography';
import TakeoutImportSummary from './TakeoutImportSummary';
import useTakeoutImportProgress, { isTakeoutImportActive } from './useTakeoutImportProgress';

type TakeoutImportProgressProps = {
	importId: number;
	onRetry?: () => void;
};

const TakeoutImportProgress = ({ importId, onRetry }: TakeoutImportProgressProps) => {
	const { t } = useI18n();
	const { data: takeoutImport, error, refetch } = useTakeoutImportProgress(importId);

	if (error) {
		return (
			<ErrorState
				title={t('TAKEOUT_IMPORT_PROGRESS_ERROR')}
				backendMessage={extractBackendErrorMessage(error)}
				onRetry={() => void refetch()}
			/>
		);
	}

	if (!takeoutImport || isTakeoutImportActive(takeoutImport)) {
		const processedEntries = takeoutImport?.processed_entries ?? 0;
		const totalEntries = takeoutImport?.total_entries ?? 0;
		const percentage =
			totalEntries > 0
				? Math.min(100, Math.round((processedEntries / totalEntries) * 100))
				: 0;
		return (
			<>
				<LinearProgress variant="determinate" value={percentage} />
				<Typography variant="body2">
					{t('TAKEOUT_IMPORT_PROGRESS', {
						processed: String(processedEntries),
						total: String(totalEntries),
					})}
				</Typography>
				<JobDetailLink jobId={takeoutImport?.job_id ?? null} />
			</>
		);
	}

	if (takeoutImport.state === 'completed') {
		return (
			<>
				<TakeoutImportSummary takeoutImport={takeoutImport} />
				<JobDetailLink jobId={takeoutImport.job_id} />
			</>
		);
	}

	return (
		<>
			<ErrorState
				title={t('TAKEOUT_IMPORT_FAILED')}
				backendMessage={takeoutImport.error || undefined}
				onRetry={onRetry}
			/>
			<JobDetailLink jobId={takeoutImport.job_id} />
		</>
	);
};

export default TakeoutImportProgress;
