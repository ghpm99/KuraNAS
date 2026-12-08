import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import AutoShutdownSettingsSection from './AutoShutdownSettingsSection';
import { apiBase } from '@/service';

// Seam test: only apiBase is mocked; the real section + useAutoShutdownSettings
// + service/autoShutdown.ts run. Save asserts PUT /auto-shutdown/settings with
// the exact payload the backend autoshutdown handler test decodes; the suggest
// button asserts the GET it triggers.
jest.mock('@/service', () => ({
	apiBase: { get: jest.fn(), put: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({ t: (key: string) => key }),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; put: jest.Mock };

const serverSettings = { enabled: true, time: '03:00', grace_period_seconds: 60 };
const serverSettingsWithNextRun = {
	...serverSettings,
	next_run_at: '2026-12-08T03:00:00-03:00',
};

const renderSection = () => {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={client}>
			<SnackbarProvider>
				<AutoShutdownSettingsSection />
			</SnackbarProvider>
		</QueryClientProvider>
	);
};

describe('components/settings/AutoShutdownSettingsSection (seam)', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/auto-shutdown/settings') return Promise.resolve({ data: serverSettings });
			if (url === '/auto-shutdown/suggested-time')
				return Promise.resolve({
					data: { available: true, time: '02:30', sample_size: 7 },
				});
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		mockedApi.put.mockResolvedValue({ data: serverSettings });
	});

	it('clicking Save issues PUT /auto-shutdown/settings with the edited payload', async () => {
		renderSection();
		const toggle = await screen.findByRole('switch');

		fireEvent.click(toggle);
		fireEvent.click(screen.getByText('SETTINGS_AUTO_SHUTDOWN_SAVE'));

		await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
		expect(mockedApi.put).toHaveBeenCalledWith('/auto-shutdown/settings', {
			enabled: false,
			time: '03:00',
			grace_period_seconds: 60,
		});
	});

	it('saving with a server next_run_at does not send it in the PUT body', async () => {
		mockedApi.get.mockImplementation((url: string) =>
			url === '/auto-shutdown/settings'
				? Promise.resolve({ data: serverSettingsWithNextRun })
				: Promise.reject(new Error(`unexpected GET ${url}`))
		);
		renderSection();
		fireEvent.click(await screen.findByRole('switch'));
		fireEvent.click(screen.getByText('SETTINGS_AUTO_SHUTDOWN_SAVE'));

		await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
		expect(mockedApi.put.mock.calls[0][1]).not.toHaveProperty('next_run_at');
	});

	it('the suggest button fetches GET /auto-shutdown/suggested-time', async () => {
		renderSection();
		await screen.findByRole('switch');

		fireEvent.click(screen.getByText('SETTINGS_AUTO_SHUTDOWN_SUGGEST_BUTTON'));

		await waitFor(() =>
			expect(mockedApi.get).toHaveBeenCalledWith('/auto-shutdown/suggested-time')
		);
	});

	it('shows the next execution returned by the server', async () => {
		mockedApi.get.mockImplementation((url: string) =>
			url === '/auto-shutdown/settings'
				? Promise.resolve({ data: serverSettingsWithNextRun })
				: Promise.reject(new Error(`unexpected GET ${url}`))
		);
		renderSection();

		expect(await screen.findByText('SETTINGS_AUTO_SHUTDOWN_NEXT_RUN')).toBeInTheDocument();
	});

	it('shows no next execution when the server omits next_run_at', async () => {
		renderSection();

		expect(
			await screen.findByText('SETTINGS_AUTO_SHUTDOWN_NEXT_RUN_NONE')
		).toBeInTheDocument();
	});

	it('shows the warning notice', async () => {
		renderSection();

		expect(
			await screen.findByText('SETTINGS_AUTO_SHUTDOWN_WARNING_NOTICE')
		).toBeInTheDocument();
	});

	it('does not issue the PUT while the grace period is outside 30 to 600', async () => {
		renderSection();
		await screen.findByRole('switch');

		fireEvent.change(screen.getByRole('spinbutton'), { target: { value: '29' } });

		expect(screen.getByText('SETTINGS_AUTO_SHUTDOWN_GRACE_INVALID')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_AUTO_SHUTDOWN_SAVE')).toBeDisabled();
		expect(mockedApi.put).not.toHaveBeenCalled();
	});

	it.each([30, 600])('issues the PUT with grace_period_seconds %i', async (seconds) => {
		renderSection();
		await screen.findByRole('switch');

		fireEvent.change(screen.getByRole('spinbutton'), { target: { value: String(seconds) } });
		fireEvent.click(screen.getByText('SETTINGS_AUTO_SHUTDOWN_SAVE'));

		await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
		expect(mockedApi.put).toHaveBeenCalledWith('/auto-shutdown/settings', {
			enabled: true,
			time: '03:00',
			grace_period_seconds: seconds,
		});
	});

	it('shows the load error without the form and recovers on retry', async () => {
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/auto-shutdown/settings') return Promise.reject(new Error('down'));
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		renderSection();

		expect(await screen.findByText('SETTINGS_AUTO_SHUTDOWN_LOAD_ERROR')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_AUTO_SHUTDOWN_SAVE')).not.toBeInTheDocument();

		mockedApi.get.mockImplementation((url: string) =>
			url === '/auto-shutdown/settings'
				? Promise.resolve({ data: serverSettings })
				: Promise.reject(new Error(`unexpected GET ${url}`))
		);
		fireEvent.click(screen.getByText('SETTINGS_SECTION_RETRY'));

		expect(await screen.findByText('SETTINGS_AUTO_SHUTDOWN_SAVE')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_AUTO_SHUTDOWN_LOAD_ERROR')).not.toBeInTheDocument();
	});
});
