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
			if (url === '/email/settings/provider') return Promise.resolve({ data: { provider: 'ollama' } });
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		mockedApi.post.mockResolvedValue({ data: { auth_url: 'https://accounts.google.com/o/oauth2' } });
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

	it('changing the AI provider issues PUT /email/settings/provider', async () => {
		renderSection();
		await screen.findByText('owner@gmail.com');

		fireEvent.mouseDown(screen.getByRole('combobox'));
		const listbox = await screen.findByRole('listbox');
		fireEvent.click(within(listbox).getByText('SETTINGS_EMAIL_AI_PROVIDER_OPENAI'));

		await waitFor(() =>
			expect(mockedApi.put).toHaveBeenCalledWith('/email/settings/provider', { provider: 'openai' })
		);
	});

	it('toggling account sync issues PUT /email/accounts/:id/sync-enabled', async () => {
		renderSection();
		await screen.findByText('owner@gmail.com');

		fireEvent.click(screen.getByLabelText('SETTINGS_EMAIL_SYNC_ENABLED'));

		await waitFor(() =>
			expect(mockedApi.put).toHaveBeenCalledWith('/email/accounts/1/sync-enabled', { sync_enabled: false })
		);
	});

	it('removing an account issues DELETE /email/accounts/:id', async () => {
		renderSection();
		await screen.findByText('owner@gmail.com');

		fireEvent.click(screen.getByText('SETTINGS_EMAIL_REMOVE'));

		await waitFor(() => expect(mockedApi.delete).toHaveBeenCalledWith('/email/accounts/1'));
	});

	it('without the encryption key explains the disabled integration and never calls the 503 routes', async () => {
		mockedApi.get.mockImplementation((url: string) =>
			url === '/email/status'
				? Promise.resolve({ data: { ...allConfiguredStatus, encryption_key_configured: false } })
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
				return Promise.resolve({ data: { ...allConfiguredStatus, google_configured: false } });
			if (url === '/email/accounts') return Promise.resolve({ data: accounts });
			if (url === '/email/settings/provider') return Promise.resolve({ data: { provider: 'ollama' } });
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
			if (url === '/email/settings/provider') return Promise.resolve({ data: { provider: 'ollama' } });
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		renderSection();

		expect(await screen.findByText('servidor fora do ar')).toBeInTheDocument();
		fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_SECTION_RETRY' }));

		expect(await screen.findByText('owner@gmail.com')).toBeInTheDocument();
		expect(statusCalls).toBe(2);
	});
});
