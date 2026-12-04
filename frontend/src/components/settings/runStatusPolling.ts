import { useEffect, useRef } from 'react';

export const RUN_STATUS_POLLING_INTERVAL_MS = 2000;

type RunStatusSnapshot = { status: string } | undefined;

export const isRunInProgress = (runStatus: string | undefined): boolean =>
	runStatus === 'queued' || runStatus === 'running';

export const runStatusRefetchInterval = (query: {
	state: { data: RunStatusSnapshot };
}): number | false =>
	isRunInProgress(query.state.data?.status) ? RUN_STATUS_POLLING_INTERVAL_MS : false;

export const useRefreshWhenRunFinishes = (
	currentStatus: string | undefined,
	refreshDependents: () => void
) => {
	const previousStatusRef = useRef<string | undefined>(undefined);

	useEffect(() => {
		const wasInProgress = isRunInProgress(previousStatusRef.current);
		previousStatusRef.current = currentStatus;
		if (wasInProgress && currentStatus !== undefined && !isRunInProgress(currentStatus)) {
			refreshDependents();
		}
	}, [currentStatus, refreshDependents]);
};
