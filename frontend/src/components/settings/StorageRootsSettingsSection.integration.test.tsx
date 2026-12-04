import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import StorageRootsSettingsSection from './StorageRootsSettingsSection';
import { apiBase } from '@/service';

// Seam test: only apiBase is mocked; the real section + useStorageRootsSettings
// + service/storageRoots.ts run, so each command button asserts the exact HTTP
// method/endpoint/payload the backend storageroots handler test decodes.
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

// roots[0] is treated as primary (toggle/delete disabled); operate on roots[1].
const roots = [
	{ id: 1, path: '/data', label: 'Principal', enabled: true, created_at: '2026-01-01T00:00:00Z' },
	{ id: 2, path: '/mnt/midia', label: 'Mídia', enabled: true, created_at: '2026-01-01T00:00:00Z' },
];

const renderSection = () => {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={client}>
			<SnackbarProvider>
				<StorageRootsSettingsSection />
			</SnackbarProvider>
		</QueryClientProvider>
	);
};

describe('components/settings/StorageRootsSettingsSection (seam)', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedApi.get.mockImplementation(async (url: string) =>
			url === '/storage-roots' ? { data: roots } : { data: { situation: 'active' } }
		);
		mockedApi.post.mockResolvedValue({ data: roots[1] });
		mockedApi.put.mockResolvedValue({ data: roots[1] });
		mockedApi.delete.mockResolvedValue({ data: undefined });
	});

	it('adds a root via POST /storage-roots with the typed path and label', async () => {
		renderSection();
		await screen.findByText('/mnt/midia');

		const [path, label] = screen.getAllByRole('textbox');
		fireEvent.change(path!, { target: { value: '/mnt/novo' } });
		fireEvent.change(label!, { target: { value: 'Novo' } });
		fireEvent.click(screen.getByText('SETTINGS_STORAGE_ROOTS_ADD'));

		await waitFor(() =>
			expect(mockedApi.post).toHaveBeenCalledWith('/storage-roots', { path: '/mnt/novo', label: 'Novo' })
		);
	});

	it('toggles a non-primary root via PUT /storage-roots/:id', async () => {
		renderSection();
		await screen.findByText('/mnt/midia');

		const switches = screen.getAllByLabelText('SETTINGS_STORAGE_ROOTS_ENABLED');
		fireEvent.click(switches[1]!);

		await waitFor(() =>
			expect(mockedApi.put).toHaveBeenCalledWith('/storage-roots/2', { enabled: false })
		);
	});

	it('removes a non-primary root via DELETE /storage-roots/:id', async () => {
		renderSection();
		await screen.findByText('/mnt/midia');

		const removeButtons = screen.getAllByText('SETTINGS_STORAGE_ROOTS_REMOVE');
		fireEvent.click(removeButtons[1]!);
		expect(mockedApi.delete).not.toHaveBeenCalled();
		const dialog = await screen.findByRole('dialog');
		fireEvent.click(within(dialog).getByRole('button', { name: 'SETTINGS_STORAGE_ROOTS_REMOVE' }));

		await waitFor(() => expect(mockedApi.delete).toHaveBeenCalledWith('/storage-roots/2'));
	});

	describe('pending mutations lock only what they touch', () => {
		const threeRoots = [
			...roots,
			{ id: 3, path: '/mnt/backup', label: 'Backup', enabled: true, created_at: '2026-01-01T00:00:00Z' },
		];

		beforeEach(() => {
			mockedApi.get.mockImplementation(async (url: string) =>
				url === '/storage-roots' ? { data: threeRoots } : { data: { situation: 'active' } }
			);
		});

		it('keeps the rows usable and locks the add form while the POST is pending', async () => {
			mockedApi.post.mockReturnValue(new Promise(() => undefined));
			renderSection();
			await screen.findByText('/mnt/midia');

			const [path, label] = screen.getAllByRole('textbox');
			fireEvent.change(path!, { target: { value: '/mnt/novo' } });
			fireEvent.click(screen.getByText('SETTINGS_STORAGE_ROOTS_ADD'));

			await waitFor(() => expect(path).toBeDisabled());
			expect(label).toBeDisabled();
			expect(screen.getByText('SETTINGS_STORAGE_ROOTS_ADD')).toBeDisabled();
			const switches = screen.getAllByLabelText('SETTINGS_STORAGE_ROOTS_ENABLED');
			expect(switches[1]).not.toBeDisabled();
			expect(switches[2]).not.toBeDisabled();
		});

		it('locks only root 2 while its PUT is pending', async () => {
			mockedApi.put.mockReturnValue(new Promise(() => undefined));
			renderSection();
			await screen.findByText('/mnt/midia');

			fireEvent.click(screen.getAllByLabelText('SETTINGS_STORAGE_ROOTS_ENABLED')[1]!);

			const switches = screen.getAllByLabelText('SETTINGS_STORAGE_ROOTS_ENABLED');
			const removeButtons = screen.getAllByText('SETTINGS_STORAGE_ROOTS_REMOVE');
			await waitFor(() => expect(switches[1]).toBeDisabled());
			expect(removeButtons[1]).toBeDisabled();
			expect(switches[2]).not.toBeDisabled();
			expect(removeButtons[2]).not.toBeDisabled();
			screen.getAllByRole('textbox').forEach((input) => expect(input).not.toBeDisabled());
		});

		it('locks only root 2 while its DELETE is pending', async () => {
			mockedApi.delete.mockReturnValue(new Promise(() => undefined));
			renderSection();
			await screen.findByText('/mnt/midia');

			fireEvent.click(screen.getAllByText('SETTINGS_STORAGE_ROOTS_REMOVE')[1]!);
			const dialog = await screen.findByRole('dialog');
			fireEvent.click(within(dialog).getByRole('button', { name: 'SETTINGS_STORAGE_ROOTS_REMOVE' }));

			const switches = screen.getAllByLabelText('SETTINGS_STORAGE_ROOTS_ENABLED');
			await waitFor(() => expect(switches[1]).toBeDisabled());
			expect(switches[2]).not.toBeDisabled();
			screen
				.getAllByRole('textbox', { hidden: true })
				.forEach((input) => expect(input).not.toBeDisabled());
		});
	});
});
