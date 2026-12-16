import type { QueryClient } from '@tanstack/react-query';
import { invalidateVideoViews } from './invalidateVideoViews';
import { isMusicMetadataDependentQuery } from './isMusicMetadataDependentQuery';

/**
 * Invalidates the Images, Videos and Music views, which depend on metadata written after indexing.
 */
export const invalidateMediaLibraryViews = (queryClient: QueryClient): Promise<unknown> =>
    Promise.all([
        queryClient.invalidateQueries({ queryKey: ['images'] }),
        invalidateVideoViews(queryClient),
        queryClient.invalidateQueries({ predicate: isMusicMetadataDependentQuery }),
    ]);
