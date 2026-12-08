import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import EmailSettingsSection from './EmailSettingsSection';
import { apiBase } from '@/service';

jest.mock('@/service', () => ({
	apiBase: { get: jest.fn(), post: jest.fn(), put: jest.fn(), delete: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({
		t: (key: string, variables?: { address?: string }) =>
			variables?.address ? `${key} ${variables.address}` : key,
	}),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; post: jest.Mock };

const ownerAccount = {
	id: 1,
	provider: 'google',
	address: 'owner@gmail.com',
	status: 'linked',
	sync_enabled: true,
};
const newAccount = { ...ownerAccount, id: 2, address: 'novo@gmail.com' };

const allConfiguredStatus = {
	encryption_key_configured: true,
	google_configured: true,
	microsoft_configured: true,
};

const countAccountListRequests = (): number =>
	mockedApi.get.mock.calls.filter(([url]) => url === '/email/accounts').length;

const serveAccounts = (getAccounts: () => unknown[]) => {
	mockedApi.get.mockImplementation((url: string) => {
		if (url === '/email/status') return Promise.resolve({ data: allConfiguredStatus });
		if (url === '/email/accounts') return Promise.resolve({ data: getAccounts() });
		if (url === '/email/settings/provider')
			return Promise.resolve({ data: { provider: 'ollama' } });
		return Promise.reject(new Error(`unexpected GET ${url}`));
	});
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

const startGoogleLink = async () => {
	renderSection();
	await screen.findByText('owner@gmail.com');
	fireEvent.click(screen.getByText('SETTINGS_EMAIL_ADD_GOOGLE'));
	await screen.findByText('SETTINGS_EMAIL_GOOGLE_AWAITING');
};

describe('components/settings/EmailSettingsSection (Google link)', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		serveAccounts(() => [ownerAccount]);
		mockedApi.post.mockResolvedValue({
			data: { auth_url: 'https://accounts.google.com/o/oauth2' },
		});
		jest.spyOn(window, 'open').mockReturnValue(null);
	});

	afterEach(() => {
		jest.useRealTimers();
	});

	it.each([
		['SETTINGS_EMAIL_GUIDE_GOOGLE_TITLE', 'SETTINGS_EMAIL_GUIDE_GOOGLE_STEP_'],
		['SETTINGS_EMAIL_GUIDE_MICROSOFT_TITLE', 'SETTINGS_EMAIL_GUIDE_MICROSOFT_STEP_'],
	])('guide %s opens and closes showing its steps', async (titleKey, stepKeyPrefix) => {
		renderSection();
		await screen.findByText('owner@gmail.com');
		const guideToggle = screen.getByRole('button', { name: titleKey });

		expect(guideToggle).toHaveAttribute('aria-expanded', 'false');
		expect(screen.queryByText(`${stepKeyPrefix}1`)).not.toBeInTheDocument();

		fireEvent.click(guideToggle);
		expect(guideToggle).toHaveAttribute('aria-expanded', 'true');
		[1, 2, 3, 4].forEach((step) =>
			expect(screen.getByText(`${stepKeyPrefix}${step}`)).toBeInTheDocument()
		);

		fireEvent.click(guideToggle);
		expect(screen.queryByText(`${stepKeyPrefix}1`)).not.toBeInTheDocument();
	});

	it('does not show the waiting indication before linking', async () => {
		renderSection();
		await screen.findByText('owner@gmail.com');

		expect(screen.queryByText('SETTINGS_EMAIL_GOOGLE_AWAITING')).not.toBeInTheDocument();
	});

	it('refetches the account list when the window regains focus while waiting', async () => {
		await startGoogleLink();
		const requestsBeforeFocus = countAccountListRequests();

		act(() => {
			window.dispatchEvent(new Event('focus'));
		});

		await waitFor(() =>
			expect(countAccountListRequests()).toBeGreaterThan(requestsBeforeFocus)
		);
	});

	it('refetches the account list on visibilitychange while waiting', async () => {
		await startGoogleLink();
		const requestsBeforeVisibility = countAccountListRequests();

		act(() => {
			document.dispatchEvent(new Event('visibilitychange'));
		});

		await waitFor(() =>
			expect(countAccountListRequests()).toBeGreaterThan(requestsBeforeVisibility)
		);
	});

	it('announces the new account address and leaves the waiting state', async () => {
		await startGoogleLink();
		serveAccounts(() => [ownerAccount, newAccount]);

		act(() => {
			window.dispatchEvent(new Event('focus'));
		});

		expect(
			await screen.findByText('EMAIL_GOOGLE_LINK_SUCCESS novo@gmail.com')
		).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_EMAIL_GOOGLE_AWAITING')).not.toBeInTheDocument();
	});

	it('announces a relinked account that was waiting for relink', async () => {
		const accountWaitingForRelink = {
			...ownerAccount,
			id: 3,
			address: 'expirada@gmail.com',
			status: 'reauth_required',
		};
		serveAccounts(() => [ownerAccount, accountWaitingForRelink]);
		renderSection();
		await screen.findByText('expirada@gmail.com');
		fireEvent.click(screen.getByText('SETTINGS_EMAIL_ADD_GOOGLE'));
		await screen.findByText('SETTINGS_EMAIL_GOOGLE_AWAITING');
		serveAccounts(() => [ownerAccount, { ...accountWaitingForRelink, status: 'linked' }]);

		act(() => {
			window.dispatchEvent(new Event('focus'));
		});

		expect(
			await screen.findByText('EMAIL_GOOGLE_LINK_SUCCESS expirada@gmail.com')
		).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_EMAIL_GOOGLE_AWAITING')).not.toBeInTheDocument();
	});

	it('keeps waiting while the refetched list has no new account', async () => {
		await startGoogleLink();
		const requestsBeforeFocus = countAccountListRequests();

		act(() => {
			window.dispatchEvent(new Event('focus'));
		});
		await waitFor(() =>
			expect(countAccountListRequests()).toBeGreaterThan(requestsBeforeFocus)
		);

		expect(screen.getByText('SETTINGS_EMAIL_GOOGLE_AWAITING')).toBeInTheDocument();
	});

	it('stops waiting and no longer refetches on focus after "Stop waiting"', async () => {
		await startGoogleLink();

		fireEvent.click(
			screen.getByRole('button', { name: 'SETTINGS_EMAIL_GOOGLE_STOP_AWAITING' })
		);
		expect(screen.queryByText('SETTINGS_EMAIL_GOOGLE_AWAITING')).not.toBeInTheDocument();
		const requestsAfterStop = countAccountListRequests();

		act(() => {
			window.dispatchEvent(new Event('focus'));
			document.dispatchEvent(new Event('visibilitychange'));
		});
		await act(async () => undefined);

		expect(countAccountListRequests()).toBe(requestsAfterStop);
	});

	it('stops waiting after 10 minutes', async () => {
		jest.useFakeTimers();
		await startGoogleLink();

		act(() => {
			jest.advanceTimersByTime(10 * 60 * 1000);
		});

		expect(screen.queryByText('SETTINGS_EMAIL_GOOGLE_AWAITING')).not.toBeInTheDocument();
	});

	it('removes the listeners and stops refetching when unmounted while waiting', async () => {
		const consoleError = jest.spyOn(console, 'error').mockImplementation(() => undefined);
		const { unmount } = renderSection();
		await screen.findByText('owner@gmail.com');
		fireEvent.click(screen.getByText('SETTINGS_EMAIL_ADD_GOOGLE'));
		await screen.findByText('SETTINGS_EMAIL_GOOGLE_AWAITING');
		const requestsBeforeUnmount = countAccountListRequests();

		unmount();
		act(() => {
			window.dispatchEvent(new Event('focus'));
			document.dispatchEvent(new Event('visibilitychange'));
		});

		expect(countAccountListRequests()).toBe(requestsBeforeUnmount);
		expect(consoleError).not.toHaveBeenCalled();
		consoleError.mockRestore();
	});
});
