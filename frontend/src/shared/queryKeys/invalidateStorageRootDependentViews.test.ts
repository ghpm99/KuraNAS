import { QueryClient } from '@tanstack/react-query';
import { invalidateStorageRootDependentViews } from './invalidateStorageRootDependentViews';

const dependentQueryKeys: unknown[][] = [
    ['files', 1],
    ['files-path', 'a'],
    ['filesRecent'],
    ['files-ancestors', 3],
    ['files-search', 'x'],
    ['files-tree-root', 'name'],
    ['files-tree-children', 1],
    ['files-starred-counts'],
    ['trash'],
    ['documents', 1],
    ['documents-search', 'x'],
    ['images', 'library'],
    ['images', 'count'],
    ['images', 'timeline'],
    ['images', 'albums'],
    ['music-home', 'catalog'],
    ['music', 'list'],
    ['music-albums'],
    ['playlists'],
    ['playlist-tracks', 1],
    ['automatic-playlists'],
    ['video', 'detail'],
    ['videos', 'list'],
    ['analytics', 'storage'],
    ['home', 'favorites'],
    ['global-search', 'x'],
    ['global-search-ai', 'x'],
    ['libraries'],
];

const unrelatedQueryKeys: unknown[][] = [
    ['player-state'],
    ['storage-roots-unrelated'],
    ['configuration'],
];

describe('invalidateStorageRootDependentViews', () => {
    it('invalidates every view that lists indexed content and nothing else', async () => {
        const queryClient = new QueryClient();
        [...dependentQueryKeys, ...unrelatedQueryKeys].forEach((queryKey) =>
            queryClient.setQueryData(queryKey, 'seeded')
        );

        await invalidateStorageRootDependentViews(queryClient);

        dependentQueryKeys.forEach((queryKey) =>
            expect({
                queryKey,
                invalidated: queryClient.getQueryState(queryKey)?.isInvalidated,
            }).toEqual({
                queryKey,
                invalidated: true,
            })
        );
        unrelatedQueryKeys.forEach((queryKey) =>
            expect(queryClient.getQueryState(queryKey)?.isInvalidated).toBe(false)
        );
    });
});
