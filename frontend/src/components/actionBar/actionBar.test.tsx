import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import ActionBar from './actionBar';
import { FileType } from '@/utils';
import FileDetailsProvider from '@/features/files/fileDetails/fileDetailsProvider';
import useFileDetails from '@/features/files/fileDetails/useFileDetails';

const mockUseFile = jest.fn();
const mockNavigate = jest.fn();
const mockEnqueueSnackbar = jest.fn();
const mockUploadEntries = jest.fn();

jest.mock('@/service/files', () => ({
    ...jest.requireActual('@/service/files'),
    probeFileDownload: () => Promise.resolve(),
    getFilesZipDownloadSummary: () => Promise.resolve({ fileCount: 4, totalSizeBytes: 10 }),
}));

jest.mock('@/features/files/upload/useUploadToCurrentFolder', () => ({
    __esModule: true,
    default: () => ({ uploadEntries: mockUploadEntries }),
}));

// Mock FolderPicker — renders a minimal dialog with confirm/cancel buttons.
// The confirm button calls onSelect with a result stored in mockFolderPickerResult.
let mockFolderPickerResult = { folderId: 99 };
jest.mock('@/components/folderPicker/folderPicker', () => ({
    __esModule: true,
    default: ({
        open,
        onClose,
        onSelect,
    }: {
        open: boolean;
        onClose: () => void;
        onSelect: (r: any) => void;
    }) => {
        if (!open) return null;
        return (
            <div role="dialog" aria-label="FOLDER_PICKER">
                <button onClick={() => onSelect(mockFolderPickerResult)}>CONFIRM_PICKER</button>
                <button onClick={onClose}>CANCEL_PICKER</button>
            </div>
        );
    },
}));

const createFileContext = (overrides = {}) => ({
    selectedItem: null,
    createFolder: jest.fn().mockResolvedValue(undefined),
    moveFile: jest.fn().mockResolvedValue(undefined),
    copyFile: jest.fn().mockResolvedValue(undefined),
    renameFile: jest.fn().mockResolvedValue(undefined),
    deleteFile: jest.fn().mockResolvedValue(undefined),
    reindexOpenedFolder: jest.fn(),
    canReindexOpenedFolder: true,
    isReindexing: false,
    reindexProgressPercent: 0,
    fileListFilter: 'recent',
    ...overrides,
});

jest.mock('@/features/files/providers/fileProvider/fileContext', () => ({
    __esModule: true,
    default: () => mockUseFile(),
}));

jest.mock('../i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, options?: Record<string, string>) => {
            if (key === 'FILES_REINDEX_FOLDER_RUNNING') {
                return `FILES_REINDEX_FOLDER_RUNNING ${options?.percent}%`;
            }
            const map: Record<string, string> = {
                FILES: 'FILES',
                FILES_RECENTLY_OPENED: 'FILES_RECENTLY_OPENED',
                STARRED_FILES: 'STARRED_FILES',
                FILES_REINDEX_FOLDER: 'FILES_REINDEX_FOLDER',
                FILES_MORE_ACTIONS: 'FILES_MORE_ACTIONS',
                FILES_UPLOAD_FOLDER: 'FILES_UPLOAD_FOLDER',
                UPLOAD_FILE: 'UPLOAD_FILE',
                NEW_FOLDER: 'NEW_FOLDER',
                MOVE: 'MOVE',
                COPY: 'COPY',
                RENAME: 'RENAME',
                DELETE: 'DELETE',
                DOWNLOAD: 'DOWNLOAD',
                NAME: 'NAME',
                PATH: 'PATH',
                ACTION_CANCEL: 'ACTION_CANCEL',
                CONFIRM_DELETE: 'CONFIRM_DELETE',
                ACTION_CREATE_FOLDER_SUCCESS: 'ACTION_CREATE_FOLDER_SUCCESS',
                ACTION_MOVE_SUCCESS: 'ACTION_MOVE_SUCCESS',
                ACTION_COPY_SUCCESS: 'ACTION_COPY_SUCCESS',
                ACTION_RENAME_SUCCESS: 'ACTION_RENAME_SUCCESS',
                ACTION_DELETE_SUCCESS: 'ACTION_DELETE_SUCCESS',
                ACTION_UPLOAD_SUCCESS: 'ACTION_UPLOAD_SUCCESS',
                ERROR_LOADING_FILES: 'ERROR_LOADING_FILES',
                ERROR_UPLOAD_FAILED: 'ERROR_UPLOAD_FAILED',
                ERROR_CREATE_FOLDER_FAILED: 'ERROR_CREATE_FOLDER_FAILED',
                ERROR_MOVE_FAILED: 'ERROR_MOVE_FAILED',
                ERROR_COPY_FAILED: 'ERROR_COPY_FAILED',
                ERROR_RENAME_FAILED: 'ERROR_RENAME_FAILED',
                ERROR_DELETE_FAILED: 'ERROR_DELETE_FAILED',
                COPY_SUFFIX: '_copy',
            };
            return map[key] ?? key;
        },
    }),
}));

jest.mock('react-router-dom', () => {
    const actual = jest.requireActual('react-router-dom');
    return {
        ...actual,
        useNavigate: () => mockNavigate,
    };
});

jest.mock('notistack', () => ({
    useSnackbar: () => ({
        enqueueSnackbar: mockEnqueueSnackbar,
    }),
}));

describe('components/actionBar', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockUseFile.mockReturnValue(createFileContext());
    });

    it('shows the filtered list title and creates folders from the dialog', async () => {
        const createFolder = jest.fn().mockResolvedValue(undefined);
        mockUseFile.mockReturnValue(createFileContext({ createFolder }));

        render(<ActionBar />);

        expect(screen.getByText('FILES_RECENTLY_OPENED')).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'MOVE' })).not.toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'NEW_FOLDER' }));

        const dialog = screen.getByRole('dialog');
        fireEvent.change(within(dialog).getByLabelText('NAME'), {
            target: { value: 'Docs' },
        });
        fireEvent.click(within(dialog).getAllByRole('button', { name: 'NEW_FOLDER' })[0]!);

        await waitFor(() => {
            expect(createFolder).toHaveBeenCalledWith('Docs', undefined);
        });
        expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ACTION_CREATE_FOLDER_SUCCESS', {
            variant: 'success',
        });
    });

    it('opens move/copy/rename/delete flows', async () => {
        const moveFile = jest.fn().mockResolvedValue(undefined);
        const copyFile = jest.fn().mockResolvedValue(undefined);
        const renameFile = jest.fn().mockResolvedValue(undefined);
        const deleteFile = jest.fn().mockResolvedValue(undefined);
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 7,
                    name: 'movie.mp4',
                    path: '/media/movie.mp4',
                    parent_path: '/media',
                    type: FileType.File,
                },
                fileListFilter: 'all',
                moveFile,
                copyFile,
                renameFile,
                deleteFile,
            })
        );

        render(<ActionBar />);

        // Move via FolderPicker
        mockFolderPickerResult = { folderId: 20 };
        fireEvent.click(screen.getByRole('button', { name: 'MOVE' }));
        fireEvent.click(screen.getByRole('button', { name: 'CONFIRM_PICKER' }));
        await waitFor(() => {
            expect(moveFile).toHaveBeenCalledWith(7, 20, undefined);
        });
        await waitFor(() => {
            expect(screen.queryByRole('dialog', { name: 'FOLDER_PICKER' })).not.toBeInTheDocument();
        });

        // Copy via FolderPicker
        mockFolderPickerResult = { folderId: 30 };
        fireEvent.click(screen.getByRole('button', { name: 'COPY' }));
        fireEvent.click(screen.getByRole('button', { name: 'CONFIRM_PICKER' }));
        await waitFor(() => {
            expect(copyFile).toHaveBeenCalledWith(7, 30, undefined);
        });
        await waitFor(() => {
            expect(screen.queryByRole('dialog', { name: 'FOLDER_PICKER' })).not.toBeInTheDocument();
        });

        // Rename
        fireEvent.click(screen.getByRole('button', { name: 'RENAME' }));
        let dialog = screen.getByRole('dialog');
        fireEvent.change(within(dialog).getByLabelText('NAME'), {
            target: { value: 'movie-new.mp4' },
        });
        fireEvent.click(within(dialog).getAllByRole('button', { name: 'RENAME' })[0]!);
        await waitFor(() => {
            expect(renameFile).toHaveBeenCalledWith(7, 'movie-new.mp4');
        });
        await waitFor(() => {
            expect(screen.queryByRole('dialog', { name: 'RENAME' })).not.toBeInTheDocument();
        });

        // Delete
        fireEvent.click(screen.getByRole('button', { name: 'DELETE' }));
        dialog = screen.getByRole('dialog');
        fireEvent.click(within(dialog).getAllByRole('button', { name: 'DELETE' })[0]!);
        await waitFor(() => {
            expect(deleteFile).toHaveBeenCalledWith(7, false);
        });
        await waitFor(() => {
            expect(screen.queryByRole('dialog', { name: 'DELETE' })).not.toBeInTheDocument();
        });
    });

    it('shows error snackbars when operations fail', async () => {
        const error = new Error('boom');
        const context = createFileContext({
            selectedItem: {
                id: 7,
                name: 'movie.mp4',
                path: '/media/movie.mp4',
                parent_path: '/media',
                type: FileType.File,
            },
            createFolder: jest.fn().mockRejectedValue(error),
            moveFile: jest.fn().mockRejectedValue(error),
            copyFile: jest.fn().mockRejectedValue(error),
            renameFile: jest.fn().mockRejectedValue(error),
            deleteFile: jest.fn().mockRejectedValue(error),
        });

        mockUseFile.mockReturnValue(context);

        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'NEW_FOLDER' }));
        let dialog = screen.getByRole('dialog', { name: 'NEW_FOLDER' });
        fireEvent.change(within(dialog).getByLabelText('NAME'), {
            target: { value: 'Docs' },
        });
        fireEvent.click(within(dialog).getAllByRole('button', { name: 'NEW_FOLDER' })[0]!);
        await waitFor(() => expect(context.createFolder).toHaveBeenCalled());
        await waitFor(() =>
            expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ERROR_CREATE_FOLDER_FAILED', {
                variant: 'error',
            })
        );
        fireEvent.click(within(dialog).getByRole('button', { name: 'ACTION_CANCEL' }));
        await waitFor(() =>
            expect(screen.queryByRole('dialog', { name: 'NEW_FOLDER' })).not.toBeInTheDocument()
        );

        mockFolderPickerResult = { folderId: 10 };
        fireEvent.click(screen.getByRole('button', { name: 'MOVE' }));
        fireEvent.click(screen.getByRole('button', { name: 'CONFIRM_PICKER' }));
        await waitFor(() => expect(context.moveFile).toHaveBeenCalled());
        await waitFor(() =>
            expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ERROR_MOVE_FAILED', {
                variant: 'error',
            })
        );

        fireEvent.click(screen.getByRole('button', { name: 'COPY' }));
        fireEvent.click(screen.getByRole('button', { name: 'CONFIRM_PICKER' }));
        await waitFor(() => expect(context.copyFile).toHaveBeenCalled());
        await waitFor(() =>
            expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ERROR_COPY_FAILED', {
                variant: 'error',
            })
        );

        fireEvent.click(screen.getByRole('button', { name: 'RENAME' }));
        dialog = screen.getByRole('dialog', { name: 'RENAME' });
        fireEvent.change(within(dialog).getByLabelText('NAME'), {
            target: { value: 'movie-new.mp4' },
        });
        fireEvent.click(within(dialog).getAllByRole('button', { name: 'RENAME' })[0]!);
        await waitFor(() => expect(context.renameFile).toHaveBeenCalled());
        await waitFor(() =>
            expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ERROR_RENAME_FAILED', {
                variant: 'error',
            })
        );
        fireEvent.click(within(dialog).getByRole('button', { name: 'ACTION_CANCEL' }));
        await waitFor(() =>
            expect(screen.queryByRole('dialog', { name: 'RENAME' })).not.toBeInTheDocument()
        );

        fireEvent.click(screen.getByRole('button', { name: 'DELETE' }));
        dialog = screen.getByRole('dialog', { name: 'DELETE' });
        fireEvent.click(within(dialog).getAllByRole('button', { name: 'DELETE' })[0]!);
        await waitFor(() => expect(context.deleteFile).toHaveBeenCalled());
        await waitFor(() =>
            expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ERROR_DELETE_FAILED', {
                variant: 'error',
            })
        );
        fireEvent.click(within(dialog).getByRole('button', { name: 'ACTION_CANCEL' }));
        await waitFor(() =>
            expect(screen.queryByRole('dialog', { name: 'DELETE' })).not.toBeInTheDocument()
        );
    });

    it('hands the picked files to the upload queue and resets the file input', async () => {
        render(<ActionBar />);

        const fileInput = document.querySelector('input[type="file"]') as HTMLInputElement;
        const blob = new File(['content'], 'doc.txt', { type: 'text/plain' });
        fireEvent.change(fileInput, { target: { files: [blob] } });

        await waitFor(() => {
            expect(mockUploadEntries).toHaveBeenCalledWith([
                { file: blob, relativePath: undefined },
            ]);
        });
        expect(fileInput.value).toBe('');
    });

    it('hands folder picks to the upload queue with their relative paths', async () => {
        render(<ActionBar />);

        const folderInput = document.querySelectorAll('input[type="file"]')[1] as HTMLInputElement;
        expect(folderInput.hasAttribute('webkitdirectory')).toBe(true);
        const blob = new File(['content'], 'a.mp3');
        Object.defineProperty(blob, 'webkitRelativePath', { value: 'Album/a.mp3' });
        fireEvent.change(folderInput, { target: { files: [blob] } });

        await waitFor(() => {
            expect(mockUploadEntries).toHaveBeenCalledWith([
                { file: blob, relativePath: 'Album/a.mp3' },
            ]);
        });
    });

    it('opens the folder picker from the upload folder button', () => {
        render(<ActionBar />);
        const folderInput = document.querySelectorAll('input[type="file"]')[1] as HTMLInputElement;
        const clickSpy = jest.spyOn(folderInput, 'click').mockImplementation(() => undefined);

        fireEvent.click(screen.getByRole('button', { name: 'FILES_UPLOAD_FOLDER' }));

        expect(clickSpy).toHaveBeenCalled();
    });

    it('shows STARRED_FILES title when fileListFilter is starred', () => {
        mockUseFile.mockReturnValue(createFileContext({ fileListFilter: 'starred' }));
        render(<ActionBar />);
        expect(screen.getByText('STARRED_FILES')).toBeInTheDocument();
    });

    it('shows FILES title when fileListFilter is all', () => {
        mockUseFile.mockReturnValue(createFileContext({ fileListFilter: 'all' }));
        render(<ActionBar />);
        expect(screen.getByText('FILES')).toBeInTheDocument();
    });

    it('uses directory id as currentFolderId when selectedItem is a directory', async () => {
        const createFolder = jest.fn().mockResolvedValue(undefined);
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 10,
                    name: 'photos',
                    path: '/media/photos',
                    parent_path: '/media',
                    type: FileType.Directory,
                },
                createFolder,
            })
        );

        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'NEW_FOLDER' }));
        const dialog = screen.getByRole('dialog');
        fireEvent.change(within(dialog).getByLabelText('NAME'), {
            target: { value: 'Sub' },
        });
        fireEvent.click(within(dialog).getAllByRole('button', { name: 'NEW_FOLDER' })[0]!);

        await waitFor(() => {
            expect(createFolder).toHaveBeenCalledWith('Sub', 10);
        });
    });

    it('navigates to parent path when back button is clicked', () => {
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 10,
                    name: 'photos',
                    path: '/media/photos',
                    parent_path: '/media',
                    type: FileType.Directory,
                },
            })
        );

        render(<ActionBar />);

        const backButton = screen.getAllByRole('button')[0]!;
        fireEvent.click(backButton);

        expect(mockNavigate).toHaveBeenCalledWith('/files/media');
    });

    it('navigates to files root when parent_path is /', () => {
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 10,
                    name: 'root-item',
                    path: '/root-item',
                    parent_path: '/',
                    type: FileType.Directory,
                },
            })
        );

        render(<ActionBar />);

        const backButton = screen.getAllByRole('button')[0]!;
        fireEvent.click(backButton);

        expect(mockNavigate).toHaveBeenCalledWith('/files');
    });

    it('navigates to files root when parent_path is empty', () => {
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 10,
                    name: 'root-item',
                    path: '/root-item',
                    parent_path: '',
                    type: FileType.Directory,
                },
            })
        );

        render(<ActionBar />);

        const backButton = screen.getAllByRole('button')[0]!;
        fireEvent.click(backButton);

        expect(mockNavigate).toHaveBeenCalledWith('/files');
    });

    it('ignores upload when no files are selected', async () => {
        render(<ActionBar />);

        const fileInput = document.querySelector('input[type="file"]') as HTMLInputElement;
        fireEvent.change(fileInput, { target: { files: null } });

        expect(mockUploadEntries).not.toHaveBeenCalled();
    });

    it('ignores upload when file list is empty', async () => {
        render(<ActionBar />);

        const fileInput = document.querySelector('input[type="file"]') as HTMLInputElement;
        fireEvent.change(fileInput, { target: { files: [] } });

        expect(mockUploadEntries).not.toHaveBeenCalled();
    });

    it('does not create folder when name is empty', async () => {
        const createFolder = jest.fn().mockResolvedValue(undefined);
        mockUseFile.mockReturnValue(createFileContext({ createFolder }));

        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'NEW_FOLDER' }));
        const dialog = screen.getByRole('dialog');
        // Leave folder name empty (default) and click create
        fireEvent.click(within(dialog).getAllByRole('button', { name: 'NEW_FOLDER' })[0]!);

        expect(createFolder).not.toHaveBeenCalled();
    });

    it('does not rename when new name is same as current name', async () => {
        const renameFile = jest.fn().mockResolvedValue(undefined);
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 7,
                    name: 'movie.mp4',
                    path: '/media/movie.mp4',
                    parent_path: '/media',
                    type: FileType.File,
                },
                renameFile,
            })
        );

        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'RENAME' }));
        const dialog = screen.getByRole('dialog');
        // Name is pre-filled with 'movie.mp4', don't change it
        fireEvent.click(within(dialog).getAllByRole('button', { name: 'RENAME' })[0]!);

        expect(renameFile).not.toHaveBeenCalled();
    });

    it('uses undefined as currentFolderId when selectedItem is a file', async () => {
        const createFolder = jest.fn().mockResolvedValue(undefined);
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 7,
                    name: 'movie.mp4',
                    path: '/media/movie.mp4',
                    parent_path: '/media',
                    type: FileType.File,
                },
                createFolder,
            })
        );

        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'NEW_FOLDER' }));
        const dialog = screen.getByRole('dialog');
        fireEvent.change(within(dialog).getByLabelText('NAME'), {
            target: { value: 'Sub' },
        });
        fireEvent.click(within(dialog).getAllByRole('button', { name: 'NEW_FOLDER' })[0]!);

        await waitFor(() => {
            expect(createFolder).toHaveBeenCalledWith('Sub', undefined);
        });
    });

    it('displays selected item name instead of filter title', () => {
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 10,
                    name: 'photos',
                    path: '/media/photos',
                    parent_path: '/media',
                    type: FileType.Directory,
                },
            })
        );

        render(<ActionBar />);
        expect(screen.getByText('photos')).toBeInTheDocument();
    });

    it('closes move picker via cancel', async () => {
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 7,
                    name: 'movie.mp4',
                    path: '/media/movie.mp4',
                    parent_path: '/media',
                    type: FileType.File,
                },
            })
        );

        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'MOVE' }));
        expect(screen.getByRole('dialog', { name: 'FOLDER_PICKER' })).toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'CANCEL_PICKER' }));
        await waitFor(() => {
            expect(screen.queryByRole('dialog', { name: 'FOLDER_PICKER' })).not.toBeInTheDocument();
        });
    });

    it('closes copy picker via cancel', async () => {
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 7,
                    name: 'movie.mp4',
                    path: '/media/movie.mp4',
                    parent_path: '/media',
                    type: FileType.File,
                },
            })
        );

        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'COPY' }));
        expect(screen.getByRole('dialog', { name: 'FOLDER_PICKER' })).toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'CANCEL_PICKER' }));
        await waitFor(() => {
            expect(screen.queryByRole('dialog', { name: 'FOLDER_PICKER' })).not.toBeInTheDocument();
        });
    });

    it('does not rename when new name is empty', async () => {
        const renameFile = jest.fn().mockResolvedValue(undefined);
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 7,
                    name: 'movie.mp4',
                    path: '/media/movie.mp4',
                    parent_path: '/media',
                    type: FileType.File,
                },
                renameFile,
            })
        );

        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'RENAME' }));
        const dialog = screen.getByRole('dialog');
        fireEvent.change(within(dialog).getByLabelText('NAME'), {
            target: { value: '   ' },
        });
        fireEvent.click(within(dialog).getAllByRole('button', { name: 'RENAME' })[0]!);

        expect(renameFile).not.toHaveBeenCalled();
    });

    it('closes create folder dialog via Escape key', async () => {
        mockUseFile.mockReturnValue(createFileContext());
        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'NEW_FOLDER' }));
        expect(screen.getByRole('dialog')).toBeInTheDocument();

        fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Escape' });
        await waitFor(() => {
            expect(screen.queryByRole('dialog', { name: 'NEW_FOLDER' })).not.toBeInTheDocument();
        });
    });

    it('opens move folder picker dialog', () => {
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 7,
                    name: 'movie.mp4',
                    path: '/media/movie.mp4',
                    parent_path: '/media',
                    type: FileType.File,
                },
            })
        );
        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'MOVE' }));
        expect(screen.getByRole('dialog', { name: 'FOLDER_PICKER' })).toBeInTheDocument();
    });

    it('opens copy folder picker dialog', () => {
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 7,
                    name: 'movie.mp4',
                    path: '/media/movie.mp4',
                    parent_path: '/media',
                    type: FileType.File,
                },
            })
        );
        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'COPY' }));
        expect(screen.getByRole('dialog', { name: 'FOLDER_PICKER' })).toBeInTheDocument();
    });

    it('closes rename dialog via Escape key', async () => {
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 7,
                    name: 'movie.mp4',
                    path: '/media/movie.mp4',
                    parent_path: '/media',
                    type: FileType.File,
                },
            })
        );
        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'RENAME' }));
        expect(screen.getByRole('dialog')).toBeInTheDocument();

        fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Escape' });
        await waitFor(() => {
            expect(screen.queryByRole('dialog', { name: 'RENAME' })).not.toBeInTheDocument();
        });
    });

    it('closes delete dialog via Escape key', async () => {
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 7,
                    name: 'movie.mp4',
                    path: '/media/movie.mp4',
                    parent_path: '/media',
                    type: FileType.File,
                },
            })
        );
        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'DELETE' }));
        expect(screen.getByRole('dialog')).toBeInTheDocument();

        fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Escape' });
        await waitFor(() => {
            expect(screen.queryByRole('dialog', { name: 'DELETE' })).not.toBeInTheDocument();
        });
    });

    it('downloads the selected file through a plain anchor to the download url', async () => {
        const clickSpy = jest
            .spyOn(HTMLAnchorElement.prototype, 'click')
            .mockImplementation(() => undefined);
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 7,
                    name: 'movie.mp4',
                    path: '/media/movie.mp4',
                    parent_path: '/media',
                    type: FileType.File,
                },
            })
        );

        render(<ActionBar />);
        fireEvent.click(screen.getByRole('button', { name: 'DOWNLOAD' }));

        await waitFor(() => expect(clickSpy).toHaveBeenCalledTimes(1));
        const clickedAnchor = clickSpy.mock.contexts[0] as HTMLAnchorElement;
        expect(clickedAnchor.href).toContain('/api/v1/files/download/7');
        expect(clickedAnchor.download).toBe('movie.mp4');
        clickSpy.mockRestore();
    });

    it('offers the download action for folders too', async () => {
        const clickSpy = jest
            .spyOn(HTMLAnchorElement.prototype, 'click')
            .mockImplementation(() => undefined);
        mockUseFile.mockReturnValue(
            createFileContext({
                selectedItem: {
                    id: 12,
                    name: 'Photos',
                    path: '/media/Photos',
                    parent_path: '/media',
                    type: FileType.Directory,
                },
            })
        );

        render(<ActionBar />);
        fireEvent.click(screen.getByRole('button', { name: 'DOWNLOAD' }));

        await waitFor(() => expect(clickSpy).toHaveBeenCalled());
        const clickedAnchor = clickSpy.mock.contexts[0] as HTMLAnchorElement;
        expect(clickedAnchor.href).toContain('/api/v1/files/download/12');
        clickSpy.mockRestore();
    });

    it('hides the download action when nothing is selected', () => {
        mockUseFile.mockReturnValue(createFileContext());

        render(<ActionBar />);

        expect(screen.queryByRole('button', { name: 'DOWNLOAD' })).not.toBeInTheDocument();
    });

    it('reindexes from the more actions menu instead of a primary button', () => {
        const reindexOpenedFolder = jest.fn();
        mockUseFile.mockReturnValue(createFileContext({ reindexOpenedFolder }));

        render(<ActionBar />);

        expect(screen.queryByRole('button', { name: 'FILES_REINDEX_FOLDER' })).toBeNull();
        fireEvent.click(screen.getByRole('button', { name: 'FILES_MORE_ACTIONS' }));
        fireEvent.click(screen.getByRole('menuitem', { name: 'FILES_REINDEX_FOLDER' }));

        expect(reindexOpenedFolder).toHaveBeenCalledTimes(1);
    });

    it('disables the reindex entry while the job runs', () => {
        mockUseFile.mockReturnValue(createFileContext({ isReindexing: true }));

        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'FILES_MORE_ACTIONS' }));
        const runningEntry = screen.getByRole('menuitem', {
            name: 'FILES_REINDEX_FOLDER_RUNNING 0%',
        });

        expect(runningEntry).toHaveAttribute('aria-disabled', 'true');
    });

    it('shows the rounded progress percent on the reindex entry while the job runs', () => {
        mockUseFile.mockReturnValue(
            createFileContext({ isReindexing: true, reindexProgressPercent: 41.6 })
        );

        render(<ActionBar />);

        fireEvent.click(screen.getByRole('button', { name: 'FILES_MORE_ACTIONS' }));

        expect(
            screen.getByRole('menuitem', { name: 'FILES_REINDEX_FOLDER_RUNNING 42%' })
        ).toBeInTheDocument();
    });

    it('hides the reindex entry when no folder is open', () => {
        mockUseFile.mockReturnValue(createFileContext({ canReindexOpenedFolder: false }));

        render(<ActionBar />);

        expect(screen.queryByRole('button', { name: 'FILES_MORE_ACTIONS' })).toBeNull();
        expect(screen.queryByRole('menuitem', { name: 'FILES_REINDEX_FOLDER' })).toBeNull();
    });

    describe('responsive layout', () => {
        const openedFolder = {
            id: 12,
            name: 'Photos',
            path: '/media/Photos',
            parent_path: '/media',
            type: FileType.Directory,
        };

        const setViewportWidth = (viewportWidth: number) => {
            Object.defineProperty(window, 'matchMedia', {
                configurable: true,
                writable: true,
                value: (query: string) => {
                    const maxWidth = Number(/max-width:\s*([\d.]+)px/.exec(query)?.[1] ?? NaN);
                    return {
                        matches: viewportWidth <= maxWidth,
                        media: query,
                        onchange: null,
                        addListener: jest.fn(),
                        removeListener: jest.fn(),
                        addEventListener: jest.fn(),
                        removeEventListener: jest.fn(),
                        dispatchEvent: jest.fn(),
                    };
                },
            });
        };

        afterEach(() => {
            Reflect.deleteProperty(window, 'matchMedia');
        });

        it('keeps text labels and inline item actions on wide screens', () => {
            setViewportWidth(1280);
            mockUseFile.mockReturnValue(createFileContext({ selectedItem: openedFolder }));

            render(<ActionBar />);

            expect(screen.getByText('UPLOAD_FILE')).toBeInTheDocument();
            expect(screen.getByRole('button', { name: 'MOVE' })).toBeInTheDocument();
        });

        it('turns buttons into icon-only controls with accessible names below md', () => {
            setViewportWidth(768);
            mockUseFile.mockReturnValue(createFileContext({ selectedItem: openedFolder }));

            render(<ActionBar />);

            expect(screen.queryByText('UPLOAD_FILE')).toBeNull();
            expect(screen.getByRole('button', { name: 'UPLOAD_FILE' })).toBeInTheDocument();
            expect(screen.getByRole('button', { name: 'NEW_FOLDER' })).toBeInTheDocument();
            expect(screen.getByRole('button', { name: 'MOVE' })).toBeInTheDocument();
        });

        it('collapses item actions into the more actions menu below sm', () => {
            setViewportWidth(360);
            mockUseFile.mockReturnValue(createFileContext({ selectedItem: openedFolder }));

            render(<ActionBar />);

            expect(screen.getByRole('button', { name: 'UPLOAD_FILE' })).toBeInTheDocument();
            expect(screen.getByRole('button', { name: 'FILES_UPLOAD_FOLDER' })).toBeInTheDocument();
            expect(screen.getByRole('button', { name: 'NEW_FOLDER' })).toBeInTheDocument();
            expect(screen.queryByRole('button', { name: 'MOVE' })).toBeNull();

            fireEvent.click(screen.getByRole('button', { name: 'FILES_MORE_ACTIONS' }));

            ['MOVE', 'COPY', 'RENAME', 'DELETE', 'DOWNLOAD', 'FILES_REINDEX_FOLDER'].forEach(
                (menuLabel) => {
                    expect(screen.getByRole('menuitem', { name: menuLabel })).toBeInTheDocument();
                }
            );
        });

        it('runs an item action chosen from the collapsed menu', () => {
            setViewportWidth(360);
            mockUseFile.mockReturnValue(createFileContext({ selectedItem: openedFolder }));

            render(<ActionBar />);
            fireEvent.click(screen.getByRole('button', { name: 'FILES_MORE_ACTIONS' }));
            fireEvent.click(screen.getByRole('menuitem', { name: 'MOVE' }));

            expect(screen.getByRole('button', { name: 'CONFIRM_PICKER' })).toBeInTheDocument();
        });
    });

    describe('details action', () => {
        const DetailsProbe = () => {
            const { explicitTarget } = useFileDetails();
            return <span data-testid="details-target">{explicitTarget?.name ?? 'none'}</span>;
        };

        const openedFolder = {
            id: 3,
            name: 'photos',
            path: '/media/photos',
            parent_path: '/media',
            type: FileType.Directory,
        };

        it('has no details action without a details panel', () => {
            mockUseFile.mockReturnValue(
                createFileContext({ selectedItem: openedFolder, fileListFilter: 'all' })
            );

            render(<ActionBar />);

            expect(screen.queryByRole('button', { name: 'FILES_DETAILS' })).toBeNull();
        });

        it('opens the details of the opened folder', () => {
            mockUseFile.mockReturnValue(
                createFileContext({ selectedItem: openedFolder, fileListFilter: 'all' })
            );

            render(
                <FileDetailsProvider>
                    <DetailsProbe />
                    <ActionBar />
                </FileDetailsProvider>
            );
            expect(screen.getByTestId('details-target')).toHaveTextContent('none');

            fireEvent.click(screen.getByRole('button', { name: 'FILES_DETAILS' }));

            expect(screen.getByTestId('details-target')).toHaveTextContent('photos');
        });
    });
});
