import { useRef, type ChangeEvent } from 'react';
import { entriesFromFileList } from '@/features/files/upload/entriesFromFileList';
import useUploadQueueContext from '@/features/files/upload/uploadQueueContext';

const hiddenInputStyle = { display: 'none' };

export const useHomeUploadPicker = () => {
    const filePickerRef = useRef<HTMLInputElement | null>(null);
    const { enqueue } = useUploadQueueContext();

    const enqueuePickedFilesToRoot = (event: ChangeEvent<HTMLInputElement>) => {
        const pickedFiles = event.target.files;
        if (!pickedFiles || pickedFiles.length === 0) return;
        const entries = entriesFromFileList(pickedFiles);
        event.target.value = '';
        enqueue(entries, undefined);
    };

    return {
        openFilePicker: () => filePickerRef.current?.click(),
        pickerInput: (
            <input
                ref={filePickerRef}
                type="file"
                multiple
                data-testid="home-upload-input"
                style={hiddenInputStyle}
                onChange={enqueuePickedFilesToRoot}
            />
        ),
    };
};

export default useHomeUploadPicker;
