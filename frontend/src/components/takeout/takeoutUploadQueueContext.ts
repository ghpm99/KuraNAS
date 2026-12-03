import { createContext, useContext } from 'react';
import type useTakeoutUploadQueue from './useTakeoutUploadQueue';

export type TakeoutUploadQueue = ReturnType<typeof useTakeoutUploadQueue>;

const TakeoutUploadQueueContext = createContext<TakeoutUploadQueue | null>(null);

export const TakeoutUploadQueueContextProvider = TakeoutUploadQueueContext.Provider;

export const useTakeoutUploadQueueContext = (): TakeoutUploadQueue => {
    const takeoutUploadQueue = useContext(TakeoutUploadQueueContext);
    if (takeoutUploadQueue === null) {
        throw new Error(
            'useTakeoutUploadQueueContext must be used inside TakeoutUploadQueueProvider'
        );
    }
    return takeoutUploadQueue;
};

export default useTakeoutUploadQueueContext;
