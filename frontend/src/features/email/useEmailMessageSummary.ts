import { useQuery } from '@tanstack/react-query';
import { getEmailMessageSummary } from '@/service/email';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { listingStaleTimeMs } from '@/components/providers/queryFreshness';

const notFoundStatus = 404;

const useEmailMessageSummary = (messageId: number) => {
	const summaryQuery = useQuery({
		queryKey: ['email-message-summary', messageId],
		queryFn: () => getEmailMessageSummary(messageId),
		staleTime: listingStaleTimeMs,
		retry: false,
	});
	const { refetch } = summaryQuery;
	const failureStatus = (summaryQuery.error as { response?: { status?: number } } | null)
		?.response?.status;

	return {
		summary: summaryQuery.data,
		isLoading: summaryQuery.isPending,
		isError: summaryQuery.isError,
		isNotAnalyzedYet: failureStatus === notFoundStatus,
		errorMessage: extractBackendErrorMessage(summaryQuery.error),
		retry: () => {
			void refetch();
		},
	};
};

export default useEmailMessageSummary;
