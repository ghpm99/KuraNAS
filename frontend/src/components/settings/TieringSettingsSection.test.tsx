import { act, fireEvent, render as renderBare, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { apiBase } from '@/service';
import { formatRelativeDate } from '@/shared/utils/formatRelativeDate';
import TieringSettingsSection from './TieringSettingsSection';
import { textInputDebounceMs } from './useSettingsAutoSave';

jest.mock('./TestPathAction', () => ({
	__esModule: true,
	default: () => null,
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({
		t: (key: string, variables?: Record<string, string>) =>
			variables ? `${key} ${JSON.stringify(variables)}` : key,
	}),
}));

const serverSettings = {
	enabled: true,
	cold_dir_path: '/mnt/cold',
	min_age_days: 90,
	min_size_bytes: 1048576,
	interval_hours: 24,
};
const completedStatus = {
	enabled: true,
	has_run: true,
	status: 'completed',
	job_id: 7,
	started_at: '2026-06-12T10:00:00Z',
	ended_at: '2026-06-12T10:05:00Z',
	last_error: '',
};
const noReport = {
	has_report: false,
	outcome: '',
	started_at: null,
	ended_at: null,
	duration_ms: 0,
	copied: 0,
	versioned: 0,
	purged: 0,
	demoted: 0,
	promoted: 0,
	failures: 0,
	failed_items: [],
};
const runningStatus = { ...completedStatus, status: 'running', ended_at: null };
const secondary = { hot_files: 10, hot_bytes: 1000, cold_files: 4, cold_bytes: 400 };

type Responses = Record<string, () => unknown>;

const stubGet = (responses: Responses) =>
	jest.spyOn(apiBase, 'get').mockImplementation(async (url: string) => {
		const respond = responses[url];
		if (!respond) throw new Error(`unexpected GET ${url}`);
		return { data: respond() };
	});

const okResponses = (): Responses => ({
	'/tiering/settings': () => serverSettings,
	'/tiering/status': () => completedStatus,
	'/tiering/usage': () => secondary,
	'/tiering/last-run-report': () => noReport,
});

const failure = (message: string) => () => {
	throw { response: { data: { error: message } } };
};

const render = () =>
	renderBare(
		<QueryClientProvider client={new QueryClient()}>
			<SnackbarProvider>
				<MemoryRouter>
					<TieringSettingsSection />
				</MemoryRouter>
			</SnackbarProvider>
		</QueryClientProvider>
	);

describe('components/settings/TieringSettingsSection', () => {
	afterEach(() => {
		jest.useRealTimers();
		jest.restoreAllMocks();
	});

	it('renders without a mocked backend and never shows the form with default values', async () => {
		render();

		expect(screen.getByText('SETTINGS_TIERING_TITLE')).toBeInTheDocument();
		expect(await screen.findByText('SETTINGS_TIERING_LOAD_ERROR')).toBeInTheDocument();
		expect(screen.queryByRole('switch')).not.toBeInTheDocument();
		expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
		expect(await screen.findByText('SETTINGS_TIERING_STATUS_ERROR')).toBeInTheDocument();
	});

	it('shows the server message and retry when the settings fail, then the real form after retry', async () => {
		const responses = okResponses();
		let hasFailed = false;
		responses['/tiering/settings'] = () => {
			if (!hasFailed) {
				hasFailed = true;
				return failure('configuração indisponível')();
			}
			return serverSettings;
		};
		stubGet(responses);
		render();

		expect(await screen.findByText('configuração indisponível')).toBeInTheDocument();
		expect(screen.queryByRole('switch')).not.toBeInTheDocument();
		expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
		expect(screen.getByText(/SETTINGS_TIERING_HOT_USAGE/)).toBeInTheDocument();

		fireEvent.click(screen.getByText('TRY_AGAIN'));

		const field = await screen.findByRole('textbox');
		await waitFor(() => expect((field as HTMLInputElement).value).toBe('/mnt/cold'));
		expect(screen.getByRole('switch')).toBeChecked();
	});

	it('treats a settings payload out of format as a load error', async () => {
		stubGet({
			...okResponses(),
			'/tiering/settings': () => ({ ...serverSettings, enabled: 'yes' }),
		});
		render();

		expect(await screen.findByText('SETTINGS_TIERING_LOAD_ERROR')).toBeInTheDocument();
		expect(screen.queryByRole('switch')).not.toBeInTheDocument();
	});

	it('treats non-finite numbers in the settings as a load error', async () => {
		stubGet({
			...okResponses(),
			'/tiering/settings': () => ({ ...serverSettings, interval_hours: null }),
		});
		render();

		expect(await screen.findByText('SETTINGS_TIERING_LOAD_ERROR')).toBeInTheDocument();
	});

	it('keeps the form and shows the status error on its own when only status fails', async () => {
		stubGet({ ...okResponses(), '/tiering/status': failure('status offline') });
		render();

		expect(await screen.findByText('status offline')).toBeInTheDocument();
		expect(await screen.findByRole('switch')).toBeInTheDocument();
		expect(screen.getByText(/SETTINGS_TIERING_HOT_USAGE/)).toBeInTheDocument();
	});

	it('keeps the form and shows the usage error on its own when only usage fails', async () => {
		stubGet({ ...okResponses(), '/tiering/usage': failure('usage offline') });
		render();

		expect(await screen.findByText('usage offline')).toBeInTheDocument();
		expect(await screen.findByRole('switch')).toBeInTheDocument();
		expect(screen.getByText(/SETTINGS_TIERING_LAST_RUN/)).toBeInTheDocument();
	});

	it('uses the fallback key when the status payload is invalid', async () => {
		stubGet({ ...okResponses(), '/tiering/status': () => ({ status: 5 }) });
		render();

		expect(await screen.findByText('SETTINGS_TIERING_STATUS_ERROR')).toBeInTheDocument();
		expect(await screen.findByRole('switch')).toBeInTheDocument();
	});

	it('links the last run job and shows the last error', async () => {
		stubGet({
			...okResponses(),
			'/tiering/status': () => ({ ...completedStatus, last_error: 'falhou no meio' }),
		});
		render();

		expect(await screen.findByText('falhou no meio')).toBeInTheDocument();
		expect(screen.getByRole('link', { name: 'JOBS_VIEW_TASK' })).toHaveAttribute(
			'href',
			'/jobs/7'
		);
	});

	it('shows when the last run ended through the shared relative date formatter', async () => {
		const threeHoursAgo = new Date(Date.now() - 3 * 60 * 60 * 1000).toISOString();
		stubGet({
			...okResponses(),
			'/tiering/status': () => ({ ...completedStatus, ended_at: threeHoursAgo }),
		});
		render();

		const lastRunChip = await screen.findByText(/SETTINGS_TIERING_LAST_RUN/);
		expect(lastRunChip.textContent).toContain(` · ${formatRelativeDate(threeHoursAgo, 'en-US')}`);
	});

	it('shows the never-ran state when the status says no run happened', async () => {
		stubGet({
			...okResponses(),
			'/tiering/status': () => ({ ...completedStatus, has_run: false, job_id: null }),
		});
		render();

		expect(await screen.findByText('SETTINGS_TIERING_NEVER_RAN')).toBeInTheDocument();
		expect(screen.queryByRole('link', { name: 'JOBS_VIEW_TASK' })).not.toBeInTheDocument();
	});

	it('shows the next run only when the server schedules one', async () => {
		stubGet({
			...okResponses(),
			'/tiering/status': () => ({ ...completedStatus, next_run_at: '2026-06-13T10:00:00Z' }),
		});
		render();

		expect(await screen.findByText(/SETTINGS_RUN_REPORT_NEXT_RUN/)).toBeInTheDocument();
	});

	it.each([[null], [undefined]])('hides the next run when it is %s', async (nextRunAt) => {
		stubGet({
			...okResponses(),
			'/tiering/status': () => ({ ...completedStatus, next_run_at: nextRunAt }),
		});
		render();

		await screen.findByText(/SETTINGS_TIERING_STATUS_COMPLETED/);
		expect(screen.queryByText(/SETTINGS_RUN_REPORT_NEXT_RUN/)).not.toBeInTheDocument();
	});

	it('polls the status while running and refetches the usage once it completes', async () => {
		jest.useFakeTimers();
		let statusCalls = 0;
		const spy = stubGet({
			...okResponses(),
			'/tiering/status': () => {
				statusCalls += 1;
				return statusCalls === 1 ? runningStatus : completedStatus;
			},
		});
		render();

		await waitFor(() =>
			expect(screen.getByText(/SETTINGS_TIERING_STATUS_RUNNING/)).toBeInTheDocument()
		);
		const secondaryCallsBefore = spy.mock.calls.filter(
			([url]) => url === '/tiering/usage'
		).length;
		const reportCallsBefore = spy.mock.calls.filter(
			([url]) => url === '/tiering/last-run-report'
		).length;

		await act(async () => {
			jest.advanceTimersByTime(2000);
		});

		await waitFor(() =>
			expect(screen.getByText(/SETTINGS_TIERING_STATUS_COMPLETED/)).toBeInTheDocument()
		);
		await waitFor(() =>
			expect(spy.mock.calls.filter(([url]) => url === '/tiering/usage').length).toBe(
				secondaryCallsBefore + 1
			)
		);
		await waitFor(() =>
			expect(
				spy.mock.calls.filter(([url]) => url === '/tiering/last-run-report').length
			).toBe(reportCallsBefore + 1)
		);
	});
});

describe('components/settings/TieringSettingsSection save on change', () => {
	afterEach(() => {
		jest.useRealTimers();
		jest.restoreAllMocks();
	});

	it('saves the switch at once and shows saving then saved', async () => {
		stubGet(okResponses());
		const putSpy = jest.spyOn(apiBase, 'put').mockResolvedValue({ data: serverSettings });
		render();

		fireEvent.click(await screen.findByRole('switch'));

		await waitFor(() => expect(putSpy).toHaveBeenCalledTimes(1));
		expect(putSpy).toHaveBeenCalledWith('/tiering/settings', {
			...serverSettings,
			enabled: false,
		});
		expect(await screen.findByText('SETTINGS_SAVE_STATUS_SAVED')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_TIERING_SAVE')).not.toBeInTheDocument();
	});

	it('sends one PUT for a burst of typing after the debounce', async () => {
		stubGet(okResponses());
		const putSpy = jest.spyOn(apiBase, 'put').mockResolvedValue({ data: serverSettings });
		render();
		const coldDir = await screen.findByRole('textbox');
		await waitFor(() => expect((coldDir as HTMLInputElement).value).toBe('/mnt/cold'));
		jest.useFakeTimers();

		fireEvent.change(coldDir, { target: { value: '/mnt/f' } });
		fireEvent.change(coldDir, { target: { value: '/mnt/frio' } });
		expect(putSpy).not.toHaveBeenCalled();
		await act(async () => {
			jest.advanceTimersByTime(textInputDebounceMs);
		});

		expect(putSpy).toHaveBeenCalledTimes(1);
		expect(putSpy).toHaveBeenCalledWith('/tiering/settings', {
			...serverSettings,
			cold_dir_path: '/mnt/frio',
		});
	});

	it('does not send an out-of-range number and shows the validation message', async () => {
		stubGet(okResponses());
		const putSpy = jest.spyOn(apiBase, 'put').mockResolvedValue({ data: serverSettings });
		render();
		const minAge = await screen.findByLabelText('SETTINGS_TIERING_MIN_AGE_DAYS');

		fireEvent.change(minAge, { target: { value: '0' } });
		fireEvent.blur(minAge);

		expect(await screen.findByText(/SETTINGS_NUMBER_OUT_OF_RANGE/)).toBeInTheDocument();
		expect(putSpy).not.toHaveBeenCalled();
	});

	it('reverts the field and shows the server message at the rejected field', async () => {
		stubGet(okResponses());
		jest.spyOn(apiBase, 'put').mockRejectedValue({
			response: { data: { error: 'diretório sem permissão', field: 'cold_dir_path' } },
		});
		render();
		const coldDir = (await screen.findByRole('textbox')) as HTMLInputElement;
		await waitFor(() => expect(coldDir.value).toBe('/mnt/cold'));

		fireEvent.change(coldDir, { target: { value: '/root' } });
		fireEvent.blur(coldDir);

		expect(await screen.findByText('diretório sem permissão')).toBeInTheDocument();
		await waitFor(() => expect(coldDir.value).toBe('/mnt/cold'));
		expect(coldDir).toHaveAttribute('aria-invalid', 'true');
	});

	it('reverts the switch and shows the generic error at section level without a field', async () => {
		stubGet(okResponses());
		jest.spyOn(apiBase, 'put').mockRejectedValue(new Error('network'));
		render();

		const enabledSwitch = await screen.findByRole('switch');
		fireEvent.click(enabledSwitch);

		expect(await screen.findByText('SETTINGS_TIERING_SAVE_ERROR')).toBeInTheDocument();
		await waitFor(() => expect(enabledSwitch).toBeChecked());
	});
});
