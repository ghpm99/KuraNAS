import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import LibrarySettingsSection from './LibrarySettingsSection';
import { apiBase } from '@/service';

jest.mock('@/service', () => ({
	apiBase: { get: jest.fn(), put: jest.fn(), post: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({ t: (key: string) => key }),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; put: jest.Mock; post: jest.Mock };

const libraries = [{ category: 'images', path: '/data/Imagens' }];

const renderSection = () => {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={client}>
			<SnackbarProvider>
				<LibrarySettingsSection />
			</SnackbarProvider>
		</QueryClientProvider>
	);
};

describe('components/settings/LibrarySettingsSection (seam)', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedApi.get.mockResolvedValue({ data: libraries });
		mockedApi.put.mockResolvedValue({ data: { category: 'images', path: '/data/Fotos' } });
	});

	it('saving a category issues PUT /libraries/:category with the typed path', async () => {
		renderSection();
		await waitFor(() => expect(screen.getByDisplayValue('/data/Imagens')).toBeInTheDocument());
		const path = screen.getAllByRole('textbox')[0]!;

		fireEvent.change(path, { target: { value: '/data/Fotos' } });
		fireEvent.click(screen.getAllByText('SETTINGS_LIBRARY_SAVE')[0]!);

		await waitFor(() =>
			expect(mockedApi.put).toHaveBeenCalledWith('/libraries/images', { path: '/data/Fotos' })
		);
	});

	it('shows the server message and a retry button on load failure, with no editable rows', async () => {
		mockedApi.get.mockRejectedValueOnce({ response: { data: { error: 'servidor indisponivel' } } });
		renderSection();

		expect(await screen.findByText('servidor indisponivel')).toBeInTheDocument();
		expect(screen.queryAllByRole('textbox')).toHaveLength(0);

		fireEvent.click(screen.getByRole('button', { name: 'TRY_AGAIN' }));

		await waitFor(() => expect(screen.getByDisplayValue('/data/Imagens')).toBeInTheDocument());
		expect(mockedApi.get).toHaveBeenCalledTimes(2);
	});

	it('shows the server save error in the field and clears it on edit', async () => {
		mockedApi.put.mockRejectedValueOnce({ response: { data: { error: 'fora das raizes' } } });
		renderSection();
		await waitFor(() => expect(screen.getByDisplayValue('/data/Imagens')).toBeInTheDocument());

		fireEvent.click(screen.getAllByText('SETTINGS_LIBRARY_SAVE')[0]!);

		expect(await screen.findByText('fora das raizes')).toBeInTheDocument();

		fireEvent.change(screen.getAllByRole('textbox')[0]!, { target: { value: '/data/Outra' } });

		expect(screen.queryByText('fora das raizes')).not.toBeInTheDocument();
	});

	it('locks only the row being saved', async () => {
		mockedApi.put.mockReturnValue(new Promise(() => undefined));
		renderSection();
		await waitFor(() => expect(screen.getByDisplayValue('/data/Imagens')).toBeInTheDocument());
		fireEvent.change(screen.getAllByRole('textbox')[1]!, { target: { value: '/data/Musicas' } });

		fireEvent.click(screen.getAllByText('SETTINGS_LIBRARY_SAVE')[0]!);

		await waitFor(() => expect(screen.getAllByRole('textbox')[0]).toBeDisabled());
		expect(screen.getAllByRole('textbox')[1]).toBeEnabled();
		expect(screen.getAllByText('SETTINGS_LIBRARY_SAVE')[1]).toBeEnabled();
	});

	it('shows the success snackbar after saving', async () => {
		renderSection();
		await waitFor(() => expect(screen.getByDisplayValue('/data/Imagens')).toBeInTheDocument());

		fireEvent.click(screen.getAllByText('SETTINGS_LIBRARY_SAVE')[0]!);

		expect(await screen.findByText('SETTINGS_LIBRARY_SAVED')).toBeInTheDocument();
	});

	it.each([
		[true, 'success'],
		[false, 'warning'],
	])('tests the path with POST /libraries/:category/check (ok=%s)', async (isOk) => {
		mockedApi.post.mockResolvedValue({ data: { ok: isOk, message: 'veredito do servidor' } });
		renderSection();
		await waitFor(() => expect(screen.getByDisplayValue('/data/Imagens')).toBeInTheDocument());

		fireEvent.click(screen.getAllByText('SETTINGS_STORAGE_TEST_PATH')[0]!);

		expect(await screen.findByText('veredito do servidor')).toBeInTheDocument();
		expect(mockedApi.post).toHaveBeenCalledWith('/libraries/images/check', {
			path: '/data/Imagens',
		});
	});
});
