import { useQuery } from '@tanstack/react-query';
import { getAutoShutdownLastRun } from '@/service/autoShutdown';
import type { AutoShutdownLastRun } from '@/types/autoShutdown';

export const isAutoShutdownLastRun = (lastRun: unknown): lastRun is AutoShutdownLastRun => {
	const candidate = lastRun as Partial<AutoShutdownLastRun> | null | undefined;
	return (
		typeof candidate?.outcome === 'string' &&
		typeof candidate.message === 'string' &&
		typeof candidate.is_failure === 'boolean'
	);
};

const useAutoShutdownLastRun = (scheduleVersion: string | null) => {
	const lastRunQuery = useQuery({
		queryKey: ['auto-shutdown-last-run', scheduleVersion],
		refetchOnWindowFocus: false,
		queryFn: getAutoShutdownLastRun,
		retry: false,
	});

	return {
		lastRun: isAutoShutdownLastRun(lastRunQuery.data) ? lastRunQuery.data : null,
		isLoading: lastRunQuery.isLoading,
		hasError: !lastRunQuery.isLoading && !isAutoShutdownLastRun(lastRunQuery.data),
		loadError: lastRunQuery.error,
		retryLoad: () => {
			void lastRunQuery.refetch();
		},
	};
};

export default useAutoShutdownLastRun;
