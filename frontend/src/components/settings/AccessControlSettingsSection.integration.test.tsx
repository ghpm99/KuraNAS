import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import AccessControlSettingsSection from './AccessControlSettingsSection';
import { apiBase } from '@/service';

// Seam test: only apiBase is mocked; the real section + useAccessControlSettings
// + service/accessControl.ts run, so each command button asserts the exact HTTP
// method/endpoint/payload the backend accesscontrol handler decodes.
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

const entries = [
	{ id: 1, cidr: '192.168.1.10/32', label: 'Notebook', enabled: true, created_at: '2026-01-01T00:00:00Z' },
];

const renderSection = () => {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={client}>
			<SnackbarProvider>
				<AccessControlSettingsSection />
			</SnackbarProvider>
		</QueryClientProvider>
	);
};

describe('components/settings/AccessControlSettingsSection (seam)', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/access-control/ips') return Promise.resolve({ data: entries });
			if (url === '/access-control/client-ip') return Promise.resolve({ data: { ip: '10.0.0.5' } });
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		mockedApi.post.mockResolvedValue({ data: entries[0] });
		mockedApi.put.mockResolvedValue({ data: entries[0] });
		mockedApi.delete.mockResolvedValue({ data: undefined });
	});

	it('adds an entry via POST /access-control/ips with the typed cidr and label', async () => {
		renderSection();
		await screen.findByText('192.168.1.10/32');

		const [cidr, label] = screen.getAllByRole('textbox');
		fireEvent.change(cidr!, { target: { value: '10.0.0.0/24' } });
		fireEvent.change(label!, { target: { value: 'Rede' } });
		fireEvent.click(screen.getByText('SETTINGS_ACCESS_CONTROL_ADD'));

		await waitFor(() =>
			expect(mockedApi.post).toHaveBeenCalledWith('/access-control/ips', { cidr: '10.0.0.0/24', label: 'Rede' })
		);
	});

	it('adds the current device via POST /access-control/ips with the fetched IP', async () => {
		renderSection();
		await screen.findByText('192.168.1.10/32');

		fireEvent.click(screen.getByText('SETTINGS_ACCESS_CONTROL_ADD_CURRENT'));

		await waitFor(() =>
			expect(mockedApi.post).toHaveBeenCalledWith('/access-control/ips', { cidr: '10.0.0.5', label: '' })
		);
	});

	it('toggles an entry via PUT /access-control/ips/:id', async () => {
		renderSection();
		await screen.findByText('192.168.1.10/32');

		fireEvent.click(screen.getByLabelText('SETTINGS_ACCESS_CONTROL_ENABLED'));

		await waitFor(() =>
			expect(mockedApi.put).toHaveBeenCalledWith('/access-control/ips/1', { enabled: false })
		);
	});

	it('removes an entry via DELETE /access-control/ips/:id', async () => {
		renderSection();
		await screen.findByText('192.168.1.10/32');

		fireEvent.click(screen.getByText('SETTINGS_ACCESS_CONTROL_REMOVE'));
		expect(mockedApi.delete).not.toHaveBeenCalled();
		expect(await screen.findByText('SETTINGS_ACCESS_CONTROL_REMOVE_TITLE')).toBeInTheDocument();
		fireEvent.click(within(screen.getByRole('dialog')).getByText('SETTINGS_ACCESS_CONTROL_REMOVE'));

		await waitFor(() => expect(mockedApi.delete).toHaveBeenCalledWith('/access-control/ips/1'));
	});

	it('shows the server message with retry instead of the form or empty state when the list fails', async () => {
		const serverFailure = { response: { status: 500, data: { error: 'Falha ao salvar a lista' } } };
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/access-control/ips') return Promise.reject(serverFailure);
			return Promise.resolve({ data: { ip: '10.0.0.5' } });
		});
		renderSection();

		expect(await screen.findByText('Falha ao salvar a lista')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_ACCESS_CONTROL_ADD')).not.toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_ACCESS_CONTROL_EMPTY')).not.toBeInTheDocument();

		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/access-control/ips') return Promise.resolve({ data: entries });
			return Promise.resolve({ data: { ip: '10.0.0.5' } });
		});
		fireEvent.click(screen.getByText('TRY_AGAIN'));

		expect(await screen.findByText('192.168.1.10/32')).toBeInTheDocument();
	});

	it('keeps the list usable and offers retry when the client IP lookup fails', async () => {
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/access-control/ips') return Promise.resolve({ data: entries });
			return Promise.reject({ response: { status: 500, data: { error: 'IP indisponível' } } });
		});
		renderSection();

		expect(await screen.findByText('IP indisponível')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_CLIENT_IP_LOAD_ERROR')).toBeInTheDocument();
		expect(screen.getByText('192.168.1.10/32')).toBeInTheDocument();

		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/access-control/ips') return Promise.resolve({ data: entries });
			return Promise.resolve({ data: { ip: '10.0.0.5' } });
		});
		fireEvent.click(screen.getByText('TRY_AGAIN'));

		expect(await screen.findByText('SETTINGS_ACCESS_CONTROL_ADD_CURRENT')).toBeInTheDocument();
	});

	it('shows the server rejection under the cidr field and keeps the typed value', async () => {
		mockedApi.post.mockRejectedValue({
			response: { status: 400, data: { error: 'Endereço IP ou faixa CIDR inválida' } },
		});
		renderSection();
		await screen.findByText('192.168.1.10/32');

		const [cidr] = screen.getAllByRole('textbox');
		fireEvent.change(cidr!, { target: { value: 'nao-e-ip' } });
		fireEvent.click(screen.getByText('SETTINGS_ACCESS_CONTROL_ADD'));

		expect(await screen.findByText('Endereço IP ou faixa CIDR inválida')).toBeInTheDocument();
		expect(screen.getAllByRole('textbox')[0]).toHaveValue('nao-e-ip');
		expect(screen.getAllByRole('textbox')[0]).toHaveAttribute('aria-invalid', 'true');
	});

	it('marks the entry that lets the current device in, as reported by GET /access-control/client-ip', async () => {
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/access-control/ips') return Promise.resolve({ data: entries });
			return Promise.resolve({
				data: { ip: '192.168.1.10', allowed: true, is_loopback: false, matched_entry: entries[0] },
			});
		});
		renderSection();

		expect(await screen.findByText('SETTINGS_ACCESS_CONTROL_THIS_DEVICE')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_DEVICE_ALLOWED_BY')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_ACCESS_CONTROL_ADD_CURRENT')).not.toBeInTheDocument();
	});

	it('treats a client-ip payload without the access fields as a not-yet-allowed device', async () => {
		renderSection();

		expect(await screen.findByText('SETTINGS_ACCESS_CONTROL_DEVICE_NOT_ALLOWED')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_ADD_CURRENT')).toBeInTheDocument();
	});

	it('asks before disabling the entry that lets this device in, then sends the PUT', async () => {
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/access-control/ips') return Promise.resolve({ data: entries });
			return Promise.resolve({
				data: { ip: '192.168.1.10', allowed: true, is_loopback: false, matched_entry: entries[0] },
			});
		});
		renderSection();
		await screen.findByText('SETTINGS_ACCESS_CONTROL_THIS_DEVICE');

		fireEvent.click(screen.getByLabelText('SETTINGS_ACCESS_CONTROL_ENABLED'));
		expect(mockedApi.put).not.toHaveBeenCalled();
		expect(await screen.findByText('SETTINGS_ACCESS_CONTROL_DISABLE_CURRENT_MESSAGE')).toBeInTheDocument();

		fireEvent.click(screen.getByText('SETTINGS_ACCESS_CONTROL_DISABLE'));

		await waitFor(() =>
			expect(mockedApi.put).toHaveBeenCalledWith('/access-control/ips/1', { enabled: false })
		);
	});

	it('edits an entry via PUT /access-control/ips/:id with the new cidr and label', async () => {
		renderSection();
		await screen.findByText('192.168.1.10/32');

		fireEvent.click(screen.getByText('SETTINGS_ACCESS_CONTROL_EDIT'));
		const dialog = await screen.findByRole('dialog');
		const [cidrField, labelField] = within(dialog).getAllByRole('textbox');
		fireEvent.change(cidrField!, { target: { value: '192.168.1.0/24' } });
		fireEvent.change(labelField!, { target: { value: 'Rede' } });
		fireEvent.click(within(dialog).getByText('SETTINGS_ACCESS_CONTROL_EDIT_SAVE'));

		await waitFor(() =>
			expect(mockedApi.put).toHaveBeenCalledWith('/access-control/ips/1', { cidr: '192.168.1.0/24', label: 'Rede' })
		);
	});

	it('keeps the edit dialog open with the server rejection under the cidr field', async () => {
		mockedApi.put.mockRejectedValue({ response: { status: 400, data: { error: 'Endereço IP ou faixa CIDR inválida' } } });
		renderSection();
		await screen.findByText('192.168.1.10/32');

		fireEvent.click(screen.getByText('SETTINGS_ACCESS_CONTROL_EDIT'));
		const dialog = await screen.findByRole('dialog');
		fireEvent.change(within(dialog).getAllByRole('textbox')[0]!, { target: { value: 'nao-e-ip' } });
		fireEvent.click(within(dialog).getByText('SETTINGS_ACCESS_CONTROL_EDIT_SAVE'));

		expect(await within(dialog).findByText('Endereço IP ou faixa CIDR inválida')).toBeInTheDocument();
		expect(within(dialog).getAllByRole('textbox')[0]).toHaveValue('nao-e-ip');
	});
});
