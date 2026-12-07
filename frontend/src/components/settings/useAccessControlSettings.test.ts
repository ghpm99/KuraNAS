import { act, renderHook } from '@testing-library/react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
	createAllowedIP,
	deleteAllowedIP,
	updateAllowedIP,
} from '@/service/accessControl';
import useAccessControlSettings from './useAccessControlSettings';

const mockEnqueueSnackbar = jest.fn();
const mockInvalidateQueries = jest.fn();

jest.mock('@tanstack/react-query', () => ({
	useQuery: jest.fn(),
	useMutation: jest.fn(),
	useQueryClient: jest.fn(),
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({
		t: (key: string, params?: Record<string, string>) =>
			params ? `${key}:${Object.values(params).join(',')}` : key,
	}),
}));

jest.mock('notistack', () => ({
	useSnackbar: () => ({ enqueueSnackbar: mockEnqueueSnackbar }),
}));

jest.mock('@/service/accessControl', () => ({
	getAllowedIPs: jest.fn(),
	getClientIP: jest.fn(),
	createAllowedIP: jest.fn(),
	updateAllowedIP: jest.fn(),
	deleteAllowedIP: jest.fn(),
}));

const mockedUseQuery = useQuery as jest.Mock;
const mockedUseMutation = useMutation as jest.Mock;
const mockedUseQueryClient = useQueryClient as jest.Mock;
const mockedCreateAllowedIP = createAllowedIP as jest.Mock;
const mockedUpdateAllowedIP = updateAllowedIP as jest.Mock;
const mockedDeleteAllowedIP = deleteAllowedIP as jest.Mock;

const sampleEntries = [
	{ id: 1, cidr: '192.168.1.10/32', label: 'notebook', enabled: true, created_at: '2026-06-11' },
	{ id: 2, cidr: '192.168.1.0/24', label: '', enabled: false, created_at: '2026-06-11' },
];

describe('components/settings/useAccessControlSettings', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedUseQueryClient.mockReturnValue({ invalidateQueries: mockInvalidateQueries });
		mockedUseQuery.mockImplementation(({ queryKey }: { queryKey: string[] }) => {
			if (queryKey[1] === 'client-ip') {
				return { data: { ip: '192.168.1.77' }, isLoading: false, isError: false };
			}
			return { data: sampleEntries, isLoading: false, isError: false };
		});
		// Run the real mutationFn + onSuccess so the hook is exercised end to end.
		mockedUseMutation.mockImplementation(
			({
				mutationFn,
				onSuccess,
			}: {
				mutationFn: (args: unknown) => Promise<unknown>;
				onSuccess?: (result: unknown) => void;
			}) => ({
				mutateAsync: async (args: unknown) => {
					const result = await mutationFn(args);
					onSuccess?.(result);
					return result;
				},
				isPending: false,
			})
		);
	});

	it('exposes entries and the requester client IP', () => {
		const { result } = renderHook(() => useAccessControlSettings());

		expect(result.current.entries).toHaveLength(2);
		expect(result.current.clientIP).toBe('192.168.1.77');
		expect(result.current.isLoading).toBe(false);
		expect(result.current.hasError).toBe(false);
	});

	it('creates an entry with trimmed values and resets the form', async () => {
		mockedCreateAllowedIP.mockResolvedValue(sampleEntries[0]);
		const { result } = renderHook(() => useAccessControlSettings());

		act(() => {
			result.current.setCidr('  192.168.1.10  ');
			result.current.setLabel(' notebook ');
		});
		await act(async () => {
			await result.current.handleAdd();
		});

		expect(mockedCreateAllowedIP).toHaveBeenCalledWith({
			cidr: '192.168.1.10',
			label: 'notebook',
		});
		expect(mockInvalidateQueries).toHaveBeenCalled();
		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('SETTINGS_ACCESS_CONTROL_ADDED', {
			variant: 'success',
		});
		expect(result.current.cidr).toBe('');
		expect(result.current.label).toBe('');
	});

	it('ignores an empty cidr on add', async () => {
		const { result } = renderHook(() => useAccessControlSettings());

		await act(async () => {
			await result.current.handleAdd();
		});

		expect(mockedCreateAllowedIP).not.toHaveBeenCalled();
	});

	it('registers the current device using the detected client IP', async () => {
		mockedCreateAllowedIP.mockResolvedValue(sampleEntries[0]);
		const { result } = renderHook(() => useAccessControlSettings());

		await act(async () => {
			await result.current.handleAddCurrentDevice();
		});

		expect(mockedCreateAllowedIP).toHaveBeenCalledWith({ cidr: '192.168.1.77', label: '' });
	});

	it('shows the backend error verbatim when the create fails', async () => {
		mockedCreateAllowedIP.mockRejectedValue({
			response: { data: { error: 'mensagem traduzida do backend' } },
		});
		const { result } = renderHook(() => useAccessControlSettings());

		act(() => {
			result.current.setCidr('bogus');
		});
		await act(async () => {
			await result.current.handleAdd();
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('mensagem traduzida do backend', {
			variant: 'error',
		});
	});

	it('puts a rejected cidr message on the field, keeps the typed value and skips the snackbar', async () => {
		mockedCreateAllowedIP.mockRejectedValue({
			response: { status: 400, data: { error: 'Endereço IP ou faixa CIDR inválida' } },
		});
		const { result } = renderHook(() => useAccessControlSettings());

		act(() => {
			result.current.setCidr('nao-e-ip');
		});
		await act(async () => {
			await result.current.handleAdd();
		});

		expect(result.current.cidrErrorMessage).toBe('Endereço IP ou faixa CIDR inválida');
		expect(result.current.cidr).toBe('nao-e-ip');
		expect(mockEnqueueSnackbar).not.toHaveBeenCalled();

		act(() => {
			result.current.setCidr('192.168.1.20');
		});
		expect(result.current.cidrErrorMessage).toBeUndefined();
	});

	it('shows a duplicate entry on the field too', async () => {
		mockedCreateAllowedIP.mockRejectedValue({
			response: { status: 409, data: { error: 'IP ou faixa já cadastrado' } },
		});
		const { result } = renderHook(() => useAccessControlSettings());

		act(() => {
			result.current.setCidr('192.168.1.10/32');
		});
		await act(async () => {
			await result.current.handleAdd();
		});

		expect(result.current.cidrErrorMessage).toBe('IP ou faixa já cadastrado');
	});

	it('keeps adding the current device failures in the snackbar, not on the field', async () => {
		mockedCreateAllowedIP.mockRejectedValue({
			response: { status: 409, data: { error: 'IP ou faixa já cadastrado' } },
		});
		const { result } = renderHook(() => useAccessControlSettings());

		await act(async () => {
			await result.current.handleAddCurrentDevice();
		});

		expect(result.current.cidrErrorMessage).toBeUndefined();
		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('IP ou faixa já cadastrado', { variant: 'error' });
	});

	it('falls back to the generic error key when the failure has no backend message', async () => {
		mockedCreateAllowedIP.mockRejectedValue(new Error('network down'));
		const { result } = renderHook(() => useAccessControlSettings());

		act(() => {
			result.current.setCidr('192.168.1.10');
		});
		await act(async () => {
			await result.current.handleAdd();
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ACCESS_CONTROL_SAVE_ERROR', {
			variant: 'error',
		});
	});

	it('toggles and deletes entries', async () => {
		mockedUpdateAllowedIP.mockResolvedValue({ ...sampleEntries[0], enabled: false });
		mockedDeleteAllowedIP.mockResolvedValue(undefined);
		const { result } = renderHook(() => useAccessControlSettings());

		await act(async () => {
			await result.current.handleToggle(sampleEntries[0]!, false);
		});
		expect(mockedUpdateAllowedIP).toHaveBeenCalledWith(1, { enabled: false });

		act(() => {
			result.current.requestRemoval(sampleEntries[1]!);
		});
		await act(async () => {
			await result.current.confirmPendingAction();
		});
		expect(mockedDeleteAllowedIP).toHaveBeenCalledWith(2);
		expect(mockInvalidateQueries).toHaveBeenCalledTimes(2);
		expect(mockInvalidateQueries).toHaveBeenCalledWith({ queryKey: ['access-control'] });
		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('SETTINGS_ACCESS_CONTROL_DISABLED_DONE', { variant: 'success' });
		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('SETTINGS_ACCESS_CONTROL_REMOVED', { variant: 'success' });
	});

	it('confirms enabling an entry with its own message', async () => {
		mockedUpdateAllowedIP.mockResolvedValue({ ...sampleEntries[1], enabled: true });
		const { result } = renderHook(() => useAccessControlSettings());

		await act(async () => {
			await result.current.handleToggle(sampleEntries[1]!, true);
		});

		expect(mockedUpdateAllowedIP).toHaveBeenCalledWith(2, { enabled: true });
		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('SETTINGS_ACCESS_CONTROL_ENABLED_DONE', { variant: 'success' });
	});

	it('asks before removing an entry and removes nothing when cancelled', async () => {
		const { result } = renderHook(() => useAccessControlSettings());

		act(() => {
			result.current.requestRemoval(sampleEntries[1]!);
		});
		expect(result.current.pendingAction).toEqual({
			kind: 'remove',
			entry: sampleEntries[1],
			isCurrentDevice: false,
		});

		act(() => {
			result.current.cancelPendingAction();
		});
		expect(result.current.pendingAction).toBeNull();
		expect(mockedDeleteAllowedIP).not.toHaveBeenCalled();
	});

	it('flags the current device entry and asks before disabling it', async () => {
		mockedUseQuery.mockImplementation(({ queryKey }: { queryKey: string[] }) => {
			if (queryKey[1] === 'client-ip') {
				return {
					data: { ip: '192.168.1.10', allowed: true, is_loopback: false, matched_entry: sampleEntries[0] },
					isLoading: false,
					isError: false,
				};
			}
			return { data: sampleEntries, isLoading: false, isError: false };
		});
		mockedUpdateAllowedIP.mockResolvedValue({ ...sampleEntries[0], enabled: false });
		const { result } = renderHook(() => useAccessControlSettings());

		await act(async () => {
			await result.current.handleToggle(sampleEntries[0]!, false);
		});
		expect(mockedUpdateAllowedIP).not.toHaveBeenCalled();
		expect(result.current.pendingAction).toEqual({
			kind: 'disable',
			entry: sampleEntries[0],
			isCurrentDevice: true,
		});

		await act(async () => {
			await result.current.confirmPendingAction();
		});
		expect(mockedUpdateAllowedIP).toHaveBeenCalledWith(1, { enabled: false });
		expect(result.current.pendingAction).toBeNull();

		act(() => {
			result.current.requestRemoval(sampleEntries[0]!);
		});
		expect(result.current.pendingAction?.isCurrentDevice).toBe(true);
	});

	it('never treats an entry as the current device on the server itself', () => {
		mockedUseQuery.mockImplementation(({ queryKey }: { queryKey: string[] }) => {
			if (queryKey[1] === 'client-ip') {
				return {
					data: { ip: '127.0.0.1', allowed: true, is_loopback: true, matched_entry: sampleEntries[0] },
					isLoading: false,
					isError: false,
				};
			}
			return { data: sampleEntries, isLoading: false, isError: false };
		});
		const { result } = renderHook(() => useAccessControlSettings());

		act(() => {
			result.current.requestRemoval(sampleEntries[0]!);
		});
		expect(result.current.pendingAction?.isCurrentDevice).toBe(false);
	});

	it('does nothing when confirming without a pending action', async () => {
		const { result } = renderHook(() => useAccessControlSettings());

		await act(async () => {
			await result.current.confirmPendingAction();
		});
		expect(mockedDeleteAllowedIP).not.toHaveBeenCalled();
		expect(mockedUpdateAllowedIP).not.toHaveBeenCalled();
	});

	it('edits an entry via update with trimmed cidr and label, then closes', async () => {
		mockedUpdateAllowedIP.mockResolvedValue({ ...sampleEntries[0], cidr: '10.0.0.0/8', label: 'vpn' });
		const { result } = renderHook(() => useAccessControlSettings());

		act(() => {
			result.current.requestEdit(sampleEntries[0]!);
		});
		expect(result.current.editingEntry).toEqual(sampleEntries[0]);

		await act(async () => {
			await result.current.saveEdit(' 10.0.0.0/8 ', ' vpn ');
		});

		expect(mockedUpdateAllowedIP).toHaveBeenCalledWith(1, { cidr: '10.0.0.0/8', label: 'vpn' });
		expect(result.current.editingEntry).toBeNull();
		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('SETTINGS_ACCESS_CONTROL_UPDATED', { variant: 'success' });
	});

	it('keeps the edit open with the server rejection on the cidr field', async () => {
		mockedUpdateAllowedIP.mockRejectedValue({
			response: { status: 409, data: { error: 'IP ou faixa já cadastrado' } },
		});
		const { result } = renderHook(() => useAccessControlSettings());

		act(() => {
			result.current.requestEdit(sampleEntries[0]!);
		});
		await act(async () => {
			await result.current.saveEdit('192.168.1.0/24', '');
		});

		expect(result.current.editingEntry).toEqual(sampleEntries[0]);
		expect(result.current.editCidrErrorMessage).toBe('IP ou faixa já cadastrado');
		expect(mockEnqueueSnackbar).not.toHaveBeenCalled();

		act(() => {
			result.current.clearEditCidrError();
		});
		expect(result.current.editCidrErrorMessage).toBeUndefined();

		act(() => {
			result.current.cancelEdit();
		});
		expect(result.current.editingEntry).toBeNull();
	});

	it('sends edit failures without a field cause to the snackbar and ignores empty or orphan saves', async () => {
		mockedUpdateAllowedIP.mockRejectedValue(new Error('network down'));
		const { result } = renderHook(() => useAccessControlSettings());

		await act(async () => {
			await result.current.saveEdit('10.0.0.1', '');
		});
		expect(mockedUpdateAllowedIP).not.toHaveBeenCalled();

		act(() => {
			result.current.requestEdit(sampleEntries[0]!);
		});
		await act(async () => {
			await result.current.saveEdit('   ', '');
		});
		expect(mockedUpdateAllowedIP).not.toHaveBeenCalled();

		await act(async () => {
			await result.current.saveEdit('10.0.0.1', '');
		});
		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ACCESS_CONTROL_SAVE_ERROR', { variant: 'error' });
	});

	it('surfaces toggle/delete failures through the snackbar', async () => {
		mockedUpdateAllowedIP.mockRejectedValue({ response: { data: { error: 'erro do servidor' } } });
		mockedDeleteAllowedIP.mockRejectedValue(new Error('boom'));
		const { result } = renderHook(() => useAccessControlSettings());

		await act(async () => {
			await result.current.handleToggle(sampleEntries[0]!, false);
		});
		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('erro do servidor', { variant: 'error' });

		act(() => {
			result.current.requestRemoval(sampleEntries[1]!);
		});
		await act(async () => {
			await result.current.confirmPendingAction();
		});
		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ACCESS_CONTROL_SAVE_ERROR', {
			variant: 'error',
		});
	});
});
