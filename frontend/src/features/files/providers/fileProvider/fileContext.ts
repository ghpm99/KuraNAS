import type { OptionalDate } from '@/shared/utils/readOptionalDate';
import { createContext, useContext } from 'react';
import type { Pagination } from '@/types/pagination';
import type { StarredKind, StarredSort } from '@/service/files';

export type FileData = {
    id: number;
    name: string;
    path: string;
    parent_path: string;
    type: number;
    format: string;
    size: number;
    updated_at: string;
    created_at: string;
    deleted_at: OptionalDate;
    last_interaction: OptionalDate;
    last_backup: OptionalDate;
    check_sum: string;
    directory_content_count: number;
    starred: boolean;
    tier?: string;
    file_children?: FileData[];
};

export type RecentAccessFile = {
    id: number;
    ip_address: string;
    file_id: number;
    accessed_at: string;
};

export type FilesSortKey = 'name' | 'size' | 'updated_at' | 'created_at';

export type FilesSortOrder = 'asc' | 'desc';

export type FilesSort = {
    key: FilesSortKey;
    order: FilesSortOrder;
};

export type FileContextType = {
    files: FileData[];
    recentAccessFiles: RecentAccessFile[];
    isLoadingAccessData: boolean;
    status: string;
    listingErrorMessage?: string;
    retryListing: () => void;
    browserRootPath: string;
    selectedItem: FileData | null;
    handleSelectItem: (item: FileData | null) => void;
    handleStarredItem: (itemId: number) => void;
    setFilesStarred: (fileIds: number[], isStarred: boolean) => Promise<number[]>;
    createFolder: (name: string, parentId?: number) => Promise<void>;
    moveFile: (
        sourceId: number,
        destinationFolderId?: number,
        destinationPath?: string
    ) => Promise<void>;
    copyFile: (
        sourceId: number,
        destinationFolderId?: number,
        destinationPath?: string,
        newName?: string
    ) => Promise<void>;
    renameFile: (id: number, newName: string) => Promise<void>;
    deleteFile: (id: number, permanent?: boolean) => Promise<void>;
    promoteFileToHot: (id: number) => Promise<void>;
    reindexOpenedFolder: () => void;
    canReindexOpenedFolder: boolean;
    isReindexing: boolean;
    reindexProgressPercent: number;
    fetchNextPage: () => void;
    hasNextPage: boolean;
    isFetchingNextPage: boolean;
    isFetchNextPageError: boolean;
    expandedItems: number[];
    fileListFilter: FileListCategoryType;
    setFileListFilter: (filter: FileListCategoryType) => void;
    filesSort: FilesSort;
    setFilesSort: (sort: FilesSort) => void;
    starredKind: StarredKind;
    setStarredKind: (kind: StarredKind) => void;
    starredSort: StarredSort;
    setStarredSort: (sort: StarredSort) => void;
};

export type PaginationResponse = Pagination<FileData>;

export type FileListCategoryType = 'all' | 'changed' | 'recent' | 'starred';

const FileContext = createContext<FileContextType | undefined>(undefined);

export const FileContextProvider = FileContext.Provider;

export const useFile = () => {
    const context = useContext(FileContext);
    if (!context) {
        throw new Error('useFile must be used within a FileProvider');
    }

    return context;
};

export default useFile;
