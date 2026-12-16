import { emptyOptionalDate } from '@/shared/utils/readOptionalDate';
import { render, screen, act, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { FileType } from '@/utils';
import {
    addChildrenToTree,
    extractFilePath,
    findItemInTree,
    findTrailByIdInTree,
} from './fileProviderUtils';
import { buildFilesUrl } from '@/app/routes';
import type { FileData, FileContextType, PaginationResponse } from './fileContext';
import { buildServerPage } from '@/shared/test/buildServerPage';

// --- mocks ---

const mockNavigate = jest.fn();
let mockPathname = '/files';

jest.mock('react-router-dom', () => ({
    ...jest.requireActual('react-router-dom'),
    useLocation: () => ({
        pathname: mockPathname,
        search: '',
        hash: '',
        state: null,
        key: 'default',
    }),
    useNavigate: () => mockNavigate,
}));

const mockGetFileByPath = jest.fn<Promise<FileData | null>, [string]>();
const mockGetFilesTree = jest.fn<Promise<PaginationResponse>, [any]>();
const mockGetStarredFiles = jest.fn<Promise<PaginationResponse>, [any]>();
const mockGetRecentlyAccessedFiles = jest.fn<Promise<PaginationResponse>, [any]>();
const mockGetRecentlyChangedFiles = jest.fn<Promise<PaginationResponse>, [any]>();
const mockGetRecentAccessByFileId = jest.fn<Promise<any[]>, [number]>();
const mockSetFileStarred = jest.fn<
    Promise<{ id: number; starred: boolean }>,
    [number, boolean]
>();
const mockSetFilesStarred = jest.fn<
    Promise<{ starred: boolean; updated_ids: number[]; not_found_ids: number[] }>,
    [number[], boolean]
>();
const mockEnqueueSnackbar = jest.fn();
const mockStartReindex = jest.fn();
let mockOnReindexFinished: (() => void) | undefined;
const mockCreateFolder = jest.fn<Promise<void>, [string, number?]>();
const mockMoveFile = jest.fn<Promise<string | void>, [number, number?, string?]>();
const mockCopyFile = jest.fn<Promise<void>, [number, number?, string?, string?]>();
const mockRenameFile = jest.fn<Promise<string | void>, [number, string]>();
const mockDeleteFile = jest.fn<Promise<void>, [number, boolean?]>();

jest.mock('@/service/files', () => ({
    getFileByPath: mockGetFileByPath,
    getFilesTree: mockGetFilesTree,
    getStarredFiles: mockGetStarredFiles,
    getRecentlyAccessedFiles: mockGetRecentlyAccessedFiles,
    getRecentlyChangedFiles: mockGetRecentlyChangedFiles,
    getRecentAccessByFileId: mockGetRecentAccessByFileId,
    setFileStarred: mockSetFileStarred,
    setFilesStarred: mockSetFilesStarred,
    createFolder: mockCreateFolder,
    moveFile: mockMoveFile,
    copyFile: mockCopyFile,
    renameFile: mockRenameFile,
    deleteFile: mockDeleteFile,
}));

jest.mock('@/shared/hooks/useReindexJob', () => ({
    __esModule: true,
    default: ({ onFinished }: { onFinished: () => void }) => {
        mockOnReindexFinished = onFinished;
        return { start: mockStartReindex, isRunning: false };
    },
}));

jest.mock('notistack', () => ({
    useSnackbar: () => ({ enqueueSnackbar: mockEnqueueSnackbar }),
}));

// Capture context from the provider
let capturedContext: FileContextType | null = null;

function ContextCapture() {
    const { useFile } = require('./fileContext');
    capturedContext = useFile();
    return <div data-testid="context-ready">ready</div>;
}

// helpers
const createNode = (
    id: number,
    overrides?: Partial<FileData>,
    children?: FileData[]
): FileData => ({
    id,
    name: `node-${id}`,
    path: `/node-${id}`,
    parent_path: '/',
    type: 1,
    format: 'folder',
    size: 0,
    updated_at: '',
    created_at: '',
    deleted_at: emptyOptionalDate,
    last_interaction: emptyOptionalDate,
    last_backup: emptyOptionalDate,
    check_sum: '',
    directory_content_count: 0,
    starred: false,
    file_children: children,
    ...overrides,
});

const makePaginationResponse = (
    items: FileData[],
    hasNext = false,
    page = 1
) => buildServerPage(items, { page, pageSize: 60, hasNext });

function createQueryClient() {
    return new QueryClient({
        defaultOptions: {
            queries: { retry: false, gcTime: 0 },
            mutations: { retry: false },
        },
    });
}

function renderProvider(queryClient?: QueryClient) {
    const qc = queryClient ?? createQueryClient();
    const FileProvider = require('./index').default;

    return render(
        <QueryClientProvider client={qc}>
            <FileProvider>
                <ContextCapture />
            </FileProvider>
        </QueryClientProvider>
    );
}

// ========== UTILITY TESTS ==========

describe('fileProvider utilities', () => {
    it('extracts paths from the file route', () => {
        expect(extractFilePath('/files')).toBe('');
        expect(extractFilePath('/files/')).toBe('');
        expect(extractFilePath('/files/docs/new')).toBe('/docs/new');
        expect(extractFilePath('/other')).toBe('');
        expect(extractFilePath('/favorites')).toBe('');
        expect(extractFilePath('/favorites/')).toBe('');
        expect(extractFilePath('/favorites/a/b')).toBe('/a/b');
        expect(extractFilePath('/favorites/my%20folder')).toBe('/my folder');
        expect(extractFilePath('/filesystem')).toBe('');
    });

    it('builds encoded file URLs', () => {
        expect(buildFilesUrl('docs/new')).toBe('/files/docs/new');
        expect(buildFilesUrl('folder name/file')).toBe('/files/folder%20name/file');
        expect(buildFilesUrl('')).toBe('/files');
    });

    it('finds items in nested trees', () => {
        const tree: FileData[] = [
            createNode(1, {}, [createNode(2), createNode(3, {}, [createNode(4)])]),
            createNode(5),
        ];

        expect(findItemInTree(tree, 3)?.id).toBe(3);
        expect(findItemInTree(tree, 4)?.id).toBe(4);
        expect(findItemInTree(tree, 99)).toBeNull();
    });

    it('returns null when itemId is null or 0', () => {
        const tree: FileData[] = [createNode(1)];
        expect(findItemInTree(tree, null)).toBeNull();
        expect(findItemInTree(tree, 0)).toBeNull();
    });

    it('returns null when children exist but target is not found in them', () => {
        // This exercises the branch where file_children exists and has items,
        // but findItemInTree recurse returns null (itemChildren is falsy)
        const tree: FileData[] = [
            createNode(1, {}, [createNode(2), createNode(3)]),
            createNode(4, {}, [createNode(5)]),
        ];
        expect(findItemInTree(tree, 99)).toBeNull();
    });

    it('skips children search when file_children is empty', () => {
        const tree: FileData[] = [createNode(1, {}, [])];
        expect(findItemInTree(tree, 99)).toBeNull();
    });

    it('adds children to the correct parent node', () => {
        const tree: FileData[] = [createNode(1), createNode(2)];
        const updated = addChildrenToTree(tree, 2, [createNode(6)]);
        expect(updated[1]?.file_children?.[0]?.id).toBe(6);
    });

    it('recurses into children when adding to a deeply nested parent', () => {
        const tree: FileData[] = [createNode(1, {}, [createNode(2, {}, [createNode(3)])])];
        const updated = addChildrenToTree(tree, 3, [createNode(10)]);
        expect(updated[0]?.file_children?.[0]?.file_children?.[0]?.file_children?.[0]?.id).toBe(
            10
        );
    });

    it('returns the node unchanged when parentId does not match and no children', () => {
        const tree: FileData[] = [createNode(1), createNode(2)];
        const updated = addChildrenToTree(tree, 99, [createNode(6)]);
        expect(updated[0]?.file_children).toBeUndefined();
        expect(updated[1]?.file_children).toBeUndefined();
    });

    it('builds the trail of nodes to a target id', () => {
        const nested = [createNode(1, {}, [createNode(2, {}, [createNode(3)])]), createNode(4)];
        const trail = findTrailByIdInTree(nested, 3);
        expect(trail?.map((node) => node.id)).toEqual([1, 2, 3]);
        expect(findTrailByIdInTree(nested, 99)).toBeNull();
    });

    it('returns single-element trail for a root node', () => {
        const nodes = [createNode(5)];
        const trail = findTrailByIdInTree(nodes, 5);
        expect(trail?.map((n) => n.id)).toEqual([5]);
    });

    it('decodes encoded path segments in extractFilePath', () => {
        expect(extractFilePath('/files/my%20folder/sub')).toBe('/my folder/sub');
    });

    it('buildFilesUrl handles leading slash correctly', () => {
        expect(buildFilesUrl('/docs/readme')).toBe('/files/docs/readme');
    });
});

// ========== useFile error test ==========

describe('useFile', () => {
    it('throws when used outside of FileProvider', () => {
        const { useFile } = require('./fileContext');
        const ErrorComponent = () => {
            useFile();
            return null;
        };
        expect(() => render(<ErrorComponent />)).toThrow(
            'useFile must be used within a FileProvider'
        );
    });
});

// ========== PROVIDER INTEGRATION TESTS ==========

describe('FileProvider', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        capturedContext = null;
        mockPathname = '/files';
        mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));
        mockGetStarredFiles.mockResolvedValue(makePaginationResponse([]));
        mockGetRecentlyAccessedFiles.mockResolvedValue(makePaginationResponse([]));
        mockGetRecentlyChangedFiles.mockResolvedValue(makePaginationResponse([]));
        mockGetRecentAccessByFileId.mockResolvedValue([]);
        mockGetFileByPath.mockResolvedValue(null);
        mockCreateFolder.mockResolvedValue(undefined);
        mockMoveFile.mockResolvedValue(undefined);
        mockCopyFile.mockResolvedValue(undefined);
        mockRenameFile.mockResolvedValue(undefined);
        mockDeleteFile.mockResolvedValue(undefined);
    });

    it('renders children and provides context at root path', async () => {
        renderProvider();
        await waitFor(() => expect(screen.getByTestId('context-ready')).toBeInTheDocument());
        expect(capturedContext).not.toBeNull();
        expect(capturedContext!.selectedItem).toBeNull();
        expect(capturedContext!.files).toEqual([]);
        expect(capturedContext!.expandedItems).toEqual([]);
    });

    it('fetches the file tree on mount at root', async () => {
        const items = [createNode(1), createNode(2)];
        mockGetFilesTree.mockResolvedValue(makePaginationResponse(items));

        renderProvider();
        await waitFor(() => expect(capturedContext!.files.length).toBe(2));
        expect(capturedContext!.files[0]?.id).toBe(1);
    });

    it('resolves selected item from URL path', async () => {
        mockPathname = '/files/docs';
        const resolved = createNode(10, { name: 'docs', path: '/docs', type: 1 });
        mockGetFileByPath.mockResolvedValue(resolved);
        const childItems = [
            createNode(20, { name: 'readme.txt', path: '/docs/readme.txt', type: 2 }),
        ];
        mockGetFilesTree.mockResolvedValue(makePaginationResponse(childItems));

        renderProvider();
        await waitFor(() => expect(capturedContext!.selectedItem).not.toBeNull());
        expect(mockGetFileByPath).toHaveBeenCalledWith('/docs');
    });

    it('does not call getFileByPath when at root', async () => {
        mockPathname = '/files';
        renderProvider();
        await waitFor(() => expect(screen.getByTestId('context-ready')).toBeInTheDocument());
        expect(mockGetFileByPath).not.toHaveBeenCalled();
    });

    it('handleSelectItem navigates to the file URL', async () => {
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());

        act(() => {
            capturedContext!.handleSelectItem(createNode(5, { path: '/my docs/report' }));
        });
        expect(mockNavigate).toHaveBeenCalledWith('/files/my%20docs/report');
    });

    it('handleSelectItem navigates to root when null', async () => {
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());

        act(() => {
            capturedContext!.handleSelectItem(null);
        });
        expect(mockNavigate).toHaveBeenCalledWith('/files');
    });

    describe('starred root listing', () => {
        const renderStarredRoot = async (items: FileData[]) => {
            mockGetStarredFiles.mockResolvedValue(makePaginationResponse(items));
            renderProvider();
            await waitFor(() => expect(capturedContext).not.toBeNull());
            act(() => {
                capturedContext!.setFileListFilter('starred');
            });
            await waitFor(() => expect(mockGetStarredFiles).toHaveBeenCalled());
        };

        beforeEach(() => {
            window.localStorage.clear();
        });

        it('asks the server for the default kind and sort', async () => {
            await renderStarredRoot([createNode(1, { starred: true })]);

            expect(mockGetStarredFiles).toHaveBeenLastCalledWith({
                page: 1,
                pageSize: 60,
                kind: 'all',
                sort: 'name',
            });
        });

        it('refetches from the server with the new kind instead of filtering locally', async () => {
            await renderStarredRoot([createNode(1, { starred: true })]);
            mockGetStarredFiles.mockResolvedValue(
                makePaginationResponse([createNode(2, { starred: true })])
            );

            act(() => {
                capturedContext!.setStarredKind('media');
            });

            await waitFor(() =>
                expect(mockGetStarredFiles).toHaveBeenLastCalledWith({
                    page: 1,
                    pageSize: 60,
                    kind: 'media',
                    sort: 'name',
                })
            );
            await waitFor(() => expect(capturedContext!.files.map((file) => file.id)).toEqual([2]));
        });

        it('refetches with the new sort and persists it', async () => {
            await renderStarredRoot([createNode(1, { starred: true })]);

            act(() => {
                capturedContext!.setStarredSort('starred_at');
            });

            await waitFor(() =>
                expect(mockGetStarredFiles).toHaveBeenLastCalledWith({
                    page: 1,
                    pageSize: 60,
                    kind: 'all',
                    sort: 'starred_at',
                })
            );
            expect(window.localStorage.getItem('kuranas.favorites.sort')).toBe('starred_at');
        });

        it('starts from the persisted sort', async () => {
            window.localStorage.setItem('kuranas.favorites.sort', 'starred_at');

            await renderStarredRoot([createNode(1, { starred: true })]);

            expect(capturedContext!.starredSort).toBe('starred_at');
            expect(mockGetStarredFiles).toHaveBeenLastCalledWith(
                expect.objectContaining({ sort: 'starred_at' })
            );
        });

        it('removes an unstarred item from the filtered root listing', async () => {
            await renderStarredRoot([
                createNode(1, { starred: true }),
                createNode(2, { starred: true }),
            ]);
            await waitFor(() => expect(capturedContext!.files).toHaveLength(2));
            mockSetFileStarred.mockReturnValue(new Promise(() => undefined));

            act(() => {
                capturedContext!.setStarredKind('folders');
            });
            await waitFor(() =>
                expect(mockGetStarredFiles).toHaveBeenLastCalledWith(
                    expect.objectContaining({ kind: 'folders' })
                )
            );
            await waitFor(() => expect(capturedContext!.files).toHaveLength(2));
            act(() => {
                capturedContext!.handleStarredItem(1);
            });

            await waitFor(() =>
                expect(capturedContext!.files.map((file) => file.id)).toEqual([2])
            );
        });
    });

    describe('handleStarredItem', () => {
        const renderWithStarredListing = async (isStarred: boolean) => {
            mockGetFilesTree.mockResolvedValue(
                makePaginationResponse([createNode(1, { starred: isStarred })])
            );
            renderProvider();
            await waitFor(() => expect(capturedContext!.files.length).toBe(1));
        };

        it('flips the star immediately, before the server answers', async () => {
            await renderWithStarredListing(false);
            mockSetFileStarred.mockReturnValue(new Promise(() => undefined));

            await act(async () => {
                capturedContext!.handleStarredItem(1);
            });

            expect(mockSetFileStarred).toHaveBeenCalledWith(1, true);
            await waitFor(() => expect(capturedContext!.files[0]?.starred).toBe(true));
        });

        it('unstars when the item is already starred', async () => {
            await renderWithStarredListing(true);
            mockSetFileStarred.mockReturnValue(new Promise(() => undefined));

            await act(async () => {
                capturedContext!.handleStarredItem(1);
            });

            expect(mockSetFileStarred).toHaveBeenCalledWith(1, false);
            await waitFor(() => expect(capturedContext!.files[0]?.starred).toBe(false));
        });

        it('keeps the server state after success', async () => {
            await renderWithStarredListing(false);
            mockSetFileStarred.mockResolvedValue({ id: 1, starred: true });
            mockGetFilesTree.mockResolvedValue(
                makePaginationResponse([createNode(1, { starred: true })])
            );

            await act(async () => {
                capturedContext!.handleStarredItem(1);
            });

            await waitFor(() => expect(capturedContext!.files[0]?.starred).toBe(true));
            expect(mockEnqueueSnackbar).not.toHaveBeenCalled();
        });

        it('rolls back and shows the server message on failure', async () => {
            await renderWithStarredListing(false);
            mockSetFileStarred.mockRejectedValue({
                response: { data: { error: 'Arquivo nao encontrado' } },
            });

            await act(async () => {
                capturedContext!.handleStarredItem(1);
            });

            await waitFor(() =>
                expect(mockEnqueueSnackbar).toHaveBeenCalledWith('Arquivo nao encontrado', {
                    variant: 'error',
                })
            );
            await waitFor(() => expect(capturedContext!.files[0]?.starred).toBe(false));
        });

        it('shows the i18n fallback when the failure has no body', async () => {
            await renderWithStarredListing(false);
            mockSetFileStarred.mockRejectedValue(new Error('network'));

            await act(async () => {
                capturedContext!.handleStarredItem(1);
            });

            await waitFor(() =>
                expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ERROR_FAVORITE_FAILED', {
                    variant: 'error',
                })
            );
            await waitFor(() => expect(capturedContext!.files[0]?.starred).toBe(false));
        });
    });

    describe('setFilesStarred', () => {
        const renderWithStarredListings = async (starredFlags: boolean[]) => {
            mockGetFilesTree.mockResolvedValue(
                makePaginationResponse(
                    starredFlags.map((isStarred, index) =>
                        createNode(index + 1, { starred: isStarred })
                    )
                )
            );
            const queryClient = createQueryClient();
            const invalidateSpy = jest.spyOn(queryClient, 'invalidateQueries');
            renderProvider(queryClient);
            await waitFor(() => expect(capturedContext!.files.length).toBe(starredFlags.length));
            return invalidateSpy;
        };

        it('stars every file at once, keeps the server state and refreshes the starred views', async () => {
            const invalidateSpy = await renderWithStarredListings([false, true, false]);
            mockSetFilesStarred.mockResolvedValue({
                starred: true,
                updated_ids: [1, 2, 3],
                not_found_ids: [],
            });
            mockGetFilesTree.mockResolvedValue(
                makePaginationResponse([1, 2, 3].map((id) => createNode(id, { starred: true })))
            );

            let updatedIds: number[] = [];
            await act(async () => {
                updatedIds = await capturedContext!.setFilesStarred([1, 2, 3], true);
            });

            expect(mockSetFilesStarred).toHaveBeenCalledWith([1, 2, 3], true);
            expect(updatedIds).toEqual([1, 2, 3]);
            await waitFor(() =>
                expect(capturedContext!.files.map((file) => file.starred)).toEqual([true, true, true])
            );
            expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['home', 'favorites'] });
        });

        it('shows the new state immediately, before the server answers', async () => {
            await renderWithStarredListings([false, false]);
            mockSetFilesStarred.mockReturnValue(new Promise(() => undefined));

            await act(async () => {
                void capturedContext!.setFilesStarred([1, 2], true);
            });

            await waitFor(() =>
                expect(capturedContext!.files.map((file) => file.starred)).toEqual([true, true])
            );
        });

        it('restores the items the server did not find', async () => {
            await renderWithStarredListings([false, false]);
            mockGetFilesTree.mockResolvedValue(
                makePaginationResponse([
                    createNode(1, { starred: true }),
                    createNode(2, { starred: false }),
                ])
            );
            mockSetFilesStarred.mockResolvedValue({
                starred: true,
                updated_ids: [1],
                not_found_ids: [2],
            });

            await act(async () => {
                await capturedContext!.setFilesStarred([1, 2], true);
            });

            await waitFor(() =>
                expect(capturedContext!.files.map((file) => file.starred)).toEqual([true, false])
            );
        });

        it('rolls back, rejects and still refreshes the starred views when the call fails', async () => {
            const invalidateSpy = await renderWithStarredListings([false, false]);
            mockSetFilesStarred.mockRejectedValue(new Error('network'));

            await act(async () => {
                await expect(capturedContext!.setFilesStarred([1, 2], true)).rejects.toThrow(
                    'network'
                );
            });

            await waitFor(() =>
                expect(capturedContext!.files.map((file) => file.starred)).toEqual([false, false])
            );
            expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['home', 'favorites'] });
            expect(mockEnqueueSnackbar).not.toHaveBeenCalled();
        });
    });

    it('createFolder calls service and refetches', async () => {
        mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());

        await act(async () => {
            await capturedContext!.createFolder('new-folder', 5);
        });
        expect(mockCreateFolder).toHaveBeenCalledWith('new-folder', 5);
    });

    it('deleteFile calls service and refetches', async () => {
        mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());

        await act(async () => {
            await capturedContext!.deleteFile(42);
        });
        expect(mockDeleteFile).toHaveBeenCalledWith(42, false);
    });

    it('deleteFile forwards the permanent flag to the service', async () => {
        mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());

        await act(async () => {
            await capturedContext!.deleteFile(42, true);
        });
        expect(mockDeleteFile).toHaveBeenCalledWith(42, true);
    });

    it('moveFile calls service with correct args', async () => {
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());

        await act(async () => {
            await capturedContext!.moveFile(1, 2, '/dest');
        });
        expect(mockMoveFile).toHaveBeenCalledWith(1, 2, '/dest');
    });

    it('copyFile calls service with correct args', async () => {
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());

        await act(async () => {
            await capturedContext!.copyFile(1, 2, '/dest', 'copy.txt');
        });
        expect(mockCopyFile).toHaveBeenCalledWith(1, 2, '/dest', 'copy.txt');
    });

    it('renameFile calls service with correct args', async () => {
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());

        await act(async () => {
            await capturedContext!.renameFile(5, 'new-name');
        });
        expect(mockRenameFile).toHaveBeenCalledWith(5, 'new-name');
    });

    describe('mutations on the opened item', () => {
        const openedFolder = createNode(7, {
            name: 'report',
            path: '/docs/report',
            parent_path: '/docs',
        });

        const renderWithOpenedFolder = async () => {
            mockPathname = '/files/docs/report';
            mockGetFileByPath.mockResolvedValue(openedFolder);
            mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));
            const queryClient = createQueryClient();
            const invalidateSpy = jest.spyOn(queryClient, 'invalidateQueries');
            const removeSpy = jest.spyOn(queryClient, 'removeQueries');
            renderProvider(queryClient);
            await waitFor(() => expect(capturedContext!.selectedItem?.id).toBe(7));
            mockNavigate.mockClear();
            return { invalidateSpy, removeSpy };
        };

        it('deleting the opened item navigates to its parent and drops its cached path', async () => {
            const { invalidateSpy, removeSpy } = await renderWithOpenedFolder();

            await act(async () => {
                await capturedContext!.deleteFile(7);
            });

            expect(mockNavigate).toHaveBeenCalledWith('/files/docs');
            expect(removeSpy).toHaveBeenCalledWith({ queryKey: ['files-path', '/docs/report'] });
            expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['files'] });
            expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['files-path'] });
        });

        it('deleting a top-level opened item navigates to the files root', async () => {
            mockPathname = '/files/report';
            mockGetFileByPath.mockResolvedValue({ ...openedFolder, path: '/report', parent_path: '/' });
            mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));
            renderProvider();
            await waitFor(() => expect(capturedContext!.selectedItem?.id).toBe(7));
            mockNavigate.mockClear();

            await act(async () => {
                await capturedContext!.deleteFile(7);
            });

            expect(mockNavigate).toHaveBeenCalledWith('/files');
        });

        it('deleting another item keeps the current location', async () => {
            const { removeSpy } = await renderWithOpenedFolder();

            await act(async () => {
                await capturedContext!.deleteFile(99);
            });

            expect(mockNavigate).not.toHaveBeenCalled();
            expect(removeSpy).not.toHaveBeenCalled();
        });

        it('renaming the opened item navigates to the path returned by the backend', async () => {
            const { removeSpy, invalidateSpy } = await renderWithOpenedFolder();
            mockRenameFile.mockResolvedValueOnce('/docs/renamed');

            await act(async () => {
                await capturedContext!.renameFile(7, 'renamed');
            });

            expect(mockNavigate).toHaveBeenCalledWith('/files/docs/renamed');
            expect(removeSpy).toHaveBeenCalledWith({ queryKey: ['files-path', '/docs/report'] });
            expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['files-path'] });
        });

        it('renaming the opened item computes the path when the backend omits it', async () => {
            await renderWithOpenedFolder();

            await act(async () => {
                await capturedContext!.renameFile(7, 'renamed');
            });

            expect(mockNavigate).toHaveBeenCalledWith('/files/docs/renamed');
        });

        it('renaming another item keeps the current location', async () => {
            await renderWithOpenedFolder();

            await act(async () => {
                await capturedContext!.renameFile(99, 'renamed');
            });

            expect(mockNavigate).not.toHaveBeenCalled();
        });

        it('moving the opened item navigates to the new path and drops the old cached path', async () => {
            const { removeSpy, invalidateSpy } = await renderWithOpenedFolder();
            mockMoveFile.mockResolvedValueOnce('/archive/report');

            await act(async () => {
                await capturedContext!.moveFile(7, 3, '/archive');
            });

            expect(mockNavigate).toHaveBeenCalledWith('/files/archive/report');
            expect(removeSpy).toHaveBeenCalledWith({ queryKey: ['files-path', '/docs/report'] });
            expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['files'] });
        });

        it('moving another item keeps the current location', async () => {
            await renderWithOpenedFolder();

            await act(async () => {
                await capturedContext!.moveFile(99, 3, '/archive');
            });

            expect(mockNavigate).not.toHaveBeenCalled();
        });
    });

    it('reindexOpenedFolder sends no request when no folder is open', async () => {
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());

        act(() => {
            capturedContext!.reindexOpenedFolder();
        });

        expect(capturedContext!.canReindexOpenedFolder).toBe(false);
        expect(mockStartReindex).not.toHaveBeenCalled();
    });

    it('reindexOpenedFolder sends no request when the opened item is a file', async () => {
        mockPathname = '/files/docs/report.pdf';
        mockGetFileByPath.mockResolvedValue(
            createNode(8, {
                type: FileType.File,
                name: 'report.pdf',
                path: '/docs/report.pdf',
                parent_path: '/docs',
            })
        );
        mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));
        renderProvider();
        await waitFor(() => expect(capturedContext!.selectedItem?.id).toBe(8));

        act(() => {
            capturedContext!.reindexOpenedFolder();
        });

        expect(capturedContext!.canReindexOpenedFolder).toBe(false);
        expect(mockStartReindex).not.toHaveBeenCalled();
    });

    it('reindexOpenedFolder requests the folder scope with the opened folder id', async () => {
        mockPathname = '/files/docs/report';
        mockGetFileByPath.mockResolvedValue(
            createNode(7, {
                type: FileType.Directory,
                name: 'report',
                path: '/docs/report',
                parent_path: '/docs',
            })
        );
        mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));
        renderProvider();
        await waitFor(() => expect(capturedContext!.selectedItem?.id).toBe(7));

        act(() => {
            capturedContext!.reindexOpenedFolder();
        });

        expect(capturedContext!.canReindexOpenedFolder).toBe(true);
        expect(mockStartReindex).toHaveBeenCalledWith({ scope: 'folder', folderId: 7 });
    });

    it('invalidates the indexed content views when the reindex job finishes', async () => {
        const queryClient = createQueryClient();
        const invalidateSpy = jest.spyOn(queryClient, 'invalidateQueries');
        renderProvider(queryClient);
        await waitFor(() => expect(capturedContext).not.toBeNull());
        invalidateSpy.mockClear();

        await act(async () => {
            mockOnReindexFinished?.();
        });

        expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['files'] });
        expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['images'] });
        expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['analytics'] });
    });

    it('setFileListFilter updates the filter state', async () => {
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());
        expect(capturedContext!.fileListFilter).toBe('all');

        act(() => {
            capturedContext!.setFileListFilter('starred');
        });
        await waitFor(() => expect(capturedContext!.fileListFilter).toBe('starred'));
    });

    it('lists starred files globally at the top of the starred view and paginates', async () => {
        mockGetStarredFiles.mockResolvedValueOnce(
            makePaginationResponse([createNode(7, { starred: true })], true, 1)
        );
        mockGetStarredFiles.mockResolvedValueOnce(
            makePaginationResponse([createNode(8, { starred: true })], false, 2)
        );
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());

        act(() => {
            capturedContext!.setFileListFilter('starred');
        });

        await waitFor(() => expect(capturedContext!.files.map((file) => file.id)).toEqual([7]));
        expect(mockGetStarredFiles).toHaveBeenCalledWith({
            page: 1,
            pageSize: 60,
            kind: 'all',
            sort: 'name',
        });
        expect(capturedContext!.hasNextPage).toBe(true);

        act(() => {
            capturedContext!.fetchNextPage();
        });

        await waitFor(() => expect(capturedContext!.files.map((file) => file.id)).toEqual([7, 8]));
        expect(mockGetStarredFiles).toHaveBeenLastCalledWith({
            page: 2,
            pageSize: 60,
            kind: 'all',
            sort: 'name',
        });
        expect(mockGetFilesTree).not.toHaveBeenCalledWith(
            expect.objectContaining({ category: 'starred' })
        );
    });

    it('lists recently accessed files globally at the top of the recent view', async () => {
        mockGetRecentlyAccessedFiles.mockResolvedValue(makePaginationResponse([createNode(9)]));
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());

        act(() => {
            capturedContext!.setFileListFilter('recent');
        });

        await waitFor(() => expect(capturedContext!.files.map((file) => file.id)).toEqual([9]));
        expect(mockGetRecentlyAccessedFiles).toHaveBeenCalledWith({ page: 1, pageSize: 60 });
    });

    it('lists recently changed files globally in the changed view', async () => {
        mockGetRecentlyChangedFiles.mockResolvedValue(makePaginationResponse([createNode(11)]));
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());

        act(() => {
            capturedContext!.setFileListFilter('changed');
        });

        await waitFor(() => expect(capturedContext!.files.map((file) => file.id)).toEqual([11]));
        expect(mockGetRecentlyChangedFiles).toHaveBeenCalledWith({ page: 1, pageSize: 60 });
    });

    it('resolves the opened folder from a favorites deep link and keeps navigation inside favorites', async () => {
        mockPathname = '/favorites/docs';
        mockGetFileByPath.mockResolvedValue(createNode(5, { path: '/docs' }));
        renderProvider();
        await waitFor(() => expect(capturedContext!.selectedItem).not.toBeNull());
        expect(mockGetFileByPath).toHaveBeenCalledWith('/docs');

        act(() => {
            capturedContext!.handleSelectItem(createNode(6, { path: '/docs/sub folder' }));
        });
        expect(mockNavigate).toHaveBeenCalledWith('/favorites/docs/sub%20folder');

        act(() => {
            capturedContext!.handleSelectItem(null);
        });
        expect(mockNavigate).toHaveBeenLastCalledWith('/favorites');
    });

    it('lists every child of a folder opened in the starred view instead of only starred ones', async () => {
        mockPathname = '/files/docs';
        mockGetFileByPath.mockResolvedValue(createNode(5, { path: '/docs' }));
        renderProvider();
        await waitFor(() => expect(capturedContext!.selectedItem).not.toBeNull());

        act(() => {
            capturedContext!.setFileListFilter('starred');
        });

        await waitFor(() =>
            expect(mockGetFilesTree).toHaveBeenCalledWith(
                expect.objectContaining({ category: 'all', fileParent: 5 })
            )
        );
        expect(mockGetStarredFiles).not.toHaveBeenCalled();
    });

    it('setFilesSort refetches the tree with the new sort params and persists the choice', async () => {
        window.localStorage.clear();
        renderProvider();
        await waitFor(() => expect(mockGetFilesTree).toHaveBeenCalled());
        expect(mockGetFilesTree.mock.calls[0]![0]).toMatchObject({
            sort: { key: 'name', order: 'asc' },
        });

        act(() => {
            capturedContext!.setFilesSort({ key: 'size', order: 'desc' });
        });

        await waitFor(() =>
            expect(mockGetFilesTree).toHaveBeenLastCalledWith(
                expect.objectContaining({ sort: { key: 'size', order: 'desc' } })
            )
        );
        expect(capturedContext!.filesSort).toEqual({ key: 'size', order: 'desc' });
        expect(window.localStorage.getItem('kuranas.files.sort')).toBe(
            JSON.stringify({ key: 'size', order: 'desc' })
        );
        window.localStorage.clear();
    });

    it('provides default status as pending initially', async () => {
        mockGetFilesTree.mockReturnValue(new Promise(() => {}));
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());
        expect(capturedContext!.status).toBe('pending');
    });

    it('status becomes success after data loads', async () => {
        mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));
        renderProvider();
        await waitFor(() => expect(capturedContext!.status).toBe('success'));
    });

    it('expandedItems is empty when no item is selected', async () => {
        mockPathname = '/files';
        mockGetFilesTree.mockResolvedValue(makePaginationResponse([createNode(1)]));

        renderProvider();
        await waitFor(() => expect(capturedContext!.files.length).toBe(1));
        expect(capturedContext!.expandedItems).toEqual([]);
    });

    it('expandedItems contains trail ids when selected item is in tree', async () => {
        // Build a tree at root that contains node 10 with child 20
        mockPathname = '/files';
        const rootTree = [
            createNode(10, { name: 'docs', path: '/docs', type: 1 }, [
                createNode(20, { name: 'sub', path: '/docs/sub', type: 1 }),
            ]),
        ];
        mockGetFilesTree.mockResolvedValue(makePaginationResponse(rootTree));
        mockGetFileByPath.mockResolvedValue(null);

        const qc = createQueryClient();
        const FileProvider = require('./index').default;

        const { rerender } = render(
            <QueryClientProvider client={qc}>
                <FileProvider>
                    <ContextCapture />
                </FileProvider>
            </QueryClientProvider>
        );

        // Wait for the tree to load at root
        await waitFor(() => expect(capturedContext!.files.length).toBe(1));
        expect(capturedContext!.files[0]?.id).toBe(10);

        // Now navigate to a child path - mock the path resolution
        mockPathname = '/files/docs/sub';
        mockGetFileByPath.mockResolvedValue(
            createNode(20, { name: 'sub', path: '/docs/sub', type: 1 })
        );
        mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));

        rerender(
            <QueryClientProvider client={qc}>
                <FileProvider>
                    <ContextCapture />
                </FileProvider>
            </QueryClientProvider>
        );

        await waitFor(() => {
            expect(capturedContext!.expandedItems).toContain(10);
            expect(capturedContext!.expandedItems).toContain(20);
        });
    });

    it('isLoadingAccessData is provided in context', async () => {
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());
        expect(typeof capturedContext!.isLoadingAccessData).toBe('boolean');
    });

    it('recentAccessFiles defaults to empty array', async () => {
        renderProvider();
        await waitFor(() => expect(capturedContext).not.toBeNull());
        expect(capturedContext!.recentAccessFiles).toEqual([]);
    });

    it('fetches recent access data when selected item is a file', async () => {
        mockPathname = '/files/readme.txt';
        // type: 2 = FileType.File
        const resolved = createNode(10, {
            name: 'readme.txt',
            path: '/readme.txt',
            type: 2,
        });
        mockGetFileByPath.mockResolvedValue(resolved);
        mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));
        const accessData = [
            {
                id: 1,
                ip_address: '127.0.0.1',
                file_id: 10,
                accessed_at: '2026-01-01',
            },
        ];
        mockGetRecentAccessByFileId.mockResolvedValue(accessData);

        renderProvider();
        await waitFor(() => expect(capturedContext!.recentAccessFiles.length).toBe(1));
        expect(mockGetRecentAccessByFileId).toHaveBeenCalledWith(10);
    });

    it('does not fetch recent access data when selected item is a directory', async () => {
        mockPathname = '/files/docs';
        // type: 1 = FileType.Directory
        const resolved = createNode(10, { name: 'docs', path: '/docs', type: 1 });
        mockGetFileByPath.mockResolvedValue(resolved);
        mockGetFilesTree.mockResolvedValue(makePaginationResponse([]));

        renderProvider();
        await waitFor(() => expect(capturedContext!.selectedItem).not.toBeNull());
        // Allow queries to settle
        await new Promise((r) => setTimeout(r, 100));
        expect(mockGetRecentAccessByFileId).not.toHaveBeenCalled();
    });

    it('supports pagination when hasNext is true', async () => {
        const firstPage = [createNode(1), createNode(2)];
        mockGetFilesTree.mockResolvedValueOnce(makePaginationResponse(firstPage, true, 1));

        renderProvider();
        await waitFor(() => expect(capturedContext!.files.length).toBe(2));
        // The infinite query should have been called once, and because hasNext=true
        // the getNextPageParam should return 2
        expect(mockGetFilesTree).toHaveBeenCalled();
    });

    it('builds effectiveSelectedItem with children from snapshot when item is a directory', async () => {
        mockPathname = '/files/docs';
        // type 1 = Directory
        const resolved = createNode(10, { name: 'docs', path: '/docs', type: 1 });
        mockGetFileByPath.mockResolvedValue(resolved);

        const childItems = [createNode(20), createNode(30)];
        mockGetFilesTree.mockResolvedValue(makePaginationResponse(childItems));

        renderProvider();
        await waitFor(() => {
            expect(capturedContext!.selectedItem).not.toBeNull();
            expect(capturedContext!.selectedItem!.file_children).toBeDefined();
            expect(capturedContext!.selectedItem!.file_children!.length).toBe(2);
        });
    });

    it('updates file tree when data has selected item with children', async () => {
        mockPathname = '/files/docs';
        const resolved = createNode(10, { name: 'docs', path: '/docs', type: 1 });
        mockGetFileByPath.mockResolvedValue(resolved);

        const childItems = [createNode(20, { name: 'file.txt', path: '/docs/file.txt' })];
        mockGetFilesTree.mockResolvedValue(makePaginationResponse(childItems));

        renderProvider();
        await waitFor(() => expect(capturedContext!.selectedItem).not.toBeNull());
        // The effective selected item should include children from the data
        expect(capturedContext!.selectedItem!.file_children).toBeDefined();
    });
});
