import type {
    FileData,
    FilesSort,
    FileListCategoryType,
    PaginationResponse as FilePaginationResponse,
    RecentAccessFile,
} from '@/features/files/providers/fileProvider/fileContext';
import type { FileSearchRefinements } from '@/types/fileSearch';
import type { FileAncestor } from '@/types/fileAncestor';
import type { FileLocation } from '@/types/fileLocation';
import type { FolderStats } from '@/types/folderStats';
import { apiBase } from '.';
import { getApiV1BaseUrl } from './apiUrl';

type FilesTreeParams = {
    page: number;
    pageSize: number;
    fileParent?: number;
    category: FileListCategoryType;
    sort?: FilesSort;
};

export const getFilesTree = async ({
    page,
    pageSize,
    fileParent,
    category,
    sort,
}: FilesTreeParams): Promise<FilePaginationResponse> => {
    const response = await apiBase.get<FilePaginationResponse>('/files/tree', {
        params: {
            page,
            page_size: pageSize,
            file_parent: fileParent,
            category,
            sort: sort?.key,
            order: sort?.order,
        },
    });
    return response.data;
};

type SearchFilesParams = {
    q: string;
    parentId?: number;
    recursive?: boolean;
    page: number;
    pageSize: number;
    refinements?: FileSearchRefinements;
};

const repeatedKeysSerializer = { indexes: null };

export const searchFiles = async ({
    q,
    parentId,
    recursive,
    page,
    pageSize,
    refinements = {},
}: SearchFilesParams): Promise<FilePaginationResponse> => {
    const response = await apiBase.get<FilePaginationResponse>('/files/search', {
        params: {
            q,
            parent_id: parentId,
            recursive,
            page,
            page_size: pageSize,
            kind: refinements.kinds,
            modified_from: refinements.modifiedFrom,
            modified_to: refinements.modifiedTo,
            min_size: refinements.minSize,
            max_size: refinements.maxSize,
            tier: refinements.tier,
            starred: refinements.starred,
            sort: refinements.sort,
            order: refinements.order,
        },
        paramsSerializer: repeatedKeysSerializer,
    });
    return response.data;
};

type FilesPageParams = {
    page: number;
    pageSize: number;
};

export const getLargestFilesPage = async ({
    page,
    pageSize,
}: FilesPageParams): Promise<FilePaginationResponse> => {
    const response = await apiBase.get<FilePaginationResponse>('/files/top-files-by-size', {
        params: { page, page_size: pageSize },
    });
    return response.data;
};

export type StarredKind = 'all' | 'folders' | 'files' | 'media';
export type StarredSort = 'name' | 'starred_at';

export type StarredFilesParams = FilesPageParams & {
    kind?: StarredKind;
    sort?: StarredSort;
};

export type StarredCounts = {
    total: number;
    folders: number;
    files: number;
    media: number;
};

export const getStarredFiles = async ({
    page,
    pageSize,
    kind,
    sort,
}: StarredFilesParams): Promise<FilePaginationResponse> => {
    const response = await apiBase.get<FilePaginationResponse>('/files/starred', {
        params: { page, page_size: pageSize, ...(kind && { kind }), ...(sort && { sort }) },
    });
    return response.data;
};

export const getStarredCounts = async (): Promise<StarredCounts> => {
    const response = await apiBase.get<StarredCounts>('/files/starred/counts');
    return response.data;
};

export const getRecentlyAccessedFiles = async ({
    page,
    pageSize,
}: FilesPageParams): Promise<FilePaginationResponse> => {
    const response = await apiBase.get<FilePaginationResponse>('/files/recent-files', {
        params: { page, page_size: pageSize },
    });
    return response.data;
};

export const getRecentlyChangedFiles = async ({
    page,
    pageSize,
}: FilesPageParams): Promise<FilePaginationResponse> => {
    const response = await apiBase.get<FilePaginationResponse>('/files/recently-changed', {
        params: { page, page_size: pageSize },
    });
    return response.data;
};

export const getRecentAccessByFileId = async (fileId: number): Promise<RecentAccessFile[]> => {
    const response = await apiBase.get<RecentAccessFile[]>(`/files/recent/${fileId}`);
    return response.data;
};

export const getFileByPath = async (path: string): Promise<FileData | null> => {
    const response = await apiBase.get<FilePaginationResponse>('/files/path', {
        params: { path },
    });

    return response.data.items[0] ?? null;
};

export const getFileLocation = async (fileId: number): Promise<FileLocation> => {
    const response = await apiBase.get<FileLocation>(`/files/location/${fileId}`);
    return response.data;
};

export const getFolderStats = async (folderId: number): Promise<FolderStats> => {
    const response = await apiBase.get<FolderStats>(`/files/folder-stats/${folderId}`);
    return response.data;
};

export const getFileAncestors = async (fileId: number): Promise<FileAncestor[]> => {
    const response = await apiBase.get<FileAncestor[]>(`/files/ancestors/${fileId}`);
    return response.data;
};

export const getFileByDiskPath = async (diskPath: string): Promise<FileData> => {
    const response = await apiBase.get<FileData>('/files/by-disk-path', {
        params: { path: diskPath },
    });
    return response.data;
};

export const toggleStarredFile = async (itemId: number): Promise<void> => {
    await apiBase.post(`/files/starred/${itemId}`);
};

export type FileStarredState = { id: number; starred: boolean };

export const setFileStarred = async (
    fileId: number,
    isStarred: boolean
): Promise<FileStarredState> => {
    const response = await apiBase.put<FileStarredState>(`/files/starred/${fileId}`, {
        starred: isStarred,
    });
    return response.data;
};

export const maxStarredBatchSize = 500;

export type FilesStarredBatchResult = {
    starred: boolean;
    updated_ids: number[];
    not_found_ids: number[];
};

const sliceIntoBatches = (fileIds: number[], batchSize: number): number[][] => {
    const batches: number[][] = [];
    for (let start = 0; start < fileIds.length; start += batchSize) {
        batches.push(fileIds.slice(start, start + batchSize));
    }
    return batches;
};

export const setFilesStarred = async (
    fileIds: number[],
    isStarred: boolean
): Promise<FilesStarredBatchResult> => {
    const mergedResult: FilesStarredBatchResult = {
        starred: isStarred,
        updated_ids: [],
        not_found_ids: [],
    };
    for (const batchIds of sliceIntoBatches(fileIds, maxStarredBatchSize)) {
        const response = await apiBase.post<FilesStarredBatchResult>('/files/starred', {
            ids: batchIds,
            starred: isStarred,
        });
        mergedResult.updated_ids.push(...(response.data.updated_ids ?? []));
        mergedResult.not_found_ids.push(...(response.data.not_found_ids ?? []));
    }
    return mergedResult;
};

export type UploadConflictPolicy = 'fail' | 'rename' | 'replace' | 'skip';

type UploadOutcomeStatus = 'uploaded' | 'skipped' | 'replaced' | 'renamed' | 'conflict' | 'failed';

export type UploadOutcome = {
    status: UploadOutcomeStatus;
    name?: string;
    error?: string;
    jobId?: number;
    path?: string;
};

export type UploadSingleFileParams = {
    file: File;
    targetFolderId?: number;
    relativePath?: string;
    onConflict: UploadConflictPolicy;
    signal?: AbortSignal;
    onProgress?: (sentBytes: number) => void;
};

export const uploadSingleFile = async ({
    file,
    targetFolderId,
    relativePath,
    onConflict,
    signal,
    onProgress,
}: UploadSingleFileParams): Promise<UploadOutcome> => {
    const formData = new FormData();
    formData.append('files', file);
    formData.append('on_conflict', onConflict);

    if (targetFolderId !== undefined && targetFolderId > 0) {
        formData.append('target_folder_id', String(targetFolderId));
    }
    if (relativePath) {
        formData.append('relative_paths', relativePath);
    }

    const response = await apiBase.post('/files/upload', formData, {
        headers: {
            'Content-Type': 'multipart/form-data',
        },
        signal,
        onUploadProgress: (event: { loaded: number }) => onProgress?.(event.loaded),
    });

    const fileResult = response?.data?.files?.[0];
    const jobId: number | undefined = response?.data?.job_id;
    if (!fileResult) {
        return { status: 'uploaded', jobId };
    }
    return {
        status: fileResult.status,
        name: fileResult.name,
        error: fileResult.error,
        jobId,
        path: fileResult.path,
    };
};

export const createFolder = async (name: string, parentId?: number): Promise<void> => {
    await apiBase.post('/files/folder', {
        name,
        parent_id: parentId ?? null,
    });
};

export const deleteFile = async (id: number, permanent = false): Promise<void> => {
    await apiBase.delete('/files/path', {
        data: { id },
        ...(permanent ? { params: { permanent: true } } : {}),
    });
};

export const renameFile = async (id: number, newName: string): Promise<string> => {
    const response = await apiBase.post('/files/rename', {
        id,
        new_name: newName,
    });
    return response?.data?.path ?? '';
};

export const moveFile = async (
    sourceId: number,
    destinationFolderId?: number,
    destinationPath?: string
): Promise<string> => {
    const response = await apiBase.post('/files/move', {
        source_id: sourceId,
        destination_folder_id: destinationFolderId ?? null,
        destination_path: destinationPath ?? '',
    });
    return response?.data?.path ?? '';
};

export const copyFile = async (
    sourceId: number,
    destinationFolderId?: number,
    destinationPath?: string,
    newName?: string
): Promise<void> => {
    await apiBase.post('/files/copy', {
        source_id: sourceId,
        destination_folder_id: destinationFolderId ?? null,
        destination_path: destinationPath ?? '',
        new_name: newName ?? '',
    });
};

export const textPreviewMaxBytes = 512 * 1024;

export const getFileTextPreview = async (fileId: number): Promise<string> => {
    const response = await apiBase.get<string>(`/files/blob/${fileId}`, {
        headers: { Range: `bytes=0-${textPreviewMaxBytes - 1}` },
        responseType: 'text',
        transformResponse: (rawBody: string) => rawBody,
    });
    return response.data;
};

export const getFileBlobUrl = (fileId: number): string =>
    `${getApiV1BaseUrl()}/files/blob/${fileId}`;

export const getFileThumbnailUrl = (fileId: number): string =>
    `${getApiV1BaseUrl()}/files/thumbnail/${fileId}`;

export const getFileDownloadUrl = (fileId: number): string =>
    `${getApiV1BaseUrl()}/files/download/${fileId}`;

const decodeArrayBufferJson = (body: unknown): unknown => {
    if (Object.prototype.toString.call(body) !== '[object ArrayBuffer]') return body;
    try {
        return JSON.parse(new TextDecoder().decode(body as ArrayBuffer));
    } catch {
        return undefined;
    }
};

/**
 * Asks the server for the first byte of a regular file to learn whether it can be downloaded.
 * Never call it for folders: the server ignores Range and streams a zip.
 * On failure re-throws the original error with `response.data` decoded from the ArrayBuffer
 * into the parsed JSON body (or undefined when it is not JSON), so `response.data.error` is readable.
 */
export const probeFileDownload = async (fileId: number): Promise<void> => {
    try {
        await apiBase.get(`/files/download/${fileId}`, {
            headers: { Range: 'bytes=0-0' },
            responseType: 'arraybuffer',
        });
    } catch (error) {
        const response = (error as { response?: { data?: unknown } } | null)?.response;
        if (response) response.data = decodeArrayBufferJson(response.data);
        throw error;
    }
};

export const getFilesZipDownloadUrl = (fileIds: number[]): string =>
    `${getApiV1BaseUrl()}/files/download-zip?ids=${fileIds.join(',')}`;

export type FilesZipDownloadSummary = {
    fileCount: number;
    totalSizeBytes: number;
};

/**
 * Fetches how many files and bytes a zip download of the given ids would contain.
 * Throws when the response does not carry numeric `file_count` and `total_size_bytes`.
 */
export const getFilesZipDownloadSummary = async (
    fileIds: number[]
): Promise<FilesZipDownloadSummary> => {
    const response = await apiBase.get<{ file_count: unknown; total_size_bytes: unknown }>(
        '/files/download-zip/summary',
        { params: { ids: fileIds.join(',') } }
    );
    const { file_count: fileCount, total_size_bytes: totalSizeBytes } = response.data ?? {};
    if (typeof fileCount !== 'number' || typeof totalSizeBytes !== 'number') {
        throw new Error('Invalid zip download summary response');
    }
    return { fileCount, totalSizeBytes };
};

export const getPendingImageClassificationCount = async (): Promise<number> => {
    const response = await apiBase.get<{ pending_count: number }>(
        '/files/images/classification/pending-count'
    );
    return response.data.pending_count;
};

export const startImageClassificationBackfill = async (): Promise<number> => {
    const response = await apiBase.post<{ job_id: number; message: string }>(
        '/files/images/classification/backfill'
    );
    return response.data.job_id;
};
