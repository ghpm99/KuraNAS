import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import EmailSettingsSection from './EmailSettingsSection';
import { apiBase } from '@/service';

jest.mock('@/service', () => ({
	apiBase: { get: jest.fn(), post: jest.fn(), put: jest.fn(), delete: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({ t: (key: string) => key }),
}));

const mockedApi = apiBase as unknown as {
	get: jest.Mock;
	post: jest.Mock;
	put: jest.Mock;
	delete: jest.Mock;
};

const accounts = [
	{ id: 1, provider: 'google', address: 'owner@gmail.com', status: 'linked', sync_enabled: true },
];

const twoAccounts = [
	...accounts,
	{
		id: 2,
		provider: 'google',
		address: 'second@gmail.com',
		status: 'linked',
		sync_enabled: true,
	},
];

const allConfiguredStatus = {
	encryption_key_configured: true,
	google_configured: true,
	microsoft_configured: true,
};

const renderSection = () => {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={client}>
			<SnackbarProvider>
				<EmailSettingsSection />
			</SnackbarProvider>
		</QueryClientProvider>
	);
};

describe('components/settings/EmailSettingsSection (seam)', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/email/status') return Promise.resolve({ data: allConfiguredStatus });
			if (url === '/email/accounts') return Promise.resolve({ data: accounts });
			if (url === '/email/settings/provider')
				return Promise.resolve({ data: { provider: 'ollama' } });
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		mockedApi.post.mockResolvedValue({
			data: { auth_url: 'https://accounts.google.com/o/oauth2' },
		});
		mockedApi.put.mockResolvedValue({ data: { provider: 'openai' } });
		mockedApi.delete.mockResolvedValue({ data: { message: 'removida' } });
		jest.spyOn(window, 'open').mockReturnValue(null);
	});

	it('linking Google issues POST /email/accounts/google/auth-url', async () => {
		renderSection();
		await screen.findByText('owner@gmail.com');

		fireEvent.click(screen.getByText('SETTINGS_EMAIL_ADD_GOOGLE'));

		await waitFor(() =>
			expect(mockedApi.post).toHaveBeenCalledWith('/email/accounts/google/auth-url')
		);
	});

	it('linking Microsoft issues POST device-code, shows the code and follows the status until linked', async () => {
		let accountListRequests = 0;
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/email/status') return Promise.resolve({ data: allConfiguredStatus });
			if (url === '/email/accounts') {
				accountListRequests += 1;
				return Promise.resolve({ data: accounts });
			}
			if (url === '/email/settings/provider')
				return Promise.resolve({ data: { provider: 'ollama' } });
			if (url === '/email/accounts/microsoft/device-code/status')
				return Promise.resolve({ data: { status: 'linked' } });
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		mockedApi.post.mockResolvedValue({
			data: {
				user_code: 'ABCD-1234',
				verification_uri: 'https://microsoft.com/devicelogin',
				expires_in: 900,
				message: 'Abra o endereço e digite o código',
			},
		});
		renderSection();
		await screen.findByText('owner@gmail.com');
		const accountRequestsBeforeLink = accountListRequests;

		fireEvent.click(screen.getByText('SETTINGS_EMAIL_ADD_MICROSOFT'));

		await waitFor(() =>
			expect(mockedApi.post).toHaveBeenCalledWith('/email/accounts/microsoft/device-code')
		);
		expect(await screen.findByText('ABCD-1234')).toBeInTheDocument();
		expect(screen.getByText('Abra o endereço e digite o código')).toBeInTheDocument();
		expect(await screen.findByText('SETTINGS_EMAIL_DEVICE_LINKED')).toBeInTheDocument();
		expect(mockedApi.get).toHaveBeenCalledWith('/email/accounts/microsoft/device-code/status');
		await waitFor(() => expect(accountListRequests).toBeGreaterThan(accountRequestsBeforeLink));
	});

	const chooseProvider = async (labelKey: string) => {
		fireEvent.mouseDown(screen.getByRole('combobox'));
		const listbox = await screen.findByRole('listbox');
		fireEvent.click(within(listbox).getByText(labelKey));
	};

	it('choosing a cloud provider asks for confirmation and only saves after confirming', async () => {
		renderSection();
		await screen.findByText('owner@gmail.com');

		await chooseProvider('SETTINGS_EMAIL_AI_PROVIDER_OPENAI');
		const dialog = await screen.findByRole('dialog');
		expect(
			within(dialog).getByText('SETTINGS_EMAIL_AI_PROVIDER_PRIVACY_WARNING')
		).toBeInTheDocument();
		expect(mockedApi.put).not.toHaveBeenCalled();
		fireEvent.click(
			within(dialog).getByRole('button', {
				name: 'SETTINGS_EMAIL_AI_PROVIDER_CLOUD_CONFIRM',
			})
		);

		await waitFor(() =>
			expect(mockedApi.put).toHaveBeenCalledWith('/email/settings/provider', {
				provider: 'openai',
			})
		);
	});

	it('cancelling the cloud confirmation saves nothing and keeps the saved provider', async () => {
		renderSection();
		await screen.findByText('owner@gmail.com');

		await chooseProvider('SETTINGS_EMAIL_AI_PROVIDER_ANTHROPIC');
		fireEvent.click(await screen.findByRole('button', { name: 'ACTION_CANCEL' }));

		await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
		expect(mockedApi.put).not.toHaveBeenCalled();
		expect(screen.getByRole('combobox')).toHaveTextContent('SETTINGS_EMAIL_AI_PROVIDER_OLLAMA');
	});

	it.each([
		['SETTINGS_EMAIL_AI_PROVIDER_AUTO', 'auto'],
		['SETTINGS_EMAIL_AI_PROVIDER_OLLAMA', 'ollama'],
	])('choosing %s saves right away without a dialog', async (labelKey, provider) => {
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/email/status') return Promise.resolve({ data: allConfiguredStatus });
			if (url === '/email/accounts') return Promise.resolve({ data: accounts });
			if (url === '/email/settings/provider')
				return Promise.resolve({
					data: { provider: provider === 'auto' ? 'ollama' : 'auto' },
				});
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		renderSection();
		await screen.findByText('owner@gmail.com');
		await screen.findByRole('combobox');

		await chooseProvider(labelKey);

		await waitFor(() =>
			expect(mockedApi.put).toHaveBeenCalledWith('/email/settings/provider', { provider })
		);
		expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
	});

	it('a failed provider load shows the error with retry, keeps the accounts and never shows an invented provider', async () => {
		let isProviderServerUp = false;
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/email/status') return Promise.resolve({ data: allConfiguredStatus });
			if (url === '/email/accounts') return Promise.resolve({ data: accounts });
			if (url === '/email/settings/provider')
				return isProviderServerUp
					? Promise.resolve({ data: { provider: 'anthropic' } })
					: Promise.reject({
							response: { status: 500, data: { error: 'provedor fora' } },
						});
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		renderSection();

		expect(await screen.findByText('provedor fora')).toBeInTheDocument();
		expect(screen.getByText('owner@gmail.com')).toBeInTheDocument();
		expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_EMAIL_AI_PROVIDER_OLLAMA')).not.toBeInTheDocument();

		isProviderServerUp = true;
		fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_SECTION_RETRY' }));

		const providerSelect = await screen.findByRole('combobox');
		expect(providerSelect).toHaveTextContent('SETTINGS_EMAIL_AI_PROVIDER_ANTHROPIC');
		expect(screen.queryByText('provedor fora')).not.toBeInTheDocument();
	});

	it('toggling account sync issues PUT /email/accounts/:id/sync-enabled', async () => {
		renderSection();
		await screen.findByText('owner@gmail.com');

		fireEvent.click(screen.getByLabelText('SETTINGS_EMAIL_SYNC_ENABLED'));

		await waitFor(() =>
			expect(mockedApi.put).toHaveBeenCalledWith('/email/accounts/1/sync-enabled', {
				sync_enabled: false,
			})
		);
	});

	it('keeps the other account controls enabled while one account is being paused', async () => {
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/email/status') return Promise.resolve({ data: allConfiguredStatus });
			if (url === '/email/accounts') return Promise.resolve({ data: twoAccounts });
			if (url === '/email/settings/provider')
				return Promise.resolve({ data: { provider: 'ollama' } });
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		mockedApi.put.mockReturnValue(new Promise(() => undefined));
		renderSection();
		await screen.findByText('second@gmail.com');

		const [pausedAccountSwitch, otherAccountSwitch] = screen.getAllByLabelText(
			'SETTINGS_EMAIL_SYNC_ENABLED'
		) as [HTMLElement, HTMLElement];
		const [, otherAccountRemoveButton] = screen.getAllByRole('button', {
			name: 'SETTINGS_EMAIL_REMOVE',
		}) as [HTMLElement, HTMLElement];
		fireEvent.click(pausedAccountSwitch);

		await waitFor(() => expect(pausedAccountSwitch).toBeDisabled());
		expect(otherAccountSwitch).toBeEnabled();
		expect(otherAccountRemoveButton).toBeEnabled();
		expect(screen.getByText('SETTINGS_EMAIL_ADD_GOOGLE').closest('button')).toBeEnabled();
	});

	it('removing an account issues DELETE /email/accounts/:id only after confirming', async () => {
		renderSection();
		await screen.findByText('owner@gmail.com');

		fireEvent.click(screen.getByText('SETTINGS_EMAIL_REMOVE'));
		fireEvent.click(await screen.findByRole('button', { name: 'ACTION_CANCEL' }));
		await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
		expect(mockedApi.delete).not.toHaveBeenCalled();

		fireEvent.click(screen.getByText('SETTINGS_EMAIL_REMOVE'));
		const dialog = await screen.findByRole('dialog');
		fireEvent.click(within(dialog).getByRole('button', { name: 'SETTINGS_EMAIL_REMOVE' }));

		await waitFor(() => expect(mockedApi.delete).toHaveBeenCalledWith('/email/accounts/1'));
	});

	it('sync now issues POST /email/accounts/:id/sync without a body and shows the server message', async () => {
		mockedApi.post.mockResolvedValue({
			data: { job_id: 'job-1', message: 'sincronização iniciada' },
		});
		renderSection();
		await screen.findByText('owner@gmail.com');

		fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_EMAIL_SYNC_NOW' }));

		await waitFor(() => expect(mockedApi.post).toHaveBeenCalledWith('/email/accounts/1/sync'));
		expect(await screen.findByText('sincronização iniciada')).toBeInTheDocument();
	});

	it('sync now shows the server error when refused with 409', async () => {
		mockedApi.post.mockRejectedValue({
			response: { status: 409, data: { error: 'conta pausada' } },
		});
		renderSection();
		await screen.findByText('owner@gmail.com');

		fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_EMAIL_SYNC_NOW' }));

		expect(await screen.findByText('conta pausada')).toBeInTheDocument();
	});

	it('without the encryption key explains the disabled integration and never calls the 503 routes', async () => {
		mockedApi.get.mockImplementation((url: string) =>
			url === '/email/status'
				? Promise.resolve({
						data: { ...allConfiguredStatus, encryption_key_configured: false },
					})
				: Promise.reject(new Error(`unexpected GET ${url}`))
		);
		renderSection();

		expect(await screen.findByText('SETTINGS_EMAIL_DISABLED')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_EMAIL_ADD_GOOGLE')).not.toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_EMAIL_ADD_MICROSOFT')).not.toBeInTheDocument();
		expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
		const requestedUrls = mockedApi.get.mock.calls.map(([url]) => url);
		expect(requestedUrls).toEqual(['/email/status']);
	});

	it('disables the Google link with the reason when only the Google client is missing', async () => {
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/email/status')
				return Promise.resolve({
					data: { ...allConfiguredStatus, google_configured: false },
				});
			if (url === '/email/accounts') return Promise.resolve({ data: accounts });
			if (url === '/email/settings/provider')
				return Promise.resolve({ data: { provider: 'ollama' } });
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		renderSection();
		await screen.findByText('owner@gmail.com');

		expect(screen.getByRole('button', { name: 'SETTINGS_EMAIL_ADD_GOOGLE' })).toBeDisabled();
		expect(screen.getByText('SETTINGS_EMAIL_GOOGLE_NOT_CONFIGURED')).toBeInTheDocument();
		expect(screen.getByRole('button', { name: 'SETTINGS_EMAIL_ADD_MICROSOFT' })).toBeEnabled();
	});

	it('retries the status after a failure and then shows the section', async () => {
		let statusCalls = 0;
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/email/status') {
				statusCalls += 1;
				return statusCalls === 1
					? Promise.reject({ response: { data: { error: 'servidor fora do ar' } } })
					: Promise.resolve({ data: allConfiguredStatus });
			}
			if (url === '/email/accounts') return Promise.resolve({ data: accounts });
			if (url === '/email/settings/provider')
				return Promise.resolve({ data: { provider: 'ollama' } });
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		renderSection();

		expect(await screen.findByText('servidor fora do ar')).toBeInTheDocument();
		fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_SECTION_RETRY' }));

		expect(await screen.findByText('owner@gmail.com')).toBeInTheDocument();
		expect(statusCalls).toBe(2);
	});
});
