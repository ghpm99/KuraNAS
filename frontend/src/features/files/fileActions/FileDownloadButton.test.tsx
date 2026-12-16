import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { createTestFile } from '@/features/files/selection/testFileFactory';
import FileDownloadButton from './FileDownloadButton';

const mockTriggerBrowserDownload = jest.fn();

jest.mock('notistack', () => ({
    useSnackbar: () => ({ enqueueSnackbar: jest.fn() }),
}));
jest.mock('@/service/files', () => ({
    ...jest.requireActual('@/service/files'),
    probeFileDownload: () => Promise.resolve(),
}));
jest.mock('@/service/browserDownload', () => ({
    triggerBrowserDownload: (...args: unknown[]) => mockTriggerBrowserDownload(...args),
}));
jest.mock('@/features/files/providers/fileProvider/fileContext', () => ({
    __esModule: true,
    default: () => ({}),
}));
jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

describe('FileDownloadButton', () => {
    beforeEach(() => jest.clearAllMocks());

    it('renders against a bare context without any backend', () => {
        render(<FileDownloadButton file={createTestFile(7)} />);

        expect(screen.getByRole('button', { name: 'DOWNLOAD' })).toBeInTheDocument();
    });

    it('downloads a regular file from its download url once the probe succeeds', async () => {
        const file = createTestFile(7);
        render(<FileDownloadButton file={file} />);

        fireEvent.click(screen.getByRole('button', { name: 'DOWNLOAD' }));

        await waitFor(() => expect(mockTriggerBrowserDownload).toHaveBeenCalledTimes(1));
        expect(mockTriggerBrowserDownload.mock.calls[0][0]).toMatch(/\/files\/download\/7$/);
        expect(mockTriggerBrowserDownload.mock.calls[0][1]).toBe(file.name);
    });
});
