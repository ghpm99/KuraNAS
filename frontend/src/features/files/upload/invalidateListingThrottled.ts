import type { QueryClient } from '@tanstack/react-query';
import { fileQueryKeys } from '../providers/fileProvider/fileProviderUtils';
import { invalidateMediaLibraryViews } from '@/shared/queryKeys/invalidateMediaLibraryViews';

const listingInvalidationIntervalMs = 1500;

type ThrottledInvalidation = {
    request: () => void;
    cancel: () => void;
};

export const createThrottledListingInvalidation = (
    queryClient: QueryClient,
    intervalMs: number = listingInvalidationIntervalMs
): ThrottledInvalidation => {
    let pendingTimer: ReturnType<typeof setTimeout> | null = null;

    const flush = () => {
        pendingTimer = null;
        fileQueryKeys.forEach((queryKey) => {
            void queryClient.invalidateQueries({ queryKey: [queryKey] });
        });
        void invalidateMediaLibraryViews(queryClient);
    };

    return {
        request: () => {
            if (pendingTimer !== null) return;
            pendingTimer = setTimeout(flush, intervalMs);
        },
        cancel: () => {
            if (pendingTimer === null) return;
            clearTimeout(pendingTimer);
            pendingTimer = null;
        },
    };
};
