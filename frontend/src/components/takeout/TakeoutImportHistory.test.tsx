import { fireEvent, render, screen, waitFor } from '@testing-library/react';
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
		t: (key: string, variables?: Record<string, unknown>) =>
			variables?.count !== undefined ? `${key} ${variables.count}` : key,
	}),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock };

const buildImport = (id: number, overrides: Record<string, unknown> = {}) => ({
	id,
	job_id: id,
	file_name: `takeout-${id}.zip`,
	size: 100,
	state: 'completed',
	total_entries: 10,
	processed_entries: 10,
	imported: 4,
	already_existing: 3,
	ignored: 2,
	failed_entries: 1,
	error: '',
	created_at: '2026-11-25T10:00:00Z',
	ended_at: '2026-11-25T10:05:00Z',
	...overrides,
});

const page = (items: unknown[], hasNext: boolean, pageNumber = 1) => ({
	items,
	pagination: { page: pageNumber, page_size: 50, has_next: hasNext, has_prev: pageNumber > 1 },
});

const renderHistory = () =>
	render(
		<QueryClientProvider
			client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
		>
			<MemoryRouter>
				<TakeoutImportHistory />
			</MemoryRouter>
		</QueryClientProvider>
	);

const triggerSentinel = () => {
	const observers = (window.IntersectionObserver as unknown as { instances: Array<() => void> })
		.instances;
	observers.forEach((trigger) => trigger());
};

describe('TakeoutImportHistory', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		const instances: Array<() => void> = [];
		window.IntersectionObserver = class {
			static instances = instances;
			constructor(private readonly onIntersect: IntersectionObserverCallback) {
				instances.push(() =>
					this.onIntersect(
						[{ isIntersecting: true } as IntersectionObserverEntry],
						this as unknown as IntersectionObserver
					)
				);
			}
			observe() {}
			unobserve() {}
			disconnect() {}
			takeRecords() {
				return [];
			}
		} as unknown as typeof IntersectionObserver;
	});

	it('renders the first page with file names and the summary counts', async () => {
		mockedApi.get.mockResolvedValue({ data: page([buildImport(1), buildImport(2)], false) });

		renderHistory();

		expect(await screen.findByText('takeout-1.zip')).toBeInTheDocument();
		expect(screen.getByText('takeout-2.zip')).toBeInTheDocument();
		expect(screen.getAllByText('TAKEOUT_SUMMARY_IMPORTED 4')).toHaveLength(2);
		expect(screen.getByText('TAKEOUT_HISTORY_TOTAL 2')).toBeInTheDocument();
		expect(mockedApi.get).toHaveBeenCalledWith('/takeout/imports', {
			params: { page: 1, page_size: 50 },
		});
	});

	it('links the job detail of each import and omits it when there is no job', async () => {
		mockedApi.get.mockResolvedValue({
			data: page([buildImport(1), buildImport(2, { job_id: null })], false),
		});

		renderHistory();

		await screen.findByText('takeout-1.zip');
		const links = screen.getAllByRole('link', { name: 'JOBS_VIEW_TASK' });
		expect(links).toHaveLength(1);
		expect(links[0]).toHaveAttribute('href', '/jobs/1');
	});

	it('shows the server error of a failed import', async () => {
		mockedApi.get.mockResolvedValue({
			data: page([buildImport(1, { state: 'failed', error: 'zip corrompido' })], false),
		});

		renderHistory();

		expect(await screen.findByText('zip corrompido')).toBeInTheDocument();
		expect(screen.getByText('TAKEOUT_HISTORY_STATE_FAILED')).toBeInTheDocument();
	});

	it('requests the next page with page_size 50 and appends without duplicates', async () => {
		mockedApi.get
			.mockResolvedValueOnce({ data: page([buildImport(1), buildImport(2)], true) })
			.mockResolvedValueOnce({ data: page([buildImport(2), buildImport(3)], false, 2) });

		renderHistory();
		await screen.findByText('takeout-1.zip');
		triggerSentinel();

		expect(await screen.findByText('takeout-3.zip')).toBeInTheDocument();
		expect(screen.getAllByText('takeout-2.zip')).toHaveLength(1);
		expect(mockedApi.get).toHaveBeenLastCalledWith('/takeout/imports', {
			params: { page: 2, page_size: 50 },
		});
	});

	it('shows the error state, not the empty state, when the first page fails', async () => {
		mockedApi.get.mockRejectedValue(new Error('boom'));

		renderHistory();

		expect(await screen.findByText('TAKEOUT_HISTORY_LOAD_ERROR')).toBeInTheDocument();
		expect(screen.queryByText('TAKEOUT_HISTORY_EMPTY_TITLE')).not.toBeInTheDocument();
	});

	it('keeps the items and offers retry when the next page fails', async () => {
		mockedApi.get
			.mockResolvedValueOnce({ data: page([buildImport(1)], true) })
			.mockRejectedValueOnce(new Error('boom'));

		renderHistory();
		await screen.findByText('takeout-1.zip');
		triggerSentinel();

		expect(await screen.findByText('TAKEOUT_HISTORY_LOAD_ERROR')).toBeInTheDocument();
		expect(screen.getByText('takeout-1.zip')).toBeInTheDocument();

		mockedApi.get.mockResolvedValueOnce({ data: page([buildImport(2)], false, 2) });
		fireEvent.click(screen.getByRole('button'));

		await waitFor(() => expect(screen.getByText('takeout-2.zip')).toBeInTheDocument());
	});

	it('shows the empty state for an empty list', async () => {
		mockedApi.get.mockResolvedValue({ data: page([], false) });

		renderHistory();

		expect(await screen.findByText('TAKEOUT_HISTORY_EMPTY_TITLE')).toBeInTheDocument();
	});

	it('treats a response without items as an error', async () => {
		mockedApi.get.mockResolvedValue({ data: {} });

		renderHistory();

		expect(await screen.findByText('TAKEOUT_HISTORY_LOAD_ERROR')).toBeInTheDocument();
		expect(screen.queryByText('TAKEOUT_HISTORY_EMPTY_TITLE')).not.toBeInTheDocument();
	});
});
