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
import type { AllowedIPDto, UpdateAllowedIPRequest } from '@/types/accessControl';

export type PendingEntryAction = {
	kind: 'remove' | 'disable';
	entry: AllowedIPDto;
	isCurrentDevice: boolean;
};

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
		void queryClient.invalidateQueries({ queryKey: ['access-control'] });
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
		mutationFn: ({ id, request }: { id: number; request: UpdateAllowedIPRequest }) =>
			updateAllowedIP(id, request),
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
			enqueueSnackbar(t('SETTINGS_ACCESS_CONTROL_ADDED'), { variant: 'success' });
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

	const clientMatchedEntryId = clientIPQuery.data?.matched_entry?.id;
	const isClientLoopback = clientIPQuery.data?.is_loopback === true;
	const isEntryOfCurrentDevice = useCallback(
		(entryId: number) => !isClientLoopback && clientMatchedEntryId === entryId,
		[clientMatchedEntryId, isClientLoopback]
	);

	const [pendingAction, setPendingAction] = useState<PendingEntryAction | null>(null);

	const toggleEntry = useCallback(
		async (id: number, enabled: boolean) => {
			try {
				await updateMutation.mutateAsync({ id, request: { enabled } });
				enqueueSnackbar(
					t(enabled ? 'SETTINGS_ACCESS_CONTROL_ENABLED_DONE' : 'SETTINGS_ACCESS_CONTROL_DISABLED_DONE'),
					{ variant: 'success' }
				);
			} catch (error) {
				notifyError(error);
			}
		},
		[enqueueSnackbar, notifyError, t, updateMutation]
	);

	const deleteEntry = useCallback(
		async (id: number) => {
			try {
				await deleteMutation.mutateAsync(id);
				enqueueSnackbar(t('SETTINGS_ACCESS_CONTROL_REMOVED'), { variant: 'success' });
			} catch (error) {
				notifyError(error);
			}
		},
		[deleteMutation, enqueueSnackbar, notifyError, t]
	);

	const handleToggle = useCallback(
		async (entry: AllowedIPDto, enabled: boolean) => {
			if (!enabled && isEntryOfCurrentDevice(entry.id)) {
				setPendingAction({ kind: 'disable', entry, isCurrentDevice: true });
				return;
			}
			await toggleEntry(entry.id, enabled);
		},
		[isEntryOfCurrentDevice, toggleEntry]
	);

	const requestRemoval = useCallback(
		(entry: AllowedIPDto) => {
			setPendingAction({ kind: 'remove', entry, isCurrentDevice: isEntryOfCurrentDevice(entry.id) });
		},
		[isEntryOfCurrentDevice]
	);

	const cancelPendingAction = useCallback(() => setPendingAction(null), []);

	const [editingEntry, setEditingEntry] = useState<AllowedIPDto | null>(null);
	const [editCidrErrorMessage, setEditCidrErrorMessage] = useState<string | undefined>(undefined);

	const requestEdit = useCallback((entry: AllowedIPDto) => {
		setEditCidrErrorMessage(undefined);
		setEditingEntry(entry);
	}, []);

	const cancelEdit = useCallback(() => {
		setEditingEntry(null);
		setEditCidrErrorMessage(undefined);
	}, []);

	const clearEditCidrError = useCallback(() => setEditCidrErrorMessage(undefined), []);

	const saveEdit = useCallback(
		async (cidrValue: string, labelValue: string) => {
			const trimmedCidr = cidrValue.trim();
			if (!editingEntry || trimmedCidr.length === 0) {
				return;
			}
			try {
				await updateMutation.mutateAsync({
					id: editingEntry.id,
					request: { cidr: trimmedCidr, label: labelValue.trim() },
				});
				setEditingEntry(null);
				enqueueSnackbar(t('SETTINGS_ACCESS_CONTROL_UPDATED'), { variant: 'success' });
			} catch (error) {
				const fieldErrorMessage = extractCidrFieldErrorMessage(error);
				if (fieldErrorMessage) {
					setEditCidrErrorMessage(fieldErrorMessage);
					return;
				}
				notifyError(error);
			}
		},
		[editingEntry, enqueueSnackbar, notifyError, t, updateMutation]
	);

	const confirmPendingAction = useCallback(async () => {
		if (!pendingAction) {
			return;
		}
		if (pendingAction.kind === 'disable') {
			await toggleEntry(pendingAction.entry.id, false);
		} else {
			await deleteEntry(pendingAction.entry.id);
		}
		setPendingAction(null);
	}, [deleteEntry, pendingAction, toggleEntry]);

	return {
		t,
		entries: allowedIPsQuery.data ?? [],
		clientIP: clientIPQuery.data?.ip ?? '',
		isClientAllowed: clientIPQuery.data?.allowed === true,
		isClientLoopback,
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
		requestRemoval,
		pendingAction,
		cancelPendingAction,
		confirmPendingAction,
		editingEntry,
		editCidrErrorMessage,
		requestEdit,
		cancelEdit,
		clearEditCidrError,
		saveEdit,
	};
};

export default useAccessControlSettings;
