import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import DownloadsScreen from './DownloadsScreen';
import { getInstallStepKeys, getPlatformLabelKey } from './downloadInstallInstructions';
import { getDownloads } from '@/service/downloads';
import type { DownloadItem } from '@/types/downloads';

jest.mock('@/service/downloads', () => ({
    getDownloads: jest.fn(),
    buildDownloadHref: (item: DownloadItem) => `/api/v1/downloads/${item.id}`,
}));

const mockedGetDownloads = getDownloads as jest.Mock;

const androidItem: DownloadItem = {
    id: 'android',
    name: 'Android App',
    description: 'Native app',
    platform: 'android',
    version: '1.0.0',
    min_os: 'Android 13',
    size_bytes: 2 * 1024 * 1024,
    sha256: 'abcdef0123456789abcdef0123456789',
    download_url: '/api/v1/downloads/android',
};

const pluginItem: DownloadItem = {
    id: 'plugin',
    name: 'Browser Extension',
    description: '',
    platform: 'browser',
    version: '',
    min_os: '',
    size_bytes: 0,
    sha256: 'def',
    download_url: '/api/v1/downloads/plugin',
};

const legacyItem: DownloadItem = { ...androidItem, id: 'android-legacy', name: 'Legacy App' };

const renderScreen = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <MemoryRouter>
                <DownloadsScreen />
            </MemoryRouter>
        </QueryClientProvider>
    );
};

describe('DownloadsScreen', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        Object.assign(navigator, { clipboard: { writeText: jest.fn().mockResolvedValue(undefined) } });
    });

    it('shows the loading state while fetching', () => {
        mockedGetDownloads.mockReturnValue(new Promise(() => {}));
        renderScreen();
        expect(screen.getByText('DOWNLOADS_LOADING')).toBeInTheDocument();
    });

    it('shows the generic error and retries', async () => {
        mockedGetDownloads.mockRejectedValueOnce(new Error('boom'));
        mockedGetDownloads.mockResolvedValueOnce([androidItem]);
        renderScreen();
        await waitFor(() => expect(screen.getByText('DOWNLOADS_ERROR')).toBeInTheDocument());

        fireEvent.click(screen.getByText('DOWNLOADS_RETRY'));

        await waitFor(() => expect(screen.getByText('Android App')).toBeInTheDocument());
        expect(mockedGetDownloads).toHaveBeenCalledTimes(2);
    });

    it('renders the server error message verbatim', async () => {
        mockedGetDownloads.mockRejectedValue({ response: { data: { error: 'Servidor indisponivel' } } });
        renderScreen();
        await waitFor(() => expect(screen.getByText('Servidor indisponivel')).toBeInTheDocument());
        expect(screen.queryByText('DOWNLOADS_ERROR')).not.toBeInTheDocument();
    });

    it('shows the empty state when there are no apps', async () => {
        mockedGetDownloads.mockResolvedValue([]);
        renderScreen();
        await waitFor(() => expect(screen.getByText('DOWNLOADS_EMPTY')).toBeInTheDocument());
        expect(screen.getByText('DOWNLOADS_EMPTY_EXPLANATION')).toBeInTheDocument();
    });

    it('shows platform, version, requirement, size and truncated checksum', async () => {
        mockedGetDownloads.mockResolvedValue([androidItem]);
        renderScreen();

        await waitFor(() => expect(screen.getByText('Android App')).toBeInTheDocument());
        expect(screen.getByText('DOWNLOADS_PLATFORM: DOWNLOADS_PLATFORM_ANDROID')).toBeInTheDocument();
        expect(screen.getByText('DOWNLOADS_VERSION: 1.0.0')).toBeInTheDocument();
        expect(screen.getByText('DOWNLOADS_MIN_OS: Android 13')).toBeInTheDocument();
        expect(screen.getByText(/DOWNLOADS_SIZE: /)).toBeInTheDocument();
        const checksum = screen.getByText('abcdef012345…');
        expect(checksum).toHaveAttribute('title', androidItem.sha256);

        const link = screen.getByRole('link', { name: /DOWNLOADS_BUTTON/ });
        expect(link).toHaveAttribute('href', '/api/v1/downloads/android');
    });

    it('shows an unknown platform as the raw value', async () => {
        mockedGetDownloads.mockResolvedValue([{ ...androidItem, platform: 'ios' }]);
        renderScreen();
        await waitFor(() => expect(screen.getByText('DOWNLOADS_PLATFORM: ios')).toBeInTheDocument());
        expect(screen.queryByText('DOWNLOADS_HOW_TO_INSTALL')).not.toBeInTheDocument();
    });

    it('copies the full checksum and shows feedback', async () => {
        mockedGetDownloads.mockResolvedValue([androidItem]);
        renderScreen();
        await waitFor(() => expect(screen.getByText('Android App')).toBeInTheDocument());

        fireEvent.click(screen.getByText('DOWNLOADS_CHECKSUM_COPY'));

        await waitFor(() => expect(screen.getByText('DOWNLOADS_CHECKSUM_COPIED')).toBeInTheDocument());
        expect(navigator.clipboard.writeText).toHaveBeenCalledWith(androidItem.sha256);
    });

    it('keeps the copy label when the clipboard fails', async () => {
        (navigator.clipboard.writeText as jest.Mock).mockRejectedValue(new Error('denied'));
        mockedGetDownloads.mockResolvedValue([androidItem]);
        renderScreen();
        await waitFor(() => expect(screen.getByText('Android App')).toBeInTheDocument());

        fireEvent.click(screen.getByText('DOWNLOADS_CHECKSUM_COPY'));

        await waitFor(() => expect(navigator.clipboard.writeText).toHaveBeenCalled());
        expect(screen.queryByText('DOWNLOADS_CHECKSUM_COPIED')).not.toBeInTheDocument();
    });

    it('toggles the install instructions per platform', async () => {
        mockedGetDownloads.mockResolvedValue([androidItem, pluginItem, legacyItem]);
        renderScreen();
        await waitFor(() => expect(screen.getByText('Android App')).toBeInTheDocument());

        expect(screen.queryByText('DOWNLOADS_INSTALL_BROWSER_STEP_1')).not.toBeInTheDocument();
        const [androidToggle, browserToggle, legacyToggle] = screen.getAllByText(
            'DOWNLOADS_HOW_TO_INSTALL'
        ) as [HTMLElement, HTMLElement, HTMLElement];
        expect(screen.getAllByText('DOWNLOADS_HOW_TO_INSTALL')).toHaveLength(3);

        fireEvent.click(androidToggle);
        expect(screen.getByText('DOWNLOADS_INSTALL_ANDROID_STEP_2')).toBeInTheDocument();
        fireEvent.click(browserToggle);
        expect(screen.getByText('DOWNLOADS_INSTALL_BROWSER_STEP_4')).toBeInTheDocument();
        fireEvent.click(legacyToggle);
        expect(screen.getByText('DOWNLOADS_INSTALL_ANDROID_LEGACY_STEP_2')).toBeInTheDocument();

        fireEvent.click(androidToggle);
        expect(screen.queryByText('DOWNLOADS_INSTALL_ANDROID_STEP_2')).not.toBeInTheDocument();
    });

    it('omits the checksum row when the server sends none', async () => {
        mockedGetDownloads.mockResolvedValue([{ ...androidItem, sha256: '' }]);
        renderScreen();
        await waitFor(() => expect(screen.getByText('Android App')).toBeInTheDocument());
        expect(screen.queryByText('DOWNLOADS_CHECKSUM_COPY')).not.toBeInTheDocument();
    });
});

describe('download install instructions', () => {
    it('resolves steps by platform, with the legacy app by id', () => {
        expect(getInstallStepKeys(pluginItem)).toHaveLength(4);
        expect(getInstallStepKeys(androidItem)).toHaveLength(3);
        expect(getInstallStepKeys(legacyItem)[0]).toBe('DOWNLOADS_INSTALL_ANDROID_LEGACY_STEP_1');
        expect(getInstallStepKeys({ ...androidItem, platform: 'ios' })).toEqual([]);
    });

    it('resolves the platform label key only for known platforms', () => {
        expect(getPlatformLabelKey('browser')).toBe('DOWNLOADS_PLATFORM_BROWSER');
        expect(getPlatformLabelKey('ios')).toBeUndefined();
    });
});
