import useLibraryRootFolder, {
    type LibraryRootStatus,
} from '@/features/files/upload/useLibraryRootFolder';

export type DocumentsLibraryRootStatus = LibraryRootStatus;

const useDocumentsLibraryRoot = () => useLibraryRootFolder('documents');

export default useDocumentsLibraryRoot;
