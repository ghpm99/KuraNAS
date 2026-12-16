import { act, fireEvent, render, renderHook, screen } from '@testing-library/react';
import type { ReactNode } from 'react';
import ZipDownloadConfirmationProvider from './ZipDownloadConfirmationProvider';
import { useZipDownloadConfirmation } from './zipDownloadConfirmationContext';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, options?: Record<string, string>) =>
            options ? `${key}|${options.count}|${options.size}` : key,
    }),
}));

const largeSummary = { fileCount: 1500, totalSizeBytes: 2 * 1024 ** 3 };

const wrapper = ({ children }: { children: ReactNode }) => (
    <ZipDownloadConfirmationProvider>{children}</ZipDownloadConfirmationProvider>
);

describe('ZipDownloadConfirmationProvider', () => {
    it('renders without any backend and keeps the dialog closed', () => {
        render(
            <ZipDownloadConfirmationProvider>
                <span>content</span>
            </ZipDownloadConfirmationProvider>
        );

        expect(screen.getByText('content')).toBeInTheDocument();
        expect(screen.queryByText('FILES_ZIP_CONFIRM_TITLE')).not.toBeInTheDocument();
    });

    it('shows count and formatted size and resolves true on confirm', async () => {
        const { result } = renderHook(() => useZipDownloadConfirmation(), { wrapper });
        let outcome!: Promise<boolean>;
        act(() => {
            outcome = result.current.confirmLargeZip(largeSummary);
        });

        expect(screen.getByText('FILES_ZIP_CONFIRM_MESSAGE|1500|2.00 GB')).toBeInTheDocument();
        fireEvent.click(screen.getByText('FILES_ZIP_CONFIRM_ACTION'));

        await expect(outcome).resolves.toBe(true);
    });

    it('resolves false on cancel', async () => {
        const { result } = renderHook(() => useZipDownloadConfirmation(), { wrapper });
        let outcome!: Promise<boolean>;
        act(() => {
            outcome = result.current.confirmLargeZip(largeSummary);
        });

        fireEvent.click(screen.getByText('ACTION_CANCEL'));

        await expect(outcome).resolves.toBe(false);
    });

    it('resolves true without asking outside the provider', async () => {
        const { result } = renderHook(() => useZipDownloadConfirmation());

        await expect(result.current.confirmLargeZip(largeSummary)).resolves.toBe(true);
    });
});
