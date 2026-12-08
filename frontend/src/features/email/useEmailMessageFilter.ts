import { useCallback, useMemo } from 'react';
import { useSearchParams } from 'react-router-dom';
import type { EmailMessageFilter } from '@/types/email';
import {
	hasActiveEmailMessageFilter,
	parseEmailMessageFilter,
	writeEmailMessageFilter,
} from './emailMessageFilterParams';

const useEmailMessageFilter = () => {
	const [searchParams, setSearchParams] = useSearchParams();
	const serializedParams = searchParams.toString();

	const filter = useMemo(
		() => parseEmailMessageFilter(new URLSearchParams(serializedParams)),
		[serializedParams]
	);

	const changeFilter = useCallback(
		(filterChanges: Partial<EmailMessageFilter>) => {
			setSearchParams(
				(currentParams) =>
					writeEmailMessageFilter(currentParams, {
						...parseEmailMessageFilter(currentParams),
						...filterChanges,
					}),
				{ replace: true }
			);
		},
		[setSearchParams]
	);

	const clearFilter = useCallback(() => {
		setSearchParams((currentParams) => writeEmailMessageFilter(currentParams, {}), {
			replace: true,
		});
	}, [setSearchParams]);

	return {
		filter,
		hasActiveFilter: hasActiveEmailMessageFilter(filter),
		changeFilter,
		clearFilter,
	};
};

export default useEmailMessageFilter;
