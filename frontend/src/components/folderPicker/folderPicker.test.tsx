import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import FolderPicker from './folderPicker';
import { buildServerPage } from '@/shared/test/buildServerPage';

const mockGetFilesTree = jest.fn();

jest.mock('@/service/files', () => ({
    getFilesTree: (...args: unknown[]) => mockGetFilesTree(...args),
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string) => {
            const map: Record<string, string> = {
                SELECT_DESTINATION: 'SELECT_DESTINATION',
                ROOT_FOLDER: 'ROOT_FOLDER',
                PATH: 'PATH',
                ACTION_CANCEL: 'ACTION_CANCEL',
                FOLDER_PICKER_MOVE_HERE: 'FOLDER_PICKER_MOVE_HERE',
                FOLDER_PICKER_COPY_HERE: 'FOLDER_PICKER_COPY_HERE',
                EMPTY_FILE_LIST: 'EMPTY_FILE_LIST',
                FOLDER_PICKER_LOAD_ERROR: 'FOLDER_PICKER_LOAD_ERROR',
                TRY_AGAIN: 'TRY_AGAIN',
            };
            return map[key] ?? key;
        },
    }),
}));

const makePaginationResponse = (
    items: Array<{ id: number; name: string; path: string; type: number }>,
    hasNext = false
) =>
    buildServerPage(
        items.map((item) => ({
            id: item.id,
            name: item.name,
            path: item.path,
            parent_path: '/',
            type: item.type,
            format: '',
            size: 0,
            updated_at: '',
            created_at: '',
            deleted_at: '',
            last_interaction: '',
            last_backup: '',
            check_sum: '',
            directory_content_count: 0,
            starred: false,
        })),
        { page: 1, pageSize: 50, hasNext }
    );

describe('FolderPicker', () => {
    const onClose = jest.fn();
    const onSelect = jest.fn();

    beforeEach(() => {
        jest.clearAllMocks();
        mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));
    });

    it('renders dialog with title when open', async () => {
        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);
        expect(screen.getByText('SELECT_DESTINATION')).toBeInTheDocument();
        expect(screen.getByText('ROOT_FOLDER')).toBeInTheDocument();
    });

    it('labels the confirm button after the move mode by default', () => {
        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);
        expect(screen.getByRole('button', { name: 'FOLDER_PICKER_MOVE_HERE' })).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'FOLDER_PICKER_COPY_HERE' })).toBeNull();
    });

    it('labels the confirm button after the copy mode', () => {
        render(<FolderPicker open mode="copy" onClose={onClose} onSelect={onSelect} />);
        expect(screen.getByRole('button', { name: 'FOLDER_PICKER_COPY_HERE' })).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'FOLDER_PICKER_MOVE_HERE' })).toBeNull();
    });

    it('labels the confirm button after the upload mode', () => {
        render(<FolderPicker open mode="upload" onClose={onClose} onSelect={onSelect} />);
        expect(
            screen.getByRole('button', { name: 'FOLDER_PICKER_UPLOAD_HERE' })
        ).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'FOLDER_PICKER_MOVE_HERE' })).toBeNull();
    });

    it('does not render dialog when closed', () => {
        render(<FolderPicker open={false} onClose={onClose} onSelect={onSelect} />);
        expect(screen.queryByText('SELECT_DESTINATION')).not.toBeInTheDocument();
    });

    it('asks the server for the first page of 50 folders of the root', async () => {
        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);

        await waitFor(() => {
            expect(mockGetFilesTree).toHaveBeenCalledWith({
                page: 1,
                pageSize: 50,
                fileParent: undefined,
                category: 'all',
            });
        });
    });

    it('fetches and displays folders', async () => {
        mockGetFilesTree.mockResolvedValue(
            makePaginationResponse([
                { id: 1, name: 'Documents', path: '/Documents', type: 1 },
                { id: 2, name: 'Photos', path: '/Photos', type: 1 },
                { id: 3, name: 'readme.txt', path: '/readme.txt', type: 2 },
            ])
        );

        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);

        await waitFor(() => {
            expect(screen.getByText('Documents')).toBeInTheDocument();
            expect(screen.getByText('Photos')).toBeInTheDocument();
        });
        expect(screen.queryByText('readme.txt')).not.toBeInTheDocument();
    });

    it('navigates into a folder and updates breadcrumbs', async () => {
        mockGetFilesTree
            .mockResolvedValueOnce(
                makePaginationResponse([
                    { id: 1, name: 'Documents', path: '/Documents', type: 1 },
                ])
            )
            .mockResolvedValueOnce(
                makePaginationResponse([
                    { id: 10, name: 'Sub', path: '/Documents/Sub', type: 1 },
                ])
            );

        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);

        await waitFor(() => expect(screen.getByText('Documents')).toBeInTheDocument());
        fireEvent.click(screen.getByText('Documents'));

        await waitFor(() => {
            expect(screen.getByText('Sub')).toBeInTheDocument();
        });
        expect(screen.getByText('Documents')).toBeInTheDocument();
        expect(screen.getByLabelText('PATH')).toHaveValue('/Documents');
    });

    it('navigates back via root breadcrumb', async () => {
        mockGetFilesTree
            .mockResolvedValueOnce(
                makePaginationResponse([
                    { id: 1, name: 'Docs', path: '/Docs', type: 1 },
                ])
            )
            .mockResolvedValueOnce(makePaginationResponse([]))
            .mockResolvedValueOnce(
                makePaginationResponse([
                    { id: 1, name: 'Docs', path: '/Docs', type: 1 },
                ])
            );

        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);
        await waitFor(() => expect(screen.getByText('Docs')).toBeInTheDocument());

        fireEvent.click(screen.getByText('Docs'));
        await waitFor(() => expect(screen.getByText('EMPTY_FILE_LIST')).toBeInTheDocument());

        fireEvent.click(screen.getByText('ROOT_FOLDER'));
        await waitFor(() => expect(screen.getByText('Docs')).toBeInTheDocument());
        expect(screen.getByLabelText('PATH')).toHaveValue('');
    });

    it('selects folder by id when a folder was navigated into', async () => {
        mockGetFilesTree
            .mockResolvedValueOnce(
                makePaginationResponse([
                    { id: 5, name: 'Target', path: '/Target', type: 1 },
                ])
            )
            .mockResolvedValueOnce(makePaginationResponse([]));

        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);
        await waitFor(() => expect(screen.getByText('Target')).toBeInTheDocument());

        fireEvent.click(screen.getByText('Target'));
        await waitFor(() => expect(screen.getByLabelText('PATH')).toHaveValue('/Target'));

        fireEvent.click(screen.getByRole('button', { name: 'FOLDER_PICKER_MOVE_HERE' }));
        expect(onSelect).toHaveBeenCalledWith({ folderId: 5 });
    });

    it('selects by path when user types a custom path', async () => {
        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);

        await waitFor(() => expect(screen.getByLabelText('PATH')).toBeInTheDocument());

        fireEvent.change(screen.getByLabelText('PATH'), {
            target: { value: '/new/custom/path' },
        });

        fireEvent.click(screen.getByRole('button', { name: 'FOLDER_PICKER_MOVE_HERE' }));
        expect(onSelect).toHaveBeenCalledWith({ path: '/new/custom/path' });
    });

    it('selects empty result when path is empty and no folder selected', async () => {
        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);

        await waitFor(() => expect(screen.getByLabelText('PATH')).toBeInTheDocument());

        fireEvent.click(screen.getByRole('button', { name: 'FOLDER_PICKER_MOVE_HERE' }));
        expect(onSelect).toHaveBeenCalledWith({});
    });

    it('calls onClose when cancel is clicked', async () => {
        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);

        fireEvent.click(screen.getByRole('button', { name: 'ACTION_CANCEL' }));
        expect(onClose).toHaveBeenCalled();
    });

    it('clears selected folder when user edits the path input', async () => {
        mockGetFilesTree
            .mockResolvedValueOnce(
                makePaginationResponse([
                    { id: 5, name: 'Target', path: '/Target', type: 1 },
                ])
            )
            .mockResolvedValueOnce(makePaginationResponse([]));

        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);
        await waitFor(() => expect(screen.getByText('Target')).toBeInTheDocument());

        fireEvent.click(screen.getByText('Target'));
        await waitFor(() => expect(screen.getByLabelText('PATH')).toHaveValue('/Target'));

        fireEvent.change(screen.getByLabelText('PATH'), {
            target: { value: '/Target/new-sub' },
        });

        fireEvent.click(screen.getByRole('button', { name: 'FOLDER_PICKER_MOVE_HERE' }));
        expect(onSelect).toHaveBeenCalledWith({ path: '/Target/new-sub' });
    });

    it('shows empty state when no folders exist', async () => {
        mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));

        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);

        await waitFor(() => {
            expect(screen.getByText('EMPTY_FILE_LIST')).toBeInTheDocument();
        });
    });

    it('shows the error state instead of the empty state when the first page fails', async () => {
        mockGetFilesTree.mockRejectedValue(new Error('API error'));

        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);

        await waitFor(() => expect(screen.getByText('FOLDER_PICKER_LOAD_ERROR')).toBeInTheDocument());
        expect(screen.queryByText('EMPTY_FILE_LIST')).not.toBeInTheDocument();
    });

    it('retries the first page after it failed', async () => {
        mockGetFilesTree
            .mockRejectedValueOnce(new Error('API error'))
            .mockResolvedValueOnce(
                makePaginationResponse([{ id: 1, name: 'Alpha', path: '/Alpha', type: 1 }])
            );

        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);
        await waitFor(() => expect(screen.getByText('FOLDER_PICKER_LOAD_ERROR')).toBeInTheDocument());

        fireEvent.click(screen.getByRole('button', { name: 'TRY_AGAIN' }));

        await waitFor(() => expect(screen.getByText('Alpha')).toBeInTheDocument());
        expect(screen.queryByText('FOLDER_PICKER_LOAD_ERROR')).not.toBeInTheDocument();
        expect(mockGetFilesTree).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1 }));
    });

    it('resets state when reopened', async () => {
        mockGetFilesTree
            .mockResolvedValueOnce(
                makePaginationResponse([
                    { id: 1, name: 'Docs', path: '/Docs', type: 1 },
                ])
            )
            .mockResolvedValueOnce(makePaginationResponse([]))
            .mockResolvedValueOnce(
                makePaginationResponse([
                    { id: 1, name: 'Docs', path: '/Docs', type: 1 },
                ])
            );

        const { rerender } = render(
            <FolderPicker open onClose={onClose} onSelect={onSelect} />
        );

        await waitFor(() => expect(screen.getByText('Docs')).toBeInTheDocument());
        fireEvent.click(screen.getByText('Docs'));
        await waitFor(() => expect(screen.getByLabelText('PATH')).toHaveValue('/Docs'));

        rerender(<FolderPicker open={false} onClose={onClose} onSelect={onSelect} />);
        rerender(<FolderPicker open onClose={onClose} onSelect={onSelect} />);

        await waitFor(() => {
            expect(screen.getByLabelText('PATH')).toHaveValue('');
        });
    });

    it('loads the next page of folders and appends it to the list', async () => {
        const firstPage = makePaginationResponse([{ id: 1, name: 'Alpha', path: '/Alpha', type: 1 }], true);
        mockGetFilesTree
            .mockResolvedValueOnce(firstPage)
            .mockResolvedValueOnce(
                makePaginationResponse([{ id: 2, name: 'Beta', path: '/Beta', type: 1 }])
            );

        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);
        await waitFor(() => expect(screen.getByText('Alpha')).toBeInTheDocument());

        fireEvent.click(screen.getByRole('button', { name: 'LOAD_MORE' }));

        await waitFor(() => expect(screen.getByText('Beta')).toBeInTheDocument());
        expect(screen.getByText('Alpha')).toBeInTheDocument();
        expect(mockGetFilesTree).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }));
        expect(screen.queryByRole('button', { name: 'LOAD_MORE' })).not.toBeInTheDocument();
    });

    it('keeps the loaded folders and retries only the failed page when the next page fails', async () => {
        const firstPage = makePaginationResponse([{ id: 1, name: 'Alpha', path: '/Alpha', type: 1 }], true);
        mockGetFilesTree
            .mockResolvedValueOnce(firstPage)
            .mockRejectedValueOnce(new Error('fail'))
            .mockResolvedValueOnce(
                makePaginationResponse([{ id: 2, name: 'Beta', path: '/Beta', type: 1 }])
            );

        render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);
        await waitFor(() => expect(screen.getByText('Alpha')).toBeInTheDocument());

        fireEvent.click(screen.getByRole('button', { name: 'LOAD_MORE' }));

        await waitFor(() => expect(screen.getByText('FOLDER_PICKER_LOAD_ERROR')).toBeInTheDocument());
        expect(screen.getByText('Alpha')).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'LOAD_MORE' })).not.toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'TRY_AGAIN' }));

        await waitFor(() => expect(screen.getByText('Beta')).toBeInTheDocument());
        expect(screen.getByText('Alpha')).toBeInTheDocument();
        expect(screen.queryByText('FOLDER_PICKER_LOAD_ERROR')).not.toBeInTheDocument();
        expect(mockGetFilesTree).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }));
    });

    describe('server error message', () => {
        const serverError = (message: string) => ({ response: { data: { error: message } } });

        it('shows the server message next to the title when the first page fails', async () => {
            mockGetFilesTree.mockRejectedValue(serverError('mensagem do servidor'));

            render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);

            await waitFor(() => expect(screen.getByText('FOLDER_PICKER_LOAD_ERROR')).toBeInTheDocument());
            expect(screen.getByText('mensagem do servidor')).toBeInTheDocument();
        });

        it('shows the server message below the folders when the next page fails', async () => {
            mockGetFilesTree
                .mockResolvedValueOnce(
                    makePaginationResponse([{ id: 1, name: 'Alpha', path: '/Alpha', type: 1 }], true)
                )
                .mockRejectedValueOnce(serverError('mensagem do servidor'));

            render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);
            await waitFor(() => expect(screen.getByText('Alpha')).toBeInTheDocument());
            fireEvent.click(screen.getByRole('button', { name: 'LOAD_MORE' }));

            await waitFor(() => expect(screen.getByText('mensagem do servidor')).toBeInTheDocument());
            expect(screen.getByText('Alpha')).toBeInTheDocument();
        });

        it('clears the server message when the retry succeeds', async () => {
            mockGetFilesTree
                .mockRejectedValueOnce(serverError('mensagem do servidor'))
                .mockResolvedValueOnce(
                    makePaginationResponse([{ id: 1, name: 'Alpha', path: '/Alpha', type: 1 }])
                );

            render(<FolderPicker open onClose={onClose} onSelect={onSelect} />);
            await waitFor(() => expect(screen.getByText('mensagem do servidor')).toBeInTheDocument());
            fireEvent.click(screen.getByRole('button', { name: 'TRY_AGAIN' }));

            await waitFor(() => expect(screen.getByText('Alpha')).toBeInTheDocument());
            expect(screen.queryByText('mensagem do servidor')).not.toBeInTheDocument();
        });
    });
});
