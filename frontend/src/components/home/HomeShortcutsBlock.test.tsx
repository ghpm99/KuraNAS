import { fireEvent, render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { appRoutes } from '@/app/routes';
import { UploadQueueContextProvider } from '@/features/files/upload/uploadQueueContext';
import type { UploadQueue } from '@/features/files/upload/uploadQueueTypes';
import HomeShortcutsBlock from './HomeShortcutsBlock';

const renderShortcuts = (enqueue = jest.fn()) => {
    const uploadQueue = { enqueue } as unknown as UploadQueue;
    render(
        <UploadQueueContextProvider value={uploadQueue}>
            <MemoryRouter>
                <HomeShortcutsBlock />
            </MemoryRouter>
        </UploadQueueContextProvider>
    );
    return enqueue;
};

describe('components/home/HomeShortcutsBlock', () => {
    it('renders the six shortcuts without any mock of the upload queue', () => {
        render(
            <MemoryRouter>
                <HomeShortcutsBlock />
            </MemoryRouter>
        );

        expect(screen.getByRole('button', { name: 'HOME_SHORTCUT_UPLOAD' })).toBeInTheDocument();
        ['FILES', 'NAV_IMAGES', 'NAV_MUSIC', 'NAV_VIDEOS', 'NAV_DOCUMENTS'].forEach((label) =>
            expect(screen.getByRole('link', { name: label })).toBeInTheDocument()
        );
    });

    it('links each shortcut to its screen', () => {
        renderShortcuts();

        const hrefByLabel = {
            FILES: appRoutes.files,
            NAV_IMAGES: appRoutes.images,
            NAV_MUSIC: appRoutes.music,
            NAV_VIDEOS: appRoutes.videos,
            NAV_DOCUMENTS: appRoutes.documents,
        };
        Object.entries(hrefByLabel).forEach(([label, href]) =>
            expect(screen.getByRole('link', { name: label })).toHaveAttribute('href', href)
        );
    });

    it('opens the system file picker when the upload shortcut is clicked', () => {
        renderShortcuts();
        const pickerClick = jest
            .spyOn(screen.getByTestId('home-upload-input'), 'click')
            .mockImplementation(() => undefined);

        fireEvent.click(screen.getByRole('button', { name: 'HOME_SHORTCUT_UPLOAD' }));

        expect(pickerClick).toHaveBeenCalledTimes(1);
    });

    it('enqueues the picked files to the root folder', () => {
        const enqueue = renderShortcuts();
        const pickedFile = new File(['content'], 'report.pdf');

        fireEvent.change(screen.getByTestId('home-upload-input'), {
            target: { files: [pickedFile] },
        });

        expect(enqueue).toHaveBeenCalledTimes(1);
        const [entries, targetFolderId] = enqueue.mock.calls[0];
        expect(entries).toHaveLength(1);
        expect(entries[0].file).toBe(pickedFile);
        expect(targetFolderId).toBeUndefined();
    });

    it('does not enqueue anything when the picker is dismissed without files', () => {
        const enqueue = renderShortcuts();

        fireEvent.change(screen.getByTestId('home-upload-input'), { target: { files: [] } });

        expect(enqueue).not.toHaveBeenCalled();
    });
});
