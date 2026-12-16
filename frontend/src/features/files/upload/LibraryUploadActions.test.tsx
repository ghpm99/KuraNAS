import { fireEvent, screen, waitFor } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import LibraryUploadActions from './LibraryUploadActions';
import UploadQueueProvider from './uploadQueueProvider';

const mockGet = jest.fn();
const mockPost = jest.fn();

jest.mock('@/service', () => ({
    apiBase: {
        get: (...args: unknown[]) => mockGet(...args),
        post: (...args: unknown[]) => mockPost(...args),
    },
}));

const pagination = { page: 1, page_size: 50, has_next: false, has_prev: false };

const routeRequests = (libraries: unknown = [{ category: 'music', path: '/data/music' }]) => {
    mockGet.mockImplementation((url: string) => {
        if (url === '/libraries') return Promise.resolve({ data: libraries });
        if (url === '/files/by-disk-path') return Promise.resolve({ data: { id: 10 } });
        if (url === '/files/tree') {
            return Promise.resolve({
                data: {
                    items: [{ id: 21, name: 'Rock', path: '/data/music/Rock', type: 1 }],
                    pagination,
                },
            });
        }
        return Promise.reject(new Error('no backend'));
    });
};

const renderActions = () =>
    renderWithoutBackend(
        <UploadQueueProvider>
            <LibraryUploadActions category="music" />
        </UploadQueueProvider>
    );

const pickFile = () => {
    const pickedFile = new File(['audio'], 'faixa.mp3', { type: 'audio/mpeg' });
    fireEvent.change(screen.getByTestId('music-file-picker'), { target: { files: [pickedFile] } });
};

const uploadTargetFolderIds = () =>
    mockPost.mock.calls
        .filter(([url]) => url === '/files/upload')
        .map(([, formData]) => Number((formData as FormData).get('target_folder_id')));

describe('LibraryUploadActions', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        window.localStorage.clear();
        routeRequests();
        mockPost.mockImplementation(() => new Promise(() => undefined));
    });

    it('renders without any backend', async () => {
        mockGet.mockRejectedValue(new Error('no backend'));

        expect(() => renderActions()).not.toThrow();

        expect(await screen.findByRole('button', { name: 'UPLOAD_FILE' })).toBeDisabled();
        expect(screen.getByRole('button', { name: 'UPLOAD_TO_OTHER_FOLDER' })).toBeEnabled();
    });

    it('uploads the picked file into the library folder', async () => {
        renderActions();
        await waitFor(() =>
            expect(screen.getByRole('button', { name: 'UPLOAD_FILE' })).toBeEnabled()
        );

        fireEvent.click(screen.getByRole('button', { name: 'UPLOAD_FILE' }));
        pickFile();

        await waitFor(() => expect(uploadTargetFolderIds()).toEqual([10]));
    });

    it('disables the default upload but keeps the other-folder upload when not configured', async () => {
        routeRequests([]);

        renderActions();

        await waitFor(() =>
            expect(screen.getByRole('button', { name: 'UPLOAD_TO_OTHER_FOLDER' })).toBeEnabled()
        );
        expect(screen.getByRole('button', { name: 'UPLOAD_FILE' })).toBeDisabled();
    });

    it('uploads the picked file into the folder chosen in the folder picker', async () => {
        renderActions();
        await waitFor(() =>
            expect(screen.getByRole('button', { name: 'UPLOAD_FILE' })).toBeEnabled()
        );

        fireEvent.click(screen.getByRole('button', { name: 'UPLOAD_TO_OTHER_FOLDER' }));
        fireEvent.click(await screen.findByText('Rock'));
        fireEvent.click(screen.getByRole('button', { name: 'FOLDER_PICKER_UPLOAD_HERE' }));
        pickFile();

        await waitFor(() => expect(uploadTargetFolderIds()).toEqual([21]));
    });

    it('opens the file picker right away for a typed path and resolves the folder after the pick', async () => {
        mockGet.mockImplementation((url: string, config?: { params?: { path?: string } }) => {
            if (url === '/libraries')
                return Promise.resolve({ data: [{ category: 'music', path: '/data/music' }] });
            if (url === '/files/by-disk-path') {
                return Promise.resolve({
                    data: { id: config?.params?.path === '/data/outra' ? 33 : 10 },
                });
            }
            if (url === '/files/tree') return Promise.resolve({ data: { items: [], pagination } });
            return Promise.reject(new Error('no backend'));
        });
        renderActions();
        const clickSpy = jest.spyOn(HTMLInputElement.prototype, 'click');

        fireEvent.click(screen.getByRole('button', { name: 'UPLOAD_TO_OTHER_FOLDER' }));
        fireEvent.change(await screen.findByLabelText('PATH'), {
            target: { value: '/data/outra' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'FOLDER_PICKER_UPLOAD_HERE' }));

        expect(clickSpy).toHaveBeenCalledTimes(1);
        pickFile();
        await waitFor(() => expect(uploadTargetFolderIds()).toEqual([33]));
        clickSpy.mockRestore();
    });

    it('shows the server message and uploads nothing when the typed path is not a folder', async () => {
        mockGet.mockImplementation((url: string) => {
            if (url === '/libraries') return Promise.resolve({ data: [] });
            if (url === '/files/by-disk-path') {
                return Promise.reject({ response: { data: { error: 'Pasta não encontrada' } } });
            }
            if (url === '/files/tree') return Promise.resolve({ data: { items: [], pagination } });
            return Promise.reject(new Error('no backend'));
        });
        renderActions();

        fireEvent.click(screen.getByRole('button', { name: 'UPLOAD_TO_OTHER_FOLDER' }));
        fireEvent.change(await screen.findByLabelText('PATH'), {
            target: { value: '/nao/existe' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'FOLDER_PICKER_UPLOAD_HERE' }));
        pickFile();

        expect(await screen.findByText('Pasta não encontrada')).toBeInTheDocument();
        expect(uploadTargetFolderIds()).toEqual([]);
    });
});
