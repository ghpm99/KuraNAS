import { useEffect, type ReactNode } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import useConfirmLeaveWhileUploading from '@/features/files/upload/useConfirmLeaveWhileUploading';
import { TakeoutUploadQueueContextProvider } from './takeoutUploadQueueContext';
import { takeoutImportHistoryQueryKey } from './useTakeoutImportHistory';
import useTakeoutUploadQueue from './useTakeoutUploadQueue';

const TakeoutUploadQueueProvider = ({ children }: { children: ReactNode }) => {
    const queryClient = useQueryClient();
    const takeoutUploadQueue = useTakeoutUploadQueue();
    const createdImportsCount = takeoutUploadQueue.entries.filter(
        (entry) => entry.importId !== null
    ).length;

    useConfirmLeaveWhileUploading(takeoutUploadQueue.isBusy);

    useEffect(() => {
        if (createdImportsCount === 0) return;
        void queryClient.invalidateQueries({ queryKey: takeoutImportHistoryQueryKey });
    }, [createdImportsCount, queryClient]);

    return (
        <TakeoutUploadQueueContextProvider value={takeoutUploadQueue}>
            {children}
        </TakeoutUploadQueueContextProvider>
    );
};

export default TakeoutUploadQueueProvider;
