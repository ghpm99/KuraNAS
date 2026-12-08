import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import AutoShutdownSettingsSection from './AutoShutdownSettingsSection';
import { apiBase } from '@/service';
import { textInputDebounceMs } from './useSettingsAutoSave';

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

	it('toggling the switch issues one PUT with the edited payload and shows Salvo', async () => {
		renderSection();

		fireEvent.click(await screen.findByRole('switch'));

		await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
		expect(mockedApi.put).toHaveBeenCalledWith('/auto-shutdown/settings', {
			enabled: false,
			time: '03:00',
			grace_period_seconds: 60,
		});
		expect(await screen.findByText('SETTINGS_SAVE_STATUS_SAVED')).toBeInTheDocument();
	});

	it('the PUT body never carries next_run_at and the response updates the next run', async () => {
		mockedApi.get.mockImplementation((url: string) =>
			url === '/auto-shutdown/settings'
				? Promise.resolve({ data: serverSettingsWithNextRun })
				: Promise.reject(new Error(`unexpected GET ${url}`))
		);
		mockedApi.put.mockResolvedValue({
			data: { ...serverSettings, enabled: false, next_run_at: null },
		});
		renderSection();
		expect(await screen.findByText('SETTINGS_AUTO_SHUTDOWN_NEXT_RUN')).toBeInTheDocument();

		fireEvent.click(screen.getByRole('switch'));

		await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
		expect(mockedApi.put.mock.calls[0][1]).not.toHaveProperty('next_run_at');
		expect(
			await screen.findByText('SETTINGS_AUTO_SHUTDOWN_NEXT_RUN_NONE')
		).toBeInTheDocument();
	});

	it('changing the time issues a single debounced PUT', async () => {
		jest.useFakeTimers();
		try {
			renderSection();
			const timeInput = await screen.findByLabelText('SETTINGS_AUTO_SHUTDOWN_TIME_LABEL');

			fireEvent.change(timeInput, { target: { value: '04:00' } });
			fireEvent.change(timeInput, { target: { value: '04:30' } });
			expect(mockedApi.put).not.toHaveBeenCalled();

			await act(async () => {
				jest.advanceTimersByTime(textInputDebounceMs);
			});

			await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
			expect(mockedApi.put).toHaveBeenCalledWith('/auto-shutdown/settings', {
				enabled: true,
				time: '04:30',
				grace_period_seconds: 60,
			});
		} finally {
			jest.useRealTimers();
		}
	});

	it('blurring the time input saves without waiting for the debounce', async () => {
		renderSection();
		const timeInput = await screen.findByLabelText('SETTINGS_AUTO_SHUTDOWN_TIME_LABEL');

		fireEvent.change(timeInput, { target: { value: '05:15' } });
		fireEvent.blur(timeInput);

		await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
		expect(mockedApi.put.mock.calls[0][1]).toMatchObject({ time: '05:15' });
	});

	it('a refused save reverts the value and shows the backend message', async () => {
		mockedApi.put.mockRejectedValue({ response: { data: { error: 'pedido inválido' } } });
		renderSection();

		fireEvent.click(await screen.findByRole('switch'));

		expect(await screen.findByText('pedido inválido')).toBeInTheDocument();
		expect(screen.getByRole('switch')).toBeChecked();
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
		const graceInput = screen.getByRole('spinbutton');

		fireEvent.change(graceInput, { target: { value: '29' } });
		fireEvent.blur(graceInput);

		expect(screen.getByText('SETTINGS_AUTO_SHUTDOWN_GRACE_INVALID')).toBeInTheDocument();
		expect(mockedApi.put).not.toHaveBeenCalled();
	});

	it.each([30, 600])('issues the PUT with grace_period_seconds %i', async (seconds) => {
		renderSection();
		await screen.findByRole('switch');
		const graceInput = screen.getByRole('spinbutton');

		fireEvent.change(graceInput, { target: { value: String(seconds) } });
		fireEvent.blur(graceInput);

		await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
		expect(mockedApi.put).toHaveBeenCalledWith('/auto-shutdown/settings', {
			enabled: true,
			time: '03:00',
			grace_period_seconds: seconds,
		});
	});

	it('the suggestion fills the time and is saved', async () => {
		renderSection();
		await screen.findByRole('switch');

		fireEvent.click(screen.getByText('SETTINGS_AUTO_SHUTDOWN_SUGGEST_BUTTON'));

		await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
		expect(mockedApi.put).toHaveBeenCalledWith('/auto-shutdown/settings', {
			enabled: true,
			time: '02:30',
			grace_period_seconds: 60,
		});
	});

	it('shows the load error without the form and recovers on retry', async () => {
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/auto-shutdown/settings') return Promise.reject(new Error('down'));
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		renderSection();

		expect(await screen.findByText('SETTINGS_AUTO_SHUTDOWN_LOAD_ERROR')).toBeInTheDocument();
		expect(screen.queryByRole('switch')).not.toBeInTheDocument();

		mockedApi.get.mockImplementation((url: string) =>
			url === '/auto-shutdown/settings'
				? Promise.resolve({ data: serverSettings })
				: Promise.reject(new Error(`unexpected GET ${url}`))
		);
		fireEvent.click(screen.getByText('SETTINGS_SECTION_RETRY'));

		expect(await screen.findByRole('switch')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_AUTO_SHUTDOWN_LOAD_ERROR')).not.toBeInTheDocument();
	});
});
