import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ActivityDiaryProvider from '@/components/providers/activityDiaryProvider';
import ActivityDiaryForm from './ActivityDiaryForm';
import { apiBase } from '@/service';

jest.mock('@/service', () => ({
	apiBase: { get: jest.fn(), post: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({ t: (key: string) => key }),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; post: jest.Mock };

const renderForm = () => {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={client}>
			<ActivityDiaryProvider>
				<ActivityDiaryForm />
			</ActivityDiaryProvider>
		</QueryClientProvider>
	);
};

describe('components/activityDiary/ActivityDiaryForm (seam)', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/diary/summary') return Promise.resolve({ data: { total: 0, longest: null } });
			return Promise.resolve({ data: { items: [], pagination: { has_next: false } } });
		});
		mockedApi.post.mockResolvedValue({ data: { ID: 1, name: 'Treino', description: 'Corrida' } });
	});

	it('submitting the form issues POST /diary/ with the typed name and description', async () => {
		renderForm();

		fireEvent.change(screen.getByPlaceholderText('ACTIVITY_NAME_PLACEHOLDER'), {
			target: { value: '  Treino de força  ' },
		});
		fireEvent.change(screen.getByPlaceholderText('ACTIVITY_DESCRIPTION_PLACEHOLDER'), {
			target: { value: 'Corrida' },
		});
		fireEvent.click(screen.getByText('ADD_ACTIVITY'));

		await waitFor(() =>
			expect(mockedApi.post).toHaveBeenCalledWith('/diary/', { name: 'Treino de força', description: 'Corrida' })
		);
	});

	it('suggests the recent names matching what is typed and submits the chosen one', async () => {
		mockedApi.get.mockImplementation((url: string, requestConfig?: { params?: { q?: string } }) => {
			if (url === '/diary/names') {
				const searchedName = requestConfig?.params?.q ?? '';
				return Promise.resolve({ data: { names: searchedName === 'est' ? ['Estudo', 'Estatística'] : [] } });
			}
			if (url === '/diary/summary') return Promise.resolve({ data: { activities: [] } });
			return Promise.resolve({ data: { items: [], pagination: { has_next: false } } });
		});
		renderForm();
		const nameInput = screen.getByPlaceholderText('ACTIVITY_NAME_PLACEHOLDER');

		fireEvent.focus(nameInput);
		fireEvent.change(nameInput, { target: { value: 'est' } });

		await waitFor(() =>
			expect(mockedApi.get).toHaveBeenCalledWith('/diary/names', { params: { q: 'est' } })
		);
		fireEvent.click(await screen.findByRole('option', { name: 'Estudo' }));
		expect(nameInput).toHaveValue('Estudo');

		await act(async () => {
			fireEvent.click(screen.getByText('ADD_ACTIVITY'));
		});
		await waitFor(() =>
			expect(mockedApi.post).toHaveBeenCalledWith('/diary/', { name: 'Estudo', description: '' })
		);
	});

	it('keeps the form usable when the names request fails', async () => {
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/diary/names') return Promise.reject(new Error('offline'));
			if (url === '/diary/summary') return Promise.resolve({ data: { activities: [] } });
			return Promise.resolve({ data: { items: [], pagination: { has_next: false } } });
		});
		renderForm();
		const nameInput = screen.getByPlaceholderText('ACTIVITY_NAME_PLACEHOLDER');

		fireEvent.change(nameInput, { target: { value: 'Treino' } });
		fireEvent.click(screen.getByText('ADD_ACTIVITY'));

		await waitFor(() =>
			expect(mockedApi.post).toHaveBeenCalledWith('/diary/', { name: 'Treino', description: '' })
		);
	});
});
