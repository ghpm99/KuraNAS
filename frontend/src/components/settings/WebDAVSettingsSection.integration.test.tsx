import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import WebDAVSettingsSection from './WebDAVSettingsSection';
import { apiBase } from '@/service';

jest.mock('@/service', () => ({
	apiBase: { get: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({
		t: (key: string, params?: Record<string, string>) => (params?.address ? `${key} ${params.address}` : key),
	}),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock };

const renderSection = () => {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={client}>
			<WebDAVSettingsSection />
		</QueryClientProvider>
	);
};

const serverOrigin = window.location.origin;

describe('components/settings/WebDAVSettingsSection (seam)', () => {
	beforeEach(() => {
		jest.clearAllMocks();
	});

	it('reads GET /access-control/webdav and, when on, shows the mount address and the per-system instructions', async () => {
		mockedApi.get.mockResolvedValue({ data: { enabled: true, path: '/dav/' } });

		renderSection();

		expect(await screen.findByText('SETTINGS_WEBDAV_ENABLED')).toBeInTheDocument();
		expect(mockedApi.get).toHaveBeenCalledWith('/access-control/webdav');
		expect(screen.getAllByText(`${serverOrigin}/dav/`).length).toBeGreaterThan(0);
		expect(screen.getByText(`SETTINGS_WEBDAV_HOW_TO_WINDOWS ${serverOrigin}/dav/`)).toBeInTheDocument();
		expect(
			screen.getByText(`SETTINGS_WEBDAV_HOW_TO_LINUX ${serverOrigin.replace(/^http/, 'dav')}/dav/`)
		).toBeInTheDocument();
		expect(screen.getByText(`SETTINGS_WEBDAV_HOW_TO_ANDROID ${serverOrigin}/dav/`)).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_WEBDAV_TOGGLE_HELP')).toBeInTheDocument();
	});

	it('when off, says so and explains the environment variable and restart, without a mount address', async () => {
		mockedApi.get.mockResolvedValue({ data: { enabled: false, path: '/dav/' } });

		renderSection();

		expect(await screen.findByText('SETTINGS_WEBDAV_DISABLED')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_WEBDAV_TOGGLE_HELP')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_WEBDAV_ADDRESS_LABEL')).not.toBeInTheDocument();
	});

	it('treats a partial payload as off', async () => {
		mockedApi.get.mockResolvedValue({ data: {} });

		renderSection();

		expect(await screen.findByText('SETTINGS_WEBDAV_DISABLED')).toBeInTheDocument();
	});

	it('shows the labelled loading state and then the server error with a retry that refetches', async () => {
		mockedApi.get.mockRejectedValueOnce({ response: { data: { error: 'servidor recusou' } } });

		renderSection();

		expect(screen.getByText('SETTINGS_WEBDAV_LOADING')).toBeInTheDocument();
		expect(await screen.findByText('servidor recusou')).toBeInTheDocument();

		mockedApi.get.mockResolvedValue({ data: { enabled: true, path: '/dav/' } });
		fireEvent.click(screen.getByText('TRY_AGAIN'));

		await waitFor(() => expect(screen.getByText('SETTINGS_WEBDAV_ENABLED')).toBeInTheDocument());
		expect(mockedApi.get).toHaveBeenCalledTimes(2);
	});
});
