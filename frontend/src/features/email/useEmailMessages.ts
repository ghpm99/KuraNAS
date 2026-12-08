import { useInfiniteQuery, useQuery } from '@tanstack/react-query';
import { getEmailAccounts, getEmailFeatureStatus, getEmailMessages } from '@/service/email';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { getNextPageNumber } from '@/shared/pagination/getNextPageNumber';
import useRetryFailedPage from '@/shared/hooks/useRetryFailedPage';
import useReloadInfiniteListFromStart from '@/shared/hooks/useReloadInfiniteListFromStart';
import { listingStaleTimeMs } from '@/components/providers/queryFreshness';
import type { EmailMessageDto } from '@/types/email';
import useEmailMessageFilter from './useEmailMessageFilter';

export const emailMessagesPageSize = 50;

const emailMessagesQueryKeyPrefix = ['email-messages'];

const dedupeById = (messages: EmailMessageDto[]): EmailMessageDto[] => {
	const seenIds = new Set<number>();
	return messages.filter((message) => {
		if (seenIds.has(message.id)) return false;
		seenIds.add(message.id);
		return true;
	});
};

const useEmailMessages = () => {
	const { filter, hasActiveFilter, changeFilter, clearFilter } = useEmailMessageFilter();
	const emailMessagesQueryKey = [...emailMessagesQueryKeyPrefix, filter];
	const statusQuery = useQuery({
		queryKey: ['email-status'],
		queryFn: getEmailFeatureStatus,
		staleTime: listingStaleTimeMs,
		retry: false,
	});
	const isIntegrationEnabled = statusQuery.data?.encryption_key_configured === true;

	const accountsQuery = useQuery({
		queryKey: ['email-accounts'],
		queryFn: getEmailAccounts,
		enabled: isIntegrationEnabled,
		staleTime: listingStaleTimeMs,
		retry: false,
	});

	const messagesQuery = useInfiniteQuery({
		queryKey: emailMessagesQueryKey,
		queryFn: ({ pageParam = 1 }) => getEmailMessages(pageParam, emailMessagesPageSize, filter),
		initialPageParam: 1,
		getNextPageParam: getNextPageNumber,
		enabled: isIntegrationEnabled,
		staleTime: listingStaleTimeMs,
		retry: false,
	});

	const retryFailedPage = useRetryFailedPage(messagesQuery);
	const reloadFromStart = useReloadInfiniteListFromStart(emailMessagesQueryKey, messagesQuery);
	const { refetch: refetchAccounts } = accountsQuery;
	const { refetch: refetchStatus } = statusQuery;

	const messages = dedupeById(
		messagesQuery.data?.pages.flatMap((page) => page?.items ?? []) ?? []
	);
	const accountAddressesById = new Map(
		(accountsQuery.data ?? []).map((account) => [account.id, account.address])
	);

	return {
		filter,
		hasActiveFilter,
		changeFilter,
		clearFilter,
		accounts: accountsQuery.data ?? [],
		messages,
		accountAddressesById,
		isStatusLoading: statusQuery.isPending,
		isStatusError: statusQuery.isError,
		statusErrorMessage: extractBackendErrorMessage(statusQuery.error),
		isIntegrationEnabled,
		hasNoLinkedAccounts: accountsQuery.data?.length === 0,
		isLoading: isIntegrationEnabled && messagesQuery.isPending,
		isError: messagesQuery.isError,
		isNextPageError: messagesQuery.isFetchNextPageError,
		hasNextPage: Boolean(messagesQuery.hasNextPage),
		isFetchingNextPage: messagesQuery.isFetchingNextPage,
		errorMessage: extractBackendErrorMessage(messagesQuery.error),
		fetchNextPage: () => {
			void messagesQuery.fetchNextPage();
		},
		retryFailedPage,
		retryStatus: () => {
			void refetchStatus();
		},
		reload: () => {
			void refetchStatus();
			if (!isIntegrationEnabled) return;
			void refetchAccounts();
			void reloadFromStart();
		},
	};
};

export default useEmailMessages;
