import { useCallback, useMemo } from 'react';
import { useSearchParams } from 'react-router-dom';
import { focusedMessageParam, parseFocusedMessageId } from './emailMessageFilterParams';

const useFocusedEmailMessage = () => {
	const [searchParams, setSearchParams] = useSearchParams();
	const serializedParams = searchParams.toString();

	const focusedMessageId = useMemo(
		() => parseFocusedMessageId(new URLSearchParams(serializedParams)),
		[serializedParams]
	);

	const closeFocusedMessage = useCallback(() => {
		setSearchParams(
			(currentParams) => {
				const nextParams = new URLSearchParams(currentParams);
				nextParams.delete(focusedMessageParam);
				return nextParams;
			},
			{ replace: true }
		);
	}, [setSearchParams]);

	return { focusedMessageId, closeFocusedMessage };
};

export default useFocusedEmailMessage;
