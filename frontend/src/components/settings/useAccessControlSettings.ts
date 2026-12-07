import useI18n from '@/components/i18n/provider/i18nContext';
import {
	createAllowedIP,
	deleteAllowedIP,
	getAllowedIPs,
	getClientIP,
	updateAllowedIP,
} from '@/service/accessControl';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import { useCallback, useState } from 'react';
import { settingsStaleTimeMs } from '@/components/providers/queryFreshness';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';

const cidrFieldErrorStatuses = new Set([400, 409]);

const extractCidrFieldErrorMessage = (error: unknown): string | undefined => {
	const status = (error as { response?: { status?: unknown } } | null)?.response?.status;
	if (typeof status !== 'number' || !cidrFieldErrorStatuses.has(status)) {
		return undefined;
	}
	return extractBackendErrorMessage(error);
};

const useAccessControlSettings = () => {
	const { t } = useI18n();
	const { enqueueSnackbar } = useSnackbar();
	const queryClient = useQueryClient();
	const [cidr, setCidr] = useState('');
	const [label, setLabel] = useState('');
	const [cidrErrorMessage, setCidrErrorMessage] = useState<string | undefined>(undefined);

	const allowedIPsQuery = useQuery({
		queryKey: ['access-control', 'ips'],
		staleTime: settingsStaleTimeMs,
		refetchOnWindowFocus: false,
		queryFn: getAllowedIPs,
		retry: false,
	});
	const clientIPQuery = useQuery({
		queryKey: ['access-control', 'client-ip'],
		queryFn: getClientIP,
		retry: false,
	});

	const invalidate = useCallback(() => {
		void queryClient.invalidateQueries({ queryKey: ['access-control', 'ips'] });
	}, [queryClient]);

	const notifyError = useCallback(
		(error: unknown) => {
			const backendMessage = extractBackendErrorMessage(error);
			enqueueSnackbar(backendMessage ?? t('ACCESS_CONTROL_SAVE_ERROR'), { variant: 'error' });
		},
		[enqueueSnackbar, t]
	);

	const createMutation = useMutation({
		mutationFn: createAllowedIP,
		onSuccess: invalidate,
	});
	const updateMutation = useMutation({
		mutationFn: ({ id, enabled }: { id: number; enabled: boolean }) =>
			updateAllowedIP(id, { enabled }),
		onSuccess: invalidate,
	});
	const deleteMutation = useMutation({
		mutationFn: deleteAllowedIP,
		onSuccess: invalidate,
	});

	const changeCidr = useCallback((value: string) => {
		setCidr(value);
		setCidrErrorMessage(undefined);
	}, []);

	const createEntry = useCallback(
		async (cidrValue: string, labelValue: string) => {
			await createMutation.mutateAsync({ cidr: cidrValue, label: labelValue.trim() });
			setCidr('');
			setLabel('');
			setCidrErrorMessage(undefined);
			enqueueSnackbar(t('SETTINGS_ACCESS_CONTROL_SAVED'), { variant: 'success' });
		},
		[createMutation, enqueueSnackbar, t]
	);

	const handleAdd = useCallback(async () => {
		const trimmedCidr = cidr.trim();
		if (trimmedCidr.length === 0) {
			return;
		}
		try {
			await createEntry(trimmedCidr, label);
		} catch (error) {
			const fieldErrorMessage = extractCidrFieldErrorMessage(error);
			if (fieldErrorMessage) {
				setCidrErrorMessage(fieldErrorMessage);
				return;
			}
			notifyError(error);
		}
	}, [cidr, createEntry, label, notifyError]);

	const handleAddCurrentDevice = useCallback(async () => {
		const clientIP = clientIPQuery.data?.ip;
		if (!clientIP) {
			return;
		}
		try {
			await createEntry(clientIP, label);
		} catch (error) {
			notifyError(error);
		}
	}, [clientIPQuery.data?.ip, createEntry, label, notifyError]);

	const handleToggle = useCallback(
		async (id: number, enabled: boolean) => {
			try {
				await updateMutation.mutateAsync({ id, enabled });
				enqueueSnackbar(t('SETTINGS_ACCESS_CONTROL_SAVED'), { variant: 'success' });
			} catch (error) {
				notifyError(error);
			}
		},
		[enqueueSnackbar, notifyError, t, updateMutation]
	);

	const handleDelete = useCallback(
		async (id: number) => {
			try {
				await deleteMutation.mutateAsync(id);
				enqueueSnackbar(t('SETTINGS_ACCESS_CONTROL_SAVED'), { variant: 'success' });
			} catch (error) {
				notifyError(error);
			}
		},
		[deleteMutation, enqueueSnackbar, notifyError, t]
	);

	return {
		t,
		entries: allowedIPsQuery.data ?? [],
		clientIP: clientIPQuery.data?.ip ?? '',
		isClientAllowed: clientIPQuery.data?.allowed === true,
		isClientLoopback: clientIPQuery.data?.is_loopback === true,
		clientMatchedEntry: clientIPQuery.data?.matched_entry ?? null,
		isLoading: allowedIPsQuery.isLoading,
		isSaving: createMutation.isPending || updateMutation.isPending || deleteMutation.isPending,
		hasError: allowedIPsQuery.isError,
		loadErrorMessage: extractBackendErrorMessage(allowedIPsQuery.error),
		retryLoad: () => void allowedIPsQuery.refetch(),
		hasClientIPError: clientIPQuery.isError,
		clientIPErrorMessage: extractBackendErrorMessage(clientIPQuery.error),
		retryClientIP: () => void clientIPQuery.refetch(),
		cidr,
		cidrErrorMessage,
		label,
		setCidr: changeCidr,
		setLabel,
		handleAdd,
		handleAddCurrentDevice,
		handleToggle,
		handleDelete,
	};
};

export default useAccessControlSettings;
