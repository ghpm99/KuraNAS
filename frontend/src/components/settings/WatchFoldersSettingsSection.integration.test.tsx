import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { apiBase } from '@/service';
import WatchFoldersSettingsSection from './WatchFoldersSettingsSection';

jest.mock('@/service', () => ({
	apiBase: { get: jest.fn(), post: jest.fn(), put: jest.fn(), delete: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({
		t: (key: string, options?: Record<string, string>) =>
			options === undefined ? key : `${key} ${JSON.stringify(options)}`,
	}),
}));

jest.mock('./TestPathAction', () => ({
	__esModule: true,
	default: ({ kind }: { kind: string }) => <span>{`test-path-${kind}`}</span>,
}));

const mockedApi = apiBase as unknown as {
	get: jest.Mock;
	post: jest.Mock;
	put: jest.Mock;
	delete: jest.Mock;
};

const watchFolders = [
	{
		id: 1,
		path: '/mnt/entrada',
		label: 'Entrada',
		enabled: true,
		situation: 'active',
		last_scan_at: '2026-12-01T10:00:00Z',
		imported_count: 5,
	},
	{ id: 2, path: '/mnt/pausada', enabled: false, situation: 'paused', imported_count: 0 },
	{ id: 3, path: '/mnt/sumiu', enabled: true, situation: 'unavailable', imported_count: 2 },
];

const renderSection = () => {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={client}>
			<SnackbarProvider>
				<WatchFoldersSettingsSection />
			</SnackbarProvider>
		</QueryClientProvider>
	);
};

describe('components/settings/WatchFoldersSettingsSection (seam)', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedApi.get.mockResolvedValue({ data: watchFolders });
		mockedApi.post.mockResolvedValue({ data: watchFolders[0] });
		mockedApi.put.mockResolvedValue({ data: watchFolders[0] });
		mockedApi.delete.mockResolvedValue({ data: undefined });
	});

	it('renders each situation, the last check and the never-scanned fallback', async () => {
		renderSection();

		expect(await screen.findByText('Entrada')).toBeInTheDocument();
		expect(screen.getByText('/mnt/entrada')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_WATCH_FOLDERS_SITUATION_ACTIVE')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_WATCH_FOLDERS_SITUATION_PAUSED')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_WATCH_FOLDERS_SITUATION_UNAVAILABLE')).toBeInTheDocument();
		expect(screen.getAllByText(/SETTINGS_WATCH_FOLDERS_LAST_SCAN/)).toHaveLength(1);
		expect(screen.getAllByText(/SETTINGS_WATCH_FOLDERS_NEVER_SCANNED/)).toHaveLength(2);
		expect(screen.getByText(/SETTINGS_WATCH_FOLDERS_IMPORTED \{"count":"5"\}/)).toBeInTheDocument();
		expect(screen.getByText('test-path-watch_folder')).toBeInTheDocument();
	});

	it('pauses an active folder with PUT enabled false', async () => {
		renderSection();
		await screen.findByText('Entrada');

		fireEvent.click(screen.getAllByText('SETTINGS_WATCH_FOLDERS_PAUSE')[0]!);

		await waitFor(() => expect(mockedApi.put).toHaveBeenCalledWith('/watch-folders/1', { enabled: false }));
		await waitFor(() => expect(mockedApi.get).toHaveBeenCalledTimes(2));
	});

	it('resumes a paused folder with PUT enabled true', async () => {
		renderSection();
		await screen.findByText('Entrada');

		fireEvent.click(screen.getByText('SETTINGS_WATCH_FOLDERS_RESUME'));

		await waitFor(() => expect(mockedApi.put).toHaveBeenCalledWith('/watch-folders/2', { enabled: true }));
	});

	it('shows a snackbar message when pausing fails', async () => {
		mockedApi.put.mockRejectedValue({ response: { data: { error: 'falhou ao pausar' } } });
		renderSection();
		await screen.findByText('Entrada');

		fireEvent.click(screen.getAllByText('SETTINGS_WATCH_FOLDERS_PAUSE')[0]!);

		expect(await screen.findByText('falhou ao pausar')).toBeInTheDocument();
	});

	it('locks only the row being mutated while the request is in flight', async () => {
		let finishRequest: (value: unknown) => void = () => undefined;
		mockedApi.put.mockReturnValue(new Promise((resolve) => (finishRequest = resolve)));
		renderSection();
		await screen.findByText('Entrada');

		fireEvent.click(screen.getAllByText('SETTINGS_WATCH_FOLDERS_PAUSE')[0]!);

		await waitFor(() =>
			expect(screen.getAllByText('SETTINGS_WATCH_FOLDERS_PAUSE')[0]!.closest('button')).toBeDisabled()
		);
		expect(screen.getByText('SETTINGS_WATCH_FOLDERS_RESUME').closest('button')).toBeEnabled();

		finishRequest({ data: watchFolders[0] });
		await waitFor(() =>
			expect(screen.getAllByText('SETTINGS_WATCH_FOLDERS_PAUSE')[0]!.closest('button')).toBeEnabled()
		);
	});

	it('removes a folder only after confirming and can cancel', async () => {
		renderSection();
		await screen.findByText('Entrada');

		fireEvent.click(screen.getAllByText('SETTINGS_WATCH_FOLDERS_REMOVE')[0]!);
		const dialog = await screen.findByRole('dialog');
		expect(within(dialog).getByText(/SETTINGS_WATCH_FOLDERS_REMOVE_MESSAGE.*Entrada/)).toBeInTheDocument();
		fireEvent.click(within(dialog).getByText('ACTION_CANCEL'));
		await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
		expect(mockedApi.delete).not.toHaveBeenCalled();

		fireEvent.click(screen.getAllByText('SETTINGS_WATCH_FOLDERS_REMOVE')[0]!);
		const reopened = await screen.findByRole('dialog');
		fireEvent.click(within(reopened).getByText('SETTINGS_WATCH_FOLDERS_REMOVE'));

		await waitFor(() => expect(mockedApi.delete).toHaveBeenCalledWith('/watch-folders/1'));
	});

	it('shows a snackbar message when removal fails', async () => {
		mockedApi.delete.mockRejectedValue(new Error('rede'));
		renderSection();
		await screen.findByText('Entrada');

		fireEvent.click(screen.getAllByText('SETTINGS_WATCH_FOLDERS_REMOVE')[0]!);
		const dialog = await screen.findByRole('dialog');
		fireEvent.click(within(dialog).getByText('SETTINGS_WATCH_FOLDERS_REMOVE'));

		expect(await screen.findByText('SETTINGS_WATCH_FOLDERS_SAVE_ERROR')).toBeInTheDocument();
	});

	it('adds a folder with the trimmed path only and clears the field', async () => {
		renderSection();
		await screen.findByText('Entrada');
		const pathField = screen.getByRole('textbox');

		fireEvent.change(pathField, { target: { value: '  /mnt/nova  ' } });
		fireEvent.click(screen.getByText('SETTINGS_WATCH_FOLDERS_ADD'));

		await waitFor(() =>
			expect(mockedApi.post).toHaveBeenCalledWith('/watch-folders', { path: '/mnt/nova' })
		);
		await waitFor(() => expect(pathField).toHaveValue(''));
	});

	it('keeps the add button disabled for a blank path', async () => {
		renderSection();
		await screen.findByText('Entrada');

		fireEvent.change(screen.getByRole('textbox'), { target: { value: '   ' } });

		expect(screen.getByText('SETTINGS_WATCH_FOLDERS_ADD').closest('button')).toBeDisabled();
	});

	it('shows the server rejection at the path field and clears it when typing', async () => {
		mockedApi.post.mockRejectedValue({ response: { data: { error: 'pasta já monitorada' } } });
		renderSection();
		await screen.findByText('Entrada');
		const pathField = screen.getByRole('textbox');

		fireEvent.change(pathField, { target: { value: '/mnt/entrada' } });
		fireEvent.click(screen.getByText('SETTINGS_WATCH_FOLDERS_ADD'));

		expect(await screen.findByText('pasta já monitorada')).toBeInTheDocument();
		expect(pathField).toHaveValue('/mnt/entrada');

		fireEvent.change(pathField, { target: { value: '/mnt/outra' } });
		expect(screen.queryByText('pasta já monitorada')).not.toBeInTheDocument();
	});

	it('falls back to a generic message when the add error has no server text', async () => {
		mockedApi.post.mockRejectedValue(new Error('rede'));
		renderSection();
		await screen.findByText('Entrada');

		fireEvent.change(screen.getByRole('textbox'), { target: { value: '/mnt/x' } });
		fireEvent.click(screen.getByText('SETTINGS_WATCH_FOLDERS_ADD'));

		expect(await screen.findByText('SETTINGS_WATCH_FOLDERS_SAVE_ERROR')).toBeInTheDocument();
	});

	it('shows the server message on load failure and retries', async () => {
		mockedApi.get.mockRejectedValueOnce({ response: { data: { error: 'banco fora' } } });
		renderSection();

		expect(await screen.findByText('banco fora')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_WATCH_FOLDERS_EMPTY')).not.toBeInTheDocument();

		fireEvent.click(screen.getByText('TRY_AGAIN'));

		expect(await screen.findByText('Entrada')).toBeInTheDocument();
	});

	it('shows the empty state with the add form still available', async () => {
		mockedApi.get.mockResolvedValue({ data: [] });
		renderSection();

		expect(await screen.findByText('SETTINGS_WATCH_FOLDERS_EMPTY')).toBeInTheDocument();
		expect(screen.getByRole('textbox')).toBeInTheDocument();

		const addButtons = screen.getAllByText('SETTINGS_WATCH_FOLDERS_ADD');
		fireEvent.click(addButtons[addButtons.length - 1]!);
		expect(screen.getByRole('textbox')).toHaveFocus();
	});
});
