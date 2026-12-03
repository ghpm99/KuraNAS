import { act, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { apiBase } from '@/service';
import TakeoutImportHistory from './TakeoutImportHistory';

jest.mock('@/service', () => ({
	apiBase: { get: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({
		t: (key: string, variables?: Record<string, unknown>) => {
			if (variables?.processed !== undefined) {
				return `${key} ${variables.processed}/${variables.total}`;
			}
			return variables?.count !== undefined ? `${key} ${variables.count}` : key;
		},
	}),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock };

const buildImport = (id: number, state: string, processedEntries: number) => ({
	id,
	job_id: id,
	file_name: `takeout-${id}.zip`,
	size: 100,
	state,
	total_entries: 10,
	processed_entries: processedEntries,
	imported: state === 'completed' ? 4 : 0,
	already_existing: 0,
	ignored: 0,
	failed_entries: 0,
	error: '',
	created_at: '2026-11-25T10:00:00Z',
	ended_at: null,
});

const historyPage = (items: unknown[]) => ({
	items,
	pagination: { page: 1, page_size: 50, has_next: false, has_prev: false },
});

const callsTo = (url: string) => mockedApi.get.mock.calls.filter(([calledUrl]) => calledUrl === url);

const renderHistory = (queuedImportIds?: ReadonlySet<number>) =>
	render(
		<QueryClientProvider
			client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
		>
			<MemoryRouter>
				<TakeoutImportHistory queuedImportIds={queuedImportIds} />
			</MemoryRouter>
		</QueryClientProvider>
	);

describe('TakeoutImportHistory in-progress rows', () => {
	beforeEach(() => {
		jest.useFakeTimers({ advanceTimers: true });
		jest.clearAllMocks();
	});

	afterEach(() => {
		jest.useRealTimers();
	});

	it('polls a running row every 2s and shows the completed row after the history refreshes', async () => {
		let historyState = 'running';
		let pollCount = 0;
		mockedApi.get.mockImplementation(async (url: string) => {
			if (url === '/takeout/imports') {
				return { data: historyPage([buildImport(5, historyState, 3)]) };
			}
			pollCount += 1;
			if (pollCount === 1) return { data: buildImport(5, 'running', 3) };
			historyState = 'completed';
			return { data: buildImport(5, 'completed', 10) };
		});

		renderHistory();

		expect(await screen.findByText('TAKEOUT_IMPORT_PROGRESS 3/10')).toBeInTheDocument();
		expect(screen.getByText('TAKEOUT_HISTORY_STATE_RUNNING')).toBeInTheDocument();

		await act(async () => {
			await jest.advanceTimersByTimeAsync(2000);
		});

		await waitFor(() =>
			expect(screen.getByText('TAKEOUT_HISTORY_STATE_COMPLETED')).toBeInTheDocument()
		);
		expect(screen.queryByText(/TAKEOUT_IMPORT_PROGRESS/)).not.toBeInTheDocument();
		expect(callsTo('/takeout/imports/5')).toHaveLength(2);
		expect(callsTo('/takeout/imports')).toHaveLength(2);
	});

	it('does not poll completed or failed rows', async () => {
		mockedApi.get.mockResolvedValue({
			data: historyPage([buildImport(1, 'completed', 10), buildImport(2, 'failed', 4)]),
		});

		renderHistory();

		expect(await screen.findByText('takeout-1.zip')).toBeInTheDocument();
		await act(async () => {
			await jest.advanceTimersByTimeAsync(6000);
		});

		expect(callsTo('/takeout/imports/1')).toHaveLength(0);
		expect(callsTo('/takeout/imports/2')).toHaveLength(0);
	});

	it('does not render progress nor poll for a running row already shown in the upload queue', async () => {
		mockedApi.get.mockImplementation(async (url: string) => {
			if (url === '/takeout/imports') {
				return {
					data: historyPage([buildImport(7, 'running', 3), buildImport(8, 'running', 5)]),
				};
			}
			return { data: buildImport(8, 'running', 5) };
		});

		renderHistory(new Set([7]));

		expect(await screen.findByText('TAKEOUT_IMPORT_PROGRESS 5/10')).toBeInTheDocument();
		expect(screen.queryByText('TAKEOUT_IMPORT_PROGRESS 3/10')).not.toBeInTheDocument();
		expect(screen.getAllByText('TAKEOUT_HISTORY_STATE_RUNNING')).toHaveLength(2);
		expect(callsTo('/takeout/imports/7')).toHaveLength(0);
		expect(callsTo('/takeout/imports/8').length).toBeGreaterThan(0);
	});
});
