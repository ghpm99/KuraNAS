import { useRef, type ChangeEvent } from 'react';
import type { LibraryCategory } from '@/types/libraries';
import type { FolderPickerResult } from '@/components/folderPicker/folderPicker';
import { entriesFromFileList } from './entriesFromFileList';
import useUploadQueueContext from './uploadQueueContext';
import useLibraryRootFolder from './useLibraryRootFolder';

const hiddenInputStyle = { display: 'none' };

type FolderIdResolver = (folderPath: string) => Promise<number | undefined>;

const useLibraryFilePicker = (
    category: LibraryCategory,
    pickerTestId: string,
    resolveFolderIdByPath: FolderIdResolver
) => {
    const { enqueue } = useUploadQueueContext();
    const { status, root } = useLibraryRootFolder(category);
    const filePickerRef = useRef<HTMLInputElement | null>(null);
    const pendingDestinationRef = useRef<FolderPickerResult>({});

    const openFilePickerFor = (destination: FolderPickerResult) => {
        pendingDestinationRef.current = destination;
        filePickerRef.current?.click();
    };

    const resolveDestinationFolderId = async (destination: FolderPickerResult) => {
        if (destination.folderId !== undefined) return destination.folderId;
        if (!destination.path) return undefined;
        return resolveFolderIdByPath(destination.path);
    };

    const uploadPickedFiles = async (event: ChangeEvent<HTMLInputElement>) => {
        const pickedFiles = event.target.files;
        if (!pickedFiles || pickedFiles.length === 0) return;
        const entries = entriesFromFileList(pickedFiles);
        event.target.value = '';
        const destinationFolderId = await resolveDestinationFolderId(pendingDestinationRef.current);
        if (destinationFolderId === undefined) return;
        enqueue(entries, destinationFolderId);
    };

    const filePickerInput = (
        <input
            ref={filePickerRef}
            type="file"
            multiple
            data-testid={pickerTestId}
            style={hiddenInputStyle}
            onChange={(event) => void uploadPickedFiles(event)}
        />
    );

    return {
        isReady: status === 'ready' && root !== undefined,
        isFolderNotConfigured: status === 'not-configured',
        openFilePicker: () => {
            if (root) openFilePickerFor({ folderId: root.id });
        },
        openFilePickerFor,
        filePickerInput,
    };
};

export default useLibraryFilePicker;
