import useI18n from '@/components/i18n/provider/i18nContext';
import {
	createGoogleAuthUrl,
	deleteEmailAccount,
	getEmailAccounts,
	getEmailAiProvider,
	getEmailFeatureStatus,
	getMicrosoftDeviceCodeStatus,
	startMicrosoftDeviceCode,
	syncEmailAccountNow,
	updateEmailAccountSyncEnabled,
	updateEmailAiProvider,
} from '@/service/email';
import type { EmailAiProvider, EmailDeviceCodeDto, EmailDeviceCodeStatus } from '@/types/email';

const CLOUD_PROVIDERS: ReadonlySet<EmailAiProvider> = new Set<EmailAiProvider>([
	'openai',
	'anthropic',
]);

export const isCloudEmailProvider = (provider: EmailAiProvider): boolean =>
	CLOUD_PROVIDERS.has(provider);
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import { useCallback, useEffect, useState } from 'react';
import { settingsStaleTimeMs } from '@/components/providers/queryFreshness';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';

const DEVICE_STATUS_POLL_MS = 3000;
const GOOGLE_LINK_WAIT_LIMIT_MS = 10 * 60 * 1000;

const useEmailSettings = () => {
	const { t } = useI18n();
	const { enqueueSnackbar } = useSnackbar();
	const queryClient = useQueryClient();
	const [deviceCode, setDeviceCode] = useState<EmailDeviceCodeDto | null>(null);
	const [pendingSyncToggleAccountId, setPendingSyncToggleAccountId] = useState<number | null>(
		null
	);
	const [pendingRemovalAccountId, setPendingRemovalAccountId] = useState<number | null>(null);
	const [linkedAccountIdsBeforeGoogleLink, setLinkedAccountIdsBeforeGoogleLink] = useState<
		number[] | null
	>(null);

	const statusQuery = useQuery({
		queryKey: ['email-status'],
		staleTime: settingsStaleTimeMs,
		refetchOnWindowFocus: false,
		queryFn: getEmailFeatureStatus,
		retry: false,
	});
	const featureStatus = statusQuery.data;
	const isIntegrationEnabled = featureStatus?.encryption_key_configured === true;

	const accountsQuery = useQuery({
		queryKey: ['email-accounts'],
		enabled: isIntegrationEnabled,
		staleTime: settingsStaleTimeMs,
		refetchOnWindowFocus: false,
		queryFn: getEmailAccounts,
		retry: false,
	});

	const deviceStatusQuery = useQuery({
		queryKey: ['email-device-status'],
		queryFn: getMicrosoftDeviceCodeStatus,
		enabled: deviceCode !== null,
		refetchInterval: (query) =>
			!query.state.data || query.state.data.status === 'pending'
				? DEVICE_STATUS_POLL_MS
				: false,
		retry: false,
	});

	const deviceStatus: EmailDeviceCodeStatus | null = deviceCode
		? (deviceStatusQuery.data?.status ?? 'pending')
		: null;

	const providerQuery = useQuery({
		queryKey: ['email-ai-provider'],
		staleTime: settingsStaleTimeMs,
		refetchOnWindowFocus: false,
		queryFn: getEmailAiProvider,
		enabled: isIntegrationEnabled,
		retry: false,
	});

	const invalidateAccounts = useCallback(() => {
		void queryClient.invalidateQueries({ queryKey: ['email-accounts'] });
	}, [queryClient]);

	useEffect(() => {
		if (deviceStatus === 'linked') {
			invalidateAccounts();
		}
	}, [deviceStatus, invalidateAccounts]);

	const notifyError = useCallback(
		(error: unknown, fallbackMessageKey = 'EMAIL_ACCOUNT_LINK_FAILED') => {
			const backendMessage = extractBackendErrorMessage(error);
			enqueueSnackbar(backendMessage ?? t(fallbackMessageKey), {
				variant: 'error',
			});
		},
		[enqueueSnackbar, t]
	);

	const syncMutation = useMutation({
		mutationFn: ({ id, enabled }: { id: number; enabled: boolean }) =>
			updateEmailAccountSyncEnabled(id, enabled),
		onSuccess: invalidateAccounts,
	});
	const syncNowMutation = useMutation({
		mutationFn: syncEmailAccountNow,
		onSuccess: invalidateAccounts,
	});
	const deleteMutation = useMutation({
		mutationFn: deleteEmailAccount,
		onSuccess: invalidateAccounts,
	});
	const providerMutation = useMutation({
		mutationFn: updateEmailAiProvider,
		onSuccess: (data) => {
			queryClient.setQueryData(['email-ai-provider'], data);
		},
	});

	const accounts = accountsQuery.data;

	const stopAwaitingGoogleLink = useCallback(() => setLinkedAccountIdsBeforeGoogleLink(null), []);

	const newlyLinkedGoogleAccount = linkedAccountIdsBeforeGoogleLink
		? accounts?.find(
				(account) =>
					account.status === 'linked' &&
					!linkedAccountIdsBeforeGoogleLink.includes(account.id)
			)
		: undefined;
	const isAwaitingGoogleLink =
		linkedAccountIdsBeforeGoogleLink !== null && newlyLinkedGoogleAccount === undefined;
	const newlyLinkedGoogleAddress = newlyLinkedGoogleAccount?.address;

	useEffect(() => {
		if (!newlyLinkedGoogleAddress) return;
		enqueueSnackbar(t('EMAIL_GOOGLE_LINK_SUCCESS', { address: newlyLinkedGoogleAddress }), {
			variant: 'success',
		});
	}, [newlyLinkedGoogleAddress, enqueueSnackbar, t]);

	useEffect(() => {
		if (!isAwaitingGoogleLink) return;
		const revalidateWhenVisible = () => {
			if (document.visibilityState === 'hidden') return;
			invalidateAccounts();
		};
		window.addEventListener('focus', revalidateWhenVisible);
		document.addEventListener('visibilitychange', revalidateWhenVisible);
		const waitLimitTimer = setTimeout(stopAwaitingGoogleLink, GOOGLE_LINK_WAIT_LIMIT_MS);
		return () => {
			window.removeEventListener('focus', revalidateWhenVisible);
			document.removeEventListener('visibilitychange', revalidateWhenVisible);
			clearTimeout(waitLimitTimer);
		};
	}, [isAwaitingGoogleLink, invalidateAccounts, stopAwaitingGoogleLink]);

	const handleLinkGoogle = useCallback(async () => {
		try {
			const { auth_url: authUrl } = await createGoogleAuthUrl();
			window.open(authUrl, '_blank', 'noopener');
			setLinkedAccountIdsBeforeGoogleLink(
				(accounts ?? [])
					.filter((account) => account.status === 'linked')
					.map((account) => account.id)
			);
		} catch (error) {
			notifyError(error);
		}
	}, [accounts, notifyError]);

	const handleLinkMicrosoft = useCallback(async () => {
		try {
			setDeviceCode(await startMicrosoftDeviceCode());
		} catch (error) {
			notifyError(error);
		}
	}, [notifyError]);

	const handleToggleSync = useCallback(
		async (id: number, enabled: boolean) => {
			setPendingSyncToggleAccountId(id);
			try {
				await syncMutation.mutateAsync({ id, enabled });
				const accountAddress =
					accounts?.find((account) => account.id === id)?.address ?? '';
				enqueueSnackbar(
					t(enabled ? 'EMAIL_SYNC_RESUMED' : 'EMAIL_SYNC_PAUSED', {
						address: accountAddress,
					}),
					{ variant: 'success' }
				);
			} catch (error) {
				notifyError(error, 'EMAIL_ACCOUNT_UPDATE_FAILED');
			} finally {
				setPendingSyncToggleAccountId(null);
			}
		},
		[accounts, enqueueSnackbar, notifyError, syncMutation, t]
	);

	const handleSyncNow = useCallback(
		async (id: number) => {
			try {
				const syncConfirmationMessage = await syncNowMutation.mutateAsync(id);
				if (syncConfirmationMessage) {
					enqueueSnackbar(syncConfirmationMessage, { variant: 'success' });
				}
			} catch (error) {
				notifyError(error, 'ERROR_EMAIL_SYNC_NOW_FAILED');
			}
		},
		[enqueueSnackbar, notifyError, syncNowMutation]
	);

	const handleRemove = useCallback(
		async (id: number) => {
			setPendingRemovalAccountId(id);
			try {
				const removalConfirmationMessage = await deleteMutation.mutateAsync(id);
				if (removalConfirmationMessage) {
					enqueueSnackbar(removalConfirmationMessage, { variant: 'success' });
				}
			} catch (error) {
				notifyError(error, 'EMAIL_ACCOUNT_REMOVE_FAILED');
			} finally {
				setPendingRemovalAccountId(null);
			}
		},
		[deleteMutation, enqueueSnackbar, notifyError]
	);

	const handleChangeProvider = useCallback(
		async (provider: EmailAiProvider) => {
			try {
				await providerMutation.mutateAsync(provider);
				enqueueSnackbar(t('EMAIL_AI_PROVIDER_SAVED'), { variant: 'success' });
			} catch (error) {
				notifyError(error, 'ERROR_EMAIL_AI_PROVIDER_SAVE');
			}
		},
		[enqueueSnackbar, notifyError, providerMutation, t]
	);

	return {
		t,
		accounts: accounts ?? [],
		isLoading: statusQuery.isLoading || (isIntegrationEnabled && accountsQuery.isLoading),
		isIntegrationEnabled,
		isGoogleConfigured: featureStatus?.google_configured === true,
		isMicrosoftConfigured: featureStatus?.microsoft_configured === true,
		hasStatusError: statusQuery.isError,
		statusError: statusQuery.error,
		retryStatus: () => void statusQuery.refetch(),
		pendingSyncToggleAccountId,
		pendingRemovalAccountId,
		hasError: accountsQuery.isError,
		loadErrorMessage:
			extractBackendErrorMessage(accountsQuery.error) ?? t('ERROR_EMAIL_ACCOUNTS_LOAD'),
		deviceCode,
		deviceStatus,
		isAwaitingGoogleLink,
		stopAwaitingGoogleLink,
		syncingAccountId: syncNowMutation.isPending ? (syncNowMutation.variables ?? null) : null,
		aiProvider: providerQuery.data?.provider,
		isProviderLoading: providerQuery.isLoading,
		hasProviderError: providerQuery.isError,
		providerError: providerQuery.error,
		retryProvider: () => void providerQuery.refetch(),
		isProviderSaving: providerMutation.isPending,
		handleLinkGoogle,
		handleLinkMicrosoft,
		handleToggleSync,
		handleSyncNow,
		handleRemove,
		handleChangeProvider,
	};
};

export default useEmailSettings;
