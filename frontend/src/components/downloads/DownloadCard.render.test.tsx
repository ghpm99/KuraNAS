import { fireEvent, render, screen } from '@testing-library/react';
import type { DownloadItem } from '@/types/downloads';
import DownloadCard from './DownloadCard';

const partialItem = { id: 'unknown-app', name: 'App', platform: 'desktop' } as DownloadItem;

describe('DownloadCard without mocks', () => {
    it('renders a partial item from an older server without crashing', () => {
        render(
            <DownloadCard
                item={partialItem}
                t={(key) => key}
                formatSize={(sizeBytes) => `${sizeBytes ?? 0} B`}
                downloadHref="/api/v1/downloads/unknown-app"
                isChecksumCopied={false}
                onCopyChecksum={jest.fn()}
            />
        );

        expect(screen.getByText('App')).toBeInTheDocument();
        expect(screen.getByText(/desktop/)).toBeInTheDocument();
    });

    it('copies the full checksum when the copy button is pressed', () => {
        const onCopyChecksum = jest.fn();
        render(
            <DownloadCard
                item={{ ...partialItem, platform: 'android', sha256: 'a'.repeat(64) }}
                t={(key) => key}
                formatSize={() => '1 MB'}
                downloadHref="/api/v1/downloads/unknown-app"
                isChecksumCopied={false}
                onCopyChecksum={onCopyChecksum}
            />
        );

        expect(screen.getByTitle('a'.repeat(64))).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: /DOWNLOADS_CHECKSUM_COPY|COPY/ }));

        expect(onCopyChecksum).toHaveBeenCalledTimes(1);
    });
});

describe('DownloadCard recommendation', () => {
    it('shows the recommended badge only when recommended for the device', () => {
        const { rerender } = render(
            <DownloadCard
                item={{ ...partialItem, platform: 'android' }}
                t={(key) => key}
                formatSize={() => '1 MB'}
                downloadHref="/api/v1/downloads/android"
                isChecksumCopied={false}
                onCopyChecksum={jest.fn()}
                isRecommendedForDevice
            />
        );
        expect(screen.getByText('DOWNLOADS_RECOMMENDED_FOR_DEVICE')).toBeInTheDocument();

        rerender(
            <DownloadCard
                item={{ ...partialItem, platform: 'android' }}
                t={(key) => key}
                formatSize={() => '1 MB'}
                downloadHref="/api/v1/downloads/android"
                isChecksumCopied={false}
                onCopyChecksum={jest.fn()}
            />
        );
        expect(screen.queryByText('DOWNLOADS_RECOMMENDED_FOR_DEVICE')).not.toBeInTheDocument();
    });
});

describe('DownloadCard size', () => {
    it('hides the size when the server does not send it instead of showing NaN', () => {
        render(
            <DownloadCard
                item={partialItem}
                t={(key) => key}
                formatSize={(sizeBytes) => `${sizeBytes / 1024} KB`}
                downloadHref="/api/v1/downloads/unknown-app"
                isChecksumCopied={false}
                onCopyChecksum={jest.fn()}
            />
        );

        expect(screen.queryByText(/DOWNLOADS_SIZE/)).not.toBeInTheDocument();
        expect(screen.queryByText(/NaN/)).not.toBeInTheDocument();
    });
});
