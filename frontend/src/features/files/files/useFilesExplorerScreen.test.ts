import { emptyOptionalDate } from '@/shared/utils/readOptionalDate';
import { renderHook, act } from '@testing-library/react';
import { FileType } from '@/utils';
import type { FileData } from '@/features/files/providers/fileProvider/fileContext';

const mockUseFile = jest.fn();
const mockT = jest.fn((key: string) => key);

jest.mock('@/features/files/providers/fileProvider/fileContext', () => ({
    __esModule: true,
    default: () => mockUseFile(),
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: mockT }),
}));

const mockUseFileAncestors = jest.fn();

jest.mock('@/features/files/providers/fileProvider/useFileAncestors', () => ({
    __esModule: true,
    default: (fileId: number | null) => mockUseFileAncestors(fileId),
}));

import useFilesExplorerScreen from './useFilesExplorerScreen';

const makeFile = (overrides: Partial<FileData> & { id: number; name: string }): FileData => ({
    path: `/${overrides.name}`,
    parent_path: '/',
    type: FileType.File,
    format: '',
    size: 0,
    updated_at: '',
    created_at: '',
    deleted_at: emptyOptionalDate,
    last_interaction: emptyOptionalDate,
    last_backup: emptyOptionalDate,
    check_sum: '',
    directory_content_count: 0,
    starred: false,
    ...overrides,
});

const rootDir = makeFile({
    id: 1,
    name: 'root',
    type: FileType.Directory,
    path: '/root',
    file_children: [
        makeFile({
            id: 2,
            name: 'child.txt',
            path: '/root/child.txt',
            parent_path: '/root',
        }),
    ],
});

describe('useFilesExplorerScreen', () => {
    beforeEach(() => {
        window.localStorage.clear();
        jest.clearAllMocks();
        mockUseFileAncestors.mockReturnValue({ data: undefined });
        mockUseFile.mockReturnValue({
            files: [rootDir],
            selectedItem: null,
            fileListFilter: 'all',
        });
    });

    it('returns FILES title when filter is all', () => {
        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.currentListTitle).toBe('FILES');
    });

    it('returns STARRED_FILES title when filter is starred', () => {
        mockUseFile.mockReturnValue({
            files: [rootDir],
            selectedItem: null,
            fileListFilter: 'starred',
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.currentListTitle).toBe('STARRED_FILES');
    });

    it('returns FILES_RECENTLY_OPENED title when filter is recent', () => {
        mockUseFile.mockReturnValue({
            files: [rootDir],
            selectedItem: null,
            fileListFilter: 'recent',
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.currentListTitle).toBe('FILES_RECENTLY_OPENED');
    });

    it('returns FILES_RECENTLY_CHANGED title when filter is changed', () => {
        mockUseFile.mockReturnValue({
            files: [rootDir],
            selectedItem: null,
            fileListFilter: 'changed',
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.currentListTitle).toBe('FILES_RECENTLY_CHANGED');
    });

    it('returns files as currentItems when no selectedItem', () => {
        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.breadcrumbSegments).toHaveLength(1);
        expect(result.current.breadcrumbSegments[0]?.isCurrent).toBe(true);
    });

    it('returns file_children when selectedItem is a directory', () => {
        mockUseFile.mockReturnValue({
            files: [rootDir],
            selectedItem: rootDir,
            fileListFilter: 'all',
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        // Breadcrumb should have root + the selected dir
        expect(result.current.breadcrumbSegments.length).toBeGreaterThanOrEqual(2);
    });

    it('returns empty array when selectedItem is a directory with no children', () => {
        const emptyDir = makeFile({
            id: 5,
            name: 'empty',
            type: FileType.Directory,
            path: '/empty',
            file_children: undefined,
        });

        mockUseFile.mockReturnValue({
            files: [emptyDir],
            selectedItem: emptyDir,
            fileListFilter: 'all',
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        // The itemCountLabel should show 0 items
        expect(result.current.itemCountLabel).toBe('0 ITENS');
    });

    it('uses the directory content count when more items exist than are loaded', () => {
        const largeDir = { ...rootDir, directory_content_count: 120 };
        mockUseFile.mockReturnValue({
            files: [largeDir],
            selectedItem: largeDir,
            fileListFilter: 'all',
            hasNextPage: true,
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.itemCountLabel).toBe('120 ITENS');
    });

    it('uses the singular label when the directory holds one item', () => {
        const singleDir = { ...rootDir, directory_content_count: 1 };
        mockUseFile.mockReturnValue({
            files: [singleDir],
            selectedItem: singleDir,
            fileListFilter: 'all',
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.itemCountLabel).toBe('1 ITEM');
    });

    it('falls back to the loaded length when the directory count is absent', () => {
        const { directory_content_count: _omitted, ...dirWithoutCount } = rootDir;
        mockUseFile.mockReturnValue({
            files: [dirWithoutCount],
            selectedItem: dirWithoutCount,
            fileListFilter: 'all',
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.itemCountLabel).toBe('1 ITEM');
    });

    it('marks the count as partial when more pages exist and no count is known', () => {
        mockUseFile.mockReturnValue({
            files: [rootDir],
            selectedItem: null,
            fileListFilter: 'all',
            hasNextPage: true,
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.itemCountLabel).toBe('1+ ITENS');
    });

    it('marks the count as partial when the known count is stale and more pages exist', () => {
        const staleDir = { ...rootDir, directory_content_count: 0, file_children: [rootDir] };
        mockUseFile.mockReturnValue({
            files: [staleDir],
            selectedItem: staleDir,
            fileListFilter: 'all',
            hasNextPage: true,
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.itemCountLabel).toBe('1+ ITENS');
    });

    it('returns empty array when selectedItem is a file', () => {
        const file = makeFile({
            id: 2,
            name: 'child.txt',
            type: FileType.File,
            path: '/root/child.txt',
            parent_path: '/root',
        });

        mockUseFile.mockReturnValue({
            files: [rootDir],
            selectedItem: file,
            fileListFilter: 'all',
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.itemCountLabel).toBe('0 ITENS');
        // contextLabel for a file should be parent_path
        expect(result.current.contextLabel).toBe('/root');
    });

    it('builds breadcrumb with fallback when trail is empty (item not in tree)', () => {
        const orphanFile = makeFile({
            id: 999,
            name: 'orphan.txt',
            type: FileType.File,
            path: '/somewhere/orphan.txt',
            parent_path: '/somewhere',
        });

        mockUseFile.mockReturnValue({
            files: [rootDir],
            selectedItem: orphanFile,
            fileListFilter: 'all',
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        // Should have root segment + fallback segment for orphan item
        expect(result.current.breadcrumbSegments).toHaveLength(2);
        expect(result.current.breadcrumbSegments[1]?.id).toBe(999);
        expect(result.current.breadcrumbSegments[1]?.label).toBe('orphan.txt');
        expect(result.current.breadcrumbSegments[1]?.isCurrent).toBe(true);
    });

    it('toggles mobileTreeOpen via openMobileTree and closeMobileTree', () => {
        const { result } = renderHook(() => useFilesExplorerScreen());

        expect(result.current.mobileTreeOpen).toBe(false);

        act(() => {
            result.current.openMobileTree();
        });
        expect(result.current.mobileTreeOpen).toBe(true);

        act(() => {
            result.current.closeMobileTree();
        });
        expect(result.current.mobileTreeOpen).toBe(false);
    });

    it('contextLabel uses currentListTitle when no selectedItem', () => {
        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.contextLabel).toBe('FILES');
    });

    it('contextLabel uses path for a directory selectedItem', () => {
        mockUseFile.mockReturnValue({
            files: [rootDir],
            selectedItem: rootDir,
            fileListFilter: 'all',
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.contextLabel).toBe('/root');
    });

    it('shows singular item label when count is 1', () => {
        const singleChildDir = makeFile({
            id: 10,
            name: 'single',
            type: FileType.Directory,
            path: '/single',
            file_children: [
                makeFile({
                    id: 11,
                    name: 'only.txt',
                    path: '/single/only.txt',
                    parent_path: '/single',
                }),
            ],
        });

        mockUseFile.mockReturnValue({
            files: [singleChildDir],
            selectedItem: singleChildDir,
            fileListFilter: 'all',
        });

        const { result } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.itemCountLabel).toBe('1 ITEM');
    });

    it('builds the breadcrumb from the loaded ancestors, dropping the primary root', () => {
        const deepFile = makeFile({
            id: 9,
            name: 'viagem',
            type: FileType.Directory,
            path: '/fotos/2024/viagem',
        });
        mockUseFile.mockReturnValue({ files: [], selectedItem: deepFile, fileListFilter: 'all' });
        mockUseFileAncestors.mockReturnValue({
            data: [
                { id: 1, name: 'main', path: '/', type: FileType.Directory },
                { id: 2, name: 'fotos', path: '/fotos', type: FileType.Directory },
                { id: 3, name: '2024', path: '/fotos/2024', type: FileType.Directory },
            ],
        });

        const { result } = renderHook(() => useFilesExplorerScreen());

        expect(mockUseFileAncestors).toHaveBeenCalledWith(9);
        expect(
            result.current.breadcrumbSegments.map((segment) => [segment.label, segment.isCurrent])
        ).toEqual([
            ['FILES', false],
            ['fotos', false],
            ['2024', false],
            ['viagem', true],
        ]);
        expect(result.current.breadcrumbSegments[2]?.path).toBe('/fotos/2024');
    });

    it('requests no ancestors when nothing is selected', () => {
        renderHook(() => useFilesExplorerScreen());

        expect(mockUseFileAncestors).toHaveBeenCalledWith(null);
    });

    it('defaults to the grid view and persists the chosen view mode', () => {
        const { result, unmount } = renderHook(() => useFilesExplorerScreen());
        expect(result.current.viewMode).toBe('grid');

        act(() => result.current.setViewMode('list'));
        expect(result.current.viewMode).toBe('list');
        unmount();

        const { result: reopened } = renderHook(() => useFilesExplorerScreen());
        expect(reopened.current.viewMode).toBe('list');
    });
});
