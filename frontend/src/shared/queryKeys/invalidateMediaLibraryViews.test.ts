import { QueryClient, type Query } from '@tanstack/react-query';
import { invalidateMediaLibraryViews } from './invalidateMediaLibraryViews';

const queryWithRoot = (queryRoot: string) => ({ queryKey: [queryRoot] }) as unknown as Query;

describe('invalidateMediaLibraryViews', () => {
    it('invalidates image, video and music views but not plain file views', async () => {
        const queryClient = new QueryClient();
        const invalidateSpy = jest.spyOn(queryClient, 'invalidateQueries').mockResolvedValue();

        await invalidateMediaLibraryViews(queryClient);

        const filters = invalidateSpy.mock.calls.map(([callFilters]) => callFilters);
        expect(filters).toContainEqual({ queryKey: ['images'] });
        expect(filters).toContainEqual({ queryKey: ['video'] });
        expect(filters).toContainEqual({ queryKey: ['videos'] });
        const predicate = filters.find((callFilters) => callFilters?.predicate)!.predicate!;
        expect(predicate(queryWithRoot('music-albums'))).toBe(true);
        expect(predicate(queryWithRoot('playlists'))).toBe(true);
        expect(predicate(queryWithRoot('files'))).toBe(false);
    });
});
