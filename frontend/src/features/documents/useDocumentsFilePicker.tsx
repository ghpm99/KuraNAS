import { useRef, type ChangeEvent } from 'react';
import { entriesFromFileList } from '@/features/files/upload/entriesFromFileList';
import useUploadQueueContext from '@/features/files/upload/uploadQueueContext';
import useDocumentsDestinationFolder from './useDocumentsDestinationFolder';

const hiddenInputStyle = { display: 'none' };

const useDocumentsFilePicker = (selectedFolderId: number | undefined, pickerTestId: string) => {
    const { enqueue } = useUploadQueueContext();
    const { status, destinationFolderId, isReady } =
        useDocumentsDestinationFolder(selectedFolderId);
    const filePickerRef = useRef<HTMLInputElement | null>(null);

    const uploadPickedFiles = (event: ChangeEvent<HTMLInputElement>) => {
        const pickedFiles = event.target.files;
        if (!pickedFiles || pickedFiles.length === 0 || destinationFolderId === undefined) return;
        const entries = entriesFromFileList(pickedFiles);
        event.target.value = '';
        enqueue(entries, destinationFolderId);
    };

    const filePickerInput = (
        <input
            ref={filePickerRef}
            type="file"
            multiple
            data-testid={pickerTestId}
            style={hiddenInputStyle}
            onChange={uploadPickedFiles}
        />
    );

    return {
        isReady,
        destinationFolderId,
        isFolderNotConfigured: status === 'not-configured',
        openFilePicker: () => filePickerRef.current?.click(),
        filePickerInput,
    };
};

export default useDocumentsFilePicker;
