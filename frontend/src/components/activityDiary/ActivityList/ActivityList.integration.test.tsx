import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import ActivityDiaryProvider from '@/components/providers/activityDiaryProvider';
import ActivityList from './ActivityList';
import { apiBase } from '@/service';
import { buildServerPage } from '@/shared/test/buildServerPage';

jest.mock('@/service', () => ({
	apiBase: { get: jest.fn(), post: jest.fn(), delete: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({
		t: (key: string, variables?: Record<string, unknown>) =>
			variables ? `${key}:${JSON.stringify(variables)}` : key,
	}),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; post: jest.Mock; delete: jest.Mock };

const activity = {
	id: 5,
	name: 'Treino',
	description: 'Corrida',
	start_time: '2026-06-01T10:00:00Z',
	end_time: { HasValue: true, Value: '2026-06-01T11:00:00Z' },
	ended_at: '2026-06-01T11:00:00Z',
	duration: 3600,
};

const runningActivity = {
	id: 7,
	name: 'Leitura',
	description: '',
	start_time: '2026-06-01T12:00:00Z',
	end_time: { HasValue: false, Value: '' },
	ended_at: null,
	duration: 0,
};

const dayEntries = [runningActivity, activity];

const renderList = () => {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={client}>
			<SnackbarProvider>
				<ActivityDiaryProvider>
					<ActivityList />
				</ActivityDiaryProvider>
			</SnackbarProvider>
		</QueryClientProvider>
	);
};

describe('components/activityDiary/ActivityList (seam)', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/diary/summary') return Promise.resolve({ data: { total: 1, longest: null } });
			return Promise.resolve({
				data: { items: [activity], pagination: { has_next: false } },
			});
		});
		mockedApi.post.mockResolvedValue({ data: { ...activity, id: 6 } });
	});

	it('clicking copy issues POST /diary/copy with the entry id', async () => {
		renderList();
		await screen.findByText('Treino');

		fireEvent.click(screen.getByRole('button', { name: 'ACTIVITY_REPEAT' }));

		await waitFor(() => expect(mockedApi.post).toHaveBeenCalledWith('/diary/copy', { id: 5 }));
	});

	describe('day entries', () => {
		const mockDayEntries = () => {
			mockedApi.get.mockImplementation((url: string) => {
				if (url === '/diary/summary') return Promise.resolve({ data: { total: 2, longest: null } });
				return Promise.resolve({
					data: { items: dayEntries, pagination: { has_next: false } },
				});
			});
		};

		const findRowByName = async (name: string) => (await screen.findByText(name)).closest('tr')!;

		it('shows IN_PROGRESS only for the running entry and highlights its row', async () => {
			mockDayEntries();
			renderList();

			const runningRow = await findRowByName('Leitura');
			const finishedRow = await findRowByName('Treino');

			expect(within(runningRow).getByText('IN_PROGRESS')).toBeInTheDocument();
			expect(within(finishedRow).queryByText('IN_PROGRESS')).not.toBeInTheDocument();
			expect(runningRow.className).not.toBe(finishedRow.className);
		});

		it('opens the confirmation and does not call the API when cancelled', async () => {
			mockDayEntries();
			renderList();
			const runningRow = await findRowByName('Leitura');

			fireEvent.click(within(runningRow).getByRole('button', { name: 'ACTIVITY_DELETE' }));
			expect(
				await screen.findByText('ACTIVITY_DELETE_CONFIRM_MESSAGE:{"name":"Leitura"}')
			).toBeInTheDocument();
			fireEvent.click(screen.getByRole('button', { name: 'ACTION_CANCEL' }));

			await waitFor(() =>
				expect(
					screen.queryByText('ACTIVITY_DELETE_CONFIRM_MESSAGE:{"name":"Leitura"}')
				).not.toBeInTheDocument()
			);
			expect(mockedApi.delete).not.toHaveBeenCalled();
			expect(screen.getByText('Leitura')).toBeInTheDocument();
		});

		it('removes the entry right away and calls DELETE /diary/7 once when confirmed', async () => {
			mockDayEntries();
			mockedApi.delete.mockReturnValue(new Promise(() => undefined));
			renderList();
			const runningRow = await findRowByName('Leitura');

			fireEvent.click(within(runningRow).getByRole('button', { name: 'ACTIVITY_DELETE' }));
			const dialog = await screen.findByRole('dialog');
			fireEvent.click(within(dialog).getByRole('button', { name: 'ACTIVITY_DELETE' }));

			await waitFor(() => expect(screen.queryByText('Leitura')).not.toBeInTheDocument());
			expect(screen.getByText('Treino')).toBeInTheDocument();
			expect(mockedApi.delete).toHaveBeenCalledTimes(1);
			expect(mockedApi.delete).toHaveBeenCalledWith('/diary/7');
		});

		it('restores the entry and shows the server message when the deletion fails', async () => {
			mockDayEntries();
			mockedApi.delete.mockRejectedValue({
				response: { data: { error: 'Entrada de diário não encontrada' } },
			});
			renderList();
			const runningRow = await findRowByName('Leitura');

			fireEvent.click(within(runningRow).getByRole('button', { name: 'ACTIVITY_DELETE' }));
			const dialog = await screen.findByRole('dialog');
			fireEvent.click(within(dialog).getByRole('button', { name: 'ACTIVITY_DELETE' }));

			expect(await screen.findByText('Entrada de diário não encontrada')).toBeInTheDocument();
			expect(await screen.findByText('Leitura')).toBeInTheDocument();
		});
	});

	describe('page failures', () => {
		const firstPageActivity = { ...activity, id: 1, name: 'Primeira' };
		const secondPageActivity = { ...activity, id: 2, name: 'Segunda' };
		const diaryPageSize = 20;

		const summaryResponse = { data: { total: 1, longest: null } };

		it('keeps first page entries when page 2 fails and retries only page 2', async () => {
			let secondPageAttempts = 0;
			mockedApi.get.mockImplementation((url: string, config?: { params?: { page: number } }) => {
				if (url === '/diary/summary') return Promise.resolve(summaryResponse);
				if (config?.params?.page === 2) {
					secondPageAttempts += 1;
					if (secondPageAttempts === 1) return Promise.reject(new Error('page 2 down'));
					return Promise.resolve({
						data: buildServerPage([secondPageActivity], {
							page: 2,
							pageSize: diaryPageSize,
							hasNext: false,
						}),
					});
				}
				return Promise.resolve({
					data: buildServerPage([firstPageActivity], {
						page: 1,
						pageSize: diaryPageSize,
						hasNext: true,
					}),
				});
			});

			renderList();
			await screen.findByText('Primeira');
			fireEvent.click(await screen.findByRole('button', { name: 'LOAD_MORE' }));

			await screen.findByText('ACTIVITY_DIARY_LOAD_ERROR');
			expect(screen.getByText('Primeira')).toBeInTheDocument();

			mockedApi.get.mockClear();
			fireEvent.click(screen.getByRole('button', { name: 'TRY_AGAIN' }));

			await screen.findByText('Segunda');
			expect(screen.getByText('Primeira')).toBeInTheDocument();
			const requestedPages = mockedApi.get.mock.calls
				.filter(([url]: [string]) => url === '/diary/')
				.map(([, config]: [string, { params: { page: number } }]) => config.params.page);
			expect(requestedPages).toEqual([2]);
		});

		it('shows the error state, not the empty one, when the server is down from the start', async () => {
			mockedApi.get.mockImplementation((url: string) => {
				if (url === '/diary/summary') return Promise.resolve(summaryResponse);
				return Promise.reject(new Error('server down'));
			});

			renderList();

			await screen.findByText('ACTIVITY_DIARY_LOAD_ERROR');
			expect(screen.queryByText('NO_ACTIVITIES')).not.toBeInTheDocument();
		});
	});
});
