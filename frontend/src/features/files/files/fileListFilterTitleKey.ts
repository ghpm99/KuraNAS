import type { FileListCategoryType } from '@/features/files/providers/fileProvider/fileContext';

const titleKeyByFileListFilter: Record<FileListCategoryType, string> = {
    all: 'FILES',
    changed: 'FILES_RECENTLY_CHANGED',
    recent: 'FILES_RECENTLY_OPENED',
    starred: 'STARRED_FILES',
};

export const getFileListTitleKey = (fileListFilter: FileListCategoryType) =>
    titleKeyByFileListFilter[fileListFilter] ?? titleKeyByFileListFilter.all;
