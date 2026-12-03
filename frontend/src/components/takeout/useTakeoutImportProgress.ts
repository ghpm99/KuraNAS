import { getTakeoutImport } from '@/service/takeout';
import type { TakeoutImport } from '@/types/takeout';
import { useEffect, useRef } from 'react';
import { takeoutImportHistoryQueryKey } from './useTakeoutImportHistory';
import { useQuery, useQueryClient } from '@tanstack/react-query';

export const TAKEOUT_IMPORT_POLL_INTERVAL_MS = 2000;

const ACTIVE_IMPORT_STATES = ['queued', 'running'];

export const isTakeoutImportActive = (takeoutImport: TakeoutImport | undefined): boolean =>
	!takeoutImport || ACTIVE_IMPORT_STATES.includes(takeoutImport.state);

const useTakeoutImportProgress = (importId: number) => {
	const queryClient = useQueryClient();
	const wasActiveRef = useRef(false);
	const progressQuery = useQuery({
		queryKey: ['takeout-import', importId],
		queryFn: () => getTakeoutImport(importId),
		refetchInterval: (query) =>
			query.state.error || !isTakeoutImportActive(query.state.data) ? false : TAKEOUT_IMPORT_POLL_INTERVAL_MS,
	});

	const takeoutImport = progressQuery.data;
	useEffect(() => {
		if (!takeoutImport) return;
		if (isTakeoutImportActive(takeoutImport)) {
			wasActiveRef.current = true;
			return;
		}
		if (!wasActiveRef.current) return;
		wasActiveRef.current = false;
		void queryClient.invalidateQueries({ queryKey: takeoutImportHistoryQueryKey });
	}, [takeoutImport, queryClient]);

	return progressQuery;
};

export default useTakeoutImportProgress;
