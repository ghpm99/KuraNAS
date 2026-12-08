import { act, renderHook } from '@testing-library/react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
	createGoogleAuthUrl,
	deleteEmailAccount,
	startMicrosoftDeviceCode,
	syncEmailAccountNow,
	updateEmailAccountSyncEnabled,
	updateEmailAiProvider,
} from '@/service/email';
import useEmailSettings from './useEmailSettings';

const mockEnqueueSnackbar = jest.fn();
const mockInvalidateQueries = jest.fn();
const mockSetQueryData = jest.fn();
const mockRefetchStatus = jest.fn();

jest.mock('@tanstack/react-query', () => ({
	useQuery: jest.fn(),
	useMutation: jest.fn(),
	useQueryClient: jest.fn(),
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({
		t: (key: string, variables?: Record<string, string>) =>
			variables?.address ? `${key}:${variables.address}` : key,
	}),
}));

jest.mock('notistack', () => ({
	useSnackbar: () => ({ enqueueSnackbar: mockEnqueueSnackbar }),
}));

jest.mock('@/service/email', () => ({
	getEmailAccounts: jest.fn(),
	getEmailFeatureStatus: jest.fn(),
	deleteEmailAccount: jest.fn(),
	updateEmailAccountSyncEnabled: jest.fn(),
	syncEmailAccountNow: jest.fn(),
	createGoogleAuthUrl: jest.fn(),
	startMicrosoftDeviceCode: jest.fn(),
	getMicrosoftDeviceCodeStatus: jest.fn(),
	getEmailAiProvider: jest.fn(),
	updateEmailAiProvider: jest.fn(),
}));

const mockedUseQuery = useQuery as jest.Mock;
const mockedUseMutation = useMutation as jest.Mock;
const mockedUseQueryClient = useQueryClient as jest.Mock;
const mockedCreateGoogleAuthUrl = createGoogleAuthUrl as jest.Mock;
const mockedSyncEmailAccountNow = syncEmailAccountNow as jest.Mock;
const mockedStartMicrosoftDeviceCode = startMicrosoftDeviceCode as jest.Mock;
const mockedUpdateSyncEnabled = updateEmailAccountSyncEnabled as jest.Mock;
const mockedDeleteEmailAccount = deleteEmailAccount as jest.Mock;
const mockedUpdateProvider = updateEmailAiProvider as jest.Mock;

const sampleAccounts = [
	{
		id: 1,
		provider: 'google',
		address: 'owner@gmail.com',
		display_name: 'Owner',
		status: 'linked',
		sync_enabled: true,
		last_sync_at: null,
		last_error: '',
		created_at: '2026-06-12',
	},
];

type QueryState = {
	data?: unknown;
	isLoading?: boolean;
	isError?: boolean;
	error?: unknown;
};

const allConfiguredStatus = {
	encryption_key_configured: true,
	google_configured: true,
	microsoft_configured: true,
};

const setupQueries = (
	accounts: QueryState,
	deviceStatus: QueryState = {},
	status: QueryState = { data: allConfiguredStatus }
) => {
	mockedUseQuery.mockImplementation(({ queryKey }: { queryKey: string[] }) => {
		if (queryKey[0] === 'email-status') {
			return { isLoading: false, isError: false, refetch: mockRefetchStatus, ...status };
		}
		if (queryKey[0] === 'email-accounts') {
			return { isLoading: false, isError: false, ...accounts };
		}
		return { isLoading: false, isError: false, ...deviceStatus };
	});
};

describe('components/settings/useEmailSettings', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedUseQueryClient.mockReturnValue({
			invalidateQueries: mockInvalidateQueries,
			setQueryData: mockSetQueryData,
		});
		setupQueries({ data: sampleAccounts });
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

	it('exposes the feature status and keeps the account queries enabled when the key is configured', () => {
		const { result } = renderHook(() => useEmailSettings());

		expect(result.current.isIntegrationEnabled).toBe(true);
		expect(result.current.isGoogleConfigured).toBe(true);
		expect(result.current.isMicrosoftConfigured).toBe(true);
		const enabledByKey = Object.fromEntries(
			mockedUseQuery.mock.calls.map(([options]) => [options.queryKey[0], options.enabled])
		);
		expect(enabledByKey['email-accounts']).toBe(true);
		expect(enabledByKey['email-ai-provider']).toBe(true);
	});

	it('disables the account and provider queries when the encryption key is missing', () => {
		setupQueries(
			{},
			{},
			{
				data: {
					encryption_key_configured: false,
					google_configured: true,
					microsoft_configured: true,
				},
			}
		);
		const { result } = renderHook(() => useEmailSettings());

		expect(result.current.isIntegrationEnabled).toBe(false);
		const enabledByKey = Object.fromEntries(
			mockedUseQuery.mock.calls.map(([options]) => [options.queryKey[0], options.enabled])
		);
		expect(enabledByKey['email-accounts']).toBe(false);
		expect(enabledByKey['email-ai-provider']).toBe(false);
	});

	it('reports the status failure and retries by refetching the status', () => {
		const statusError = new Error('network');
		setupQueries({}, {}, { isError: true, error: statusError });
		const { result } = renderHook(() => useEmailSettings());

		expect(result.current.hasStatusError).toBe(true);
		expect(result.current.statusError).toBe(statusError);
		result.current.retryStatus();
		expect(mockRefetchStatus).toHaveBeenCalledTimes(1);
	});

	it('is loading while the status is loading', () => {
		setupQueries({}, {}, { isLoading: true });
		const { result } = renderHook(() => useEmailSettings());

		expect(result.current.isLoading).toBe(true);
	});

	it('exposes the linked accounts', () => {
		const { result } = renderHook(() => useEmailSettings());

		expect(result.current.accounts).toHaveLength(1);
		expect(result.current.deviceCode).toBeNull();
		expect(result.current.deviceStatus).toBeNull();
		expect(result.current.hasError).toBe(false);
	});

	it('shows the backend message verbatim when loading fails (feature disabled)', () => {
		setupQueries({
			data: undefined,
			isError: true,
			error: { response: { data: { error: 'integração desligada: sem chave' } } },
		});
		const { result } = renderHook(() => useEmailSettings());

		expect(result.current.hasError).toBe(true);
		expect(result.current.loadErrorMessage).toBe('integração desligada: sem chave');
	});

	it('falls back to the catalog key when the load failure has no backend message', () => {
		setupQueries({ data: undefined, isError: true, error: new Error('network') });
		const { result } = renderHook(() => useEmailSettings());

		expect(result.current.loadErrorMessage).toBe('ERROR_EMAIL_ACCOUNTS_LOAD');
	});

	it('opens the google consent url in a new tab', async () => {
		mockedCreateGoogleAuthUrl.mockResolvedValue({ auth_url: 'https://accounts.google.com/x' });
		const openSpy = jest.spyOn(window, 'open').mockReturnValue(null);
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleLinkGoogle();
		});

		expect(openSpy).toHaveBeenCalledWith('https://accounts.google.com/x', '_blank', 'noopener');
		openSpy.mockRestore();
	});

	it('surfaces the backend error when the google link fails', async () => {
		mockedCreateGoogleAuthUrl.mockRejectedValue({
			response: { data: { error: 'client não configurado' } },
		});
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleLinkGoogle();
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('client não configurado', {
			variant: 'error',
		});
	});

	it('stores the device code and reports pending status after starting the microsoft flow', async () => {
		const dto = {
			user_code: 'ABC123',
			verification_uri: 'https://microsoft.com/devicelogin',
			expires_in: 900,
			message: 'abra e digite',
		};
		mockedStartMicrosoftDeviceCode.mockResolvedValue(dto);
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleLinkMicrosoft();
		});

		expect(result.current.deviceCode).toEqual(dto);
		expect(result.current.deviceStatus).toBe('pending');
	});

	it('invalidates the accounts when the device link completes', async () => {
		mockedStartMicrosoftDeviceCode.mockResolvedValue({
			user_code: 'ABC123',
			verification_uri: 'v',
			expires_in: 900,
			message: 'm',
		});
		setupQueries({ data: sampleAccounts }, { data: { status: 'linked' } });
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleLinkMicrosoft();
		});

		expect(result.current.deviceStatus).toBe('linked');
		expect(mockInvalidateQueries).toHaveBeenCalledWith({ queryKey: ['email-accounts'] });
	});

	it('falls back to the generic link error without a backend message', async () => {
		mockedStartMicrosoftDeviceCode.mockRejectedValue(new Error('boom'));
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleLinkMicrosoft();
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('EMAIL_ACCOUNT_LINK_FAILED', {
			variant: 'error',
		});
	});

	it('toggles sync and invalidates the listing', async () => {
		mockedUpdateSyncEnabled.mockResolvedValue(undefined);
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleToggleSync(1, false);
		});

		expect(mockedUpdateSyncEnabled).toHaveBeenCalledWith(1, false);
		expect(mockInvalidateQueries).toHaveBeenCalled();
	});

	it('surfaces toggle failures through the snackbar', async () => {
		mockedUpdateSyncEnabled.mockRejectedValue({
			response: { data: { error: 'conta não encontrada' } },
		});
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleToggleSync(9, true);
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('conta não encontrada', {
			variant: 'error',
		});
	});

	it('pauses sync and confirms with the account address', async () => {
		mockedUpdateSyncEnabled.mockResolvedValue(undefined);
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleToggleSync(1, false);
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('EMAIL_SYNC_PAUSED:owner@gmail.com', {
			variant: 'success',
		});
	});

	it('resumes sync and confirms with the account address', async () => {
		mockedUpdateSyncEnabled.mockResolvedValue(undefined);
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleToggleSync(1, true);
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('EMAIL_SYNC_RESUMED:owner@gmail.com', {
			variant: 'success',
		});
	});

	it('uses the update failure key when toggling fails without a server message', async () => {
		mockedUpdateSyncEnabled.mockRejectedValue(new Error('boom'));
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleToggleSync(1, false);
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('EMAIL_ACCOUNT_UPDATE_FAILED', {
			variant: 'error',
		});
		expect(mockEnqueueSnackbar).not.toHaveBeenCalledWith(
			expect.stringContaining('EMAIL_SYNC_'),
			expect.anything()
		);
	});

	it('shows the server error when removing fails with a server message', async () => {
		mockedDeleteEmailAccount.mockRejectedValue({
			response: { data: { error: 'conta não encontrada' } },
		});
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleRemove(1);
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('conta não encontrada', {
			variant: 'error',
		});
	});

	it('shows the server error when the provider change fails with a server message', async () => {
		mockedUpdateProvider.mockRejectedValue({
			response: { data: { error: 'provedor inválido' } },
		});
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleChangeProvider('openai');
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('provedor inválido', {
			variant: 'error',
		});
	});

	it('confirms the AI provider change', async () => {
		mockedUpdateProvider.mockResolvedValue({ provider: 'anthropic' });
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleChangeProvider('anthropic');
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('EMAIL_AI_PROVIDER_SAVED', {
			variant: 'success',
		});
	});

	it('removes an account and shows the backend confirmation', async () => {
		mockedDeleteEmailAccount.mockResolvedValue('conta removida');
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleRemove(1);
		});

		expect(mockedDeleteEmailAccount).toHaveBeenCalledWith(1);
		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('conta removida', { variant: 'success' });
		expect(mockInvalidateQueries).toHaveBeenCalled();
	});

	it('syncs an account now, shows the server message and refreshes the listing', async () => {
		mockedSyncEmailAccountNow.mockResolvedValue('sincronização iniciada');
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleSyncNow(1);
		});

		expect(mockedSyncEmailAccountNow).toHaveBeenCalledWith(1);
		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('sincronização iniciada', {
			variant: 'success',
		});
		expect(mockInvalidateQueries).toHaveBeenCalled();
	});

	it('shows the server error when syncing now is refused', async () => {
		mockedSyncEmailAccountNow.mockRejectedValue({
			response: { data: { error: 'conta pausada' } },
		});
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleSyncNow(1);
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('conta pausada', { variant: 'error' });
	});

	it('falls back to the sync failure key without a server message', async () => {
		mockedSyncEmailAccountNow.mockRejectedValue(new Error('boom'));
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleSyncNow(1);
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ERROR_EMAIL_SYNC_NOW_FAILED', {
			variant: 'error',
		});
	});

	it('surfaces remove failures through the snackbar', async () => {
		mockedDeleteEmailAccount.mockRejectedValue(new Error('boom'));
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleRemove(1);
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('EMAIL_ACCOUNT_REMOVE_FAILED', {
			variant: 'error',
		});
	});

	it('defaults the AI provider to local ollama before the query resolves', () => {
		const { result } = renderHook(() => useEmailSettings());
		expect(result.current.aiProvider).toBe('ollama');
	});

	it('changes the AI provider and caches the new value', async () => {
		mockedUpdateProvider.mockResolvedValue({ provider: 'anthropic' });
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleChangeProvider('anthropic');
		});

		expect(mockedUpdateProvider).toHaveBeenCalledWith('anthropic');
		expect(mockSetQueryData).toHaveBeenCalledWith(['email-ai-provider'], {
			provider: 'anthropic',
		});
	});

	it('surfaces provider change failures through the snackbar', async () => {
		mockedUpdateProvider.mockRejectedValue(new Error('boom'));
		const { result } = renderHook(() => useEmailSettings());

		await act(async () => {
			await result.current.handleChangeProvider('openai');
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ERROR_EMAIL_AI_PROVIDER_SAVE', {
			variant: 'error',
		});
	});
});
