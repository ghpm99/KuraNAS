import useI18n from '@/components/i18n/provider/i18nContext';
import JobDetailLink from '@/components/jobs/JobDetailLink';
import EmptyState from '@/components/emptyState/emptyState';
import ListFeedback from '@/components/listFeedback/ListFeedback';
import type { TakeoutImport } from '@/types/takeout';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import { useFormatSize } from '@/shared/hooks/useFormatSize';
import Skeleton from '@mui/material/Skeleton';
import Typography from '@mui/material/Typography';
import { History } from 'lucide-react';
import TakeoutImportProgress from './TakeoutImportProgress';
import useTakeoutImportHistory from './useTakeoutImportHistory';
import { isTakeoutImportActive } from './useTakeoutImportProgress';
import styles from './TakeoutImportHistory.module.css';

const stateLabelKeys: Record<string, string> = {
	queued: 'TAKEOUT_HISTORY_STATE_QUEUED',
	running: 'TAKEOUT_HISTORY_STATE_RUNNING',
	completed: 'TAKEOUT_HISTORY_STATE_COMPLETED',
	failed: 'TAKEOUT_HISTORY_STATE_FAILED',
};

const isCompletedImport = (takeoutImport: TakeoutImport): boolean =>
	takeoutImport.state === 'completed';

interface TakeoutImportHistoryRowProps {
	takeoutImport: TakeoutImport;
	isProgressShownInQueue: boolean;
}

const TakeoutImportHistoryRow = ({
	takeoutImport,
	isProgressShownInQueue,
}: TakeoutImportHistoryRowProps) => {
	const { t } = useI18n();
	const formatSize = useFormatSize();
	const isProgressRenderedInRow = isTakeoutImportActive(takeoutImport) && !isProgressShownInQueue;

	return (
		<li className={styles.row}>
			<div className={styles.rowHeader}>
				<Typography variant="body2">{takeoutImport.file_name}</Typography>
				<Typography variant="body2">
					{t(stateLabelKeys[takeoutImport.state] ?? 'TAKEOUT_HISTORY_STATE_QUEUED')}
				</Typography>
			</div>
			<Typography variant="caption" color="text.secondary">
				{formatDateTime(takeoutImport.created_at)} · {formatSize(takeoutImport.size)}
			</Typography>
			{isProgressRenderedInRow ? (
				<TakeoutImportProgress importId={takeoutImport.id} />
			) : (
				<JobDetailLink jobId={takeoutImport.job_id} />
			)}
			{isCompletedImport(takeoutImport) ? (
				<div className={styles.summary}>
					<Typography variant="caption">
						{t('TAKEOUT_SUMMARY_IMPORTED', { count: String(takeoutImport.imported) })}
					</Typography>
					<Typography variant="caption">
						{t('TAKEOUT_SUMMARY_ALREADY_EXISTING', {
							count: String(takeoutImport.already_existing),
						})}
					</Typography>
					<Typography variant="caption">
						{t('TAKEOUT_SUMMARY_IGNORED', { count: String(takeoutImport.ignored) })}
					</Typography>
					<Typography variant="caption">
						{t('TAKEOUT_SUMMARY_FAILED', {
							count: String(takeoutImport.failed_entries),
						})}
					</Typography>
				</div>
			) : null}
			{takeoutImport.state === 'failed' && takeoutImport.error ? (
				<Typography variant="caption" color="error">
					{takeoutImport.error}
				</Typography>
			) : null}
		</li>
	);
};

interface TakeoutImportHistoryProps {
	queuedImportIds?: ReadonlySet<number>;
}

const noQueuedImportIds: ReadonlySet<number> = new Set();

const TakeoutImportHistory = ({
	queuedImportIds = noQueuedImportIds,
}: TakeoutImportHistoryProps) => {
	const { t } = useI18n();
	const history = useTakeoutImportHistory();
	const isListFullyLoaded =
		history.takeoutImports.length > 0 && !history.hasNextPage && !history.isNextPageError;

	return (
		<section>
			<Typography variant="subtitle2" component="h2">
				{t('TAKEOUT_HISTORY_TITLE')}
			</Typography>
			{history.isLoading && !history.isError ? (
				<Skeleton variant="rounded" height={72} />
			) : (
				<ListFeedback
					isEmpty={history.takeoutImports.length === 0}
					isError={history.isError}
					isNextPageError={history.isNextPageError}
					errorTitle={t('TAKEOUT_HISTORY_LOAD_ERROR')}
					errorMessage={history.errorMessage}
					onRetry={history.retry}
					hasNextPage={history.hasNextPage}
					isFetchingNextPage={history.isFetchingNextPage}
					onLoadMore={history.fetchNextPage}
					emptyState={
						<EmptyState
							icon={<History size={32} aria-hidden="true" />}
							title={t('TAKEOUT_HISTORY_EMPTY_TITLE')}
							description={t('TAKEOUT_HISTORY_EMPTY_DESCRIPTION')}
						/>
					}
				>
					<ul className={styles.list} aria-label={t('TAKEOUT_HISTORY_TITLE')}>
						{history.takeoutImports.map((takeoutImport) => (
							<TakeoutImportHistoryRow
								key={takeoutImport.id}
								takeoutImport={takeoutImport}
								isProgressShownInQueue={queuedImportIds.has(takeoutImport.id)}
							/>
						))}
					</ul>
					{isListFullyLoaded ? (
						<p className={styles.listEndTotal}>
							{t('TAKEOUT_HISTORY_TOTAL', {
								count: String(history.takeoutImports.length),
							})}
						</p>
					) : null}
				</ListFeedback>
			)}
		</section>
	);
};

export default TakeoutImportHistory;
