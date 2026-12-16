import { useQuery } from '@tanstack/react-query';
import { getFileByDiskPath } from '@/service/files';
import { getLibraries } from '@/service/libraries';
import type { FileData } from '@/features/files/providers/fileProvider/fileContext';
import type { LibraryCategory } from '@/types/libraries';

export type LibraryRootStatus = 'loading' | 'error' | 'not-configured' | 'ready';

export const libraryRootQueryKey = (category: LibraryCategory) =>
    ['library-root', category] as const;

const resolveLibraryRootFolder = async (category: LibraryCategory): Promise<FileData | null> => {
    const libraries = await getLibraries();
    const categoryLibrary = (Array.isArray(libraries) ? libraries : []).find(
        (library) => library?.category === category
    );
    if (!categoryLibrary?.path) return null;
    return getFileByDiskPath(categoryLibrary.path);
};

const useLibraryRootFolder = (category: LibraryCategory) => {
    const rootQuery = useQuery({
        queryKey: libraryRootQueryKey(category),
        queryFn: () => resolveLibraryRootFolder(category),
        retry: false,
    });

    const status: LibraryRootStatus = (() => {
        if (rootQuery.isError) return 'error';
        if (rootQuery.isPending) return 'loading';
        return rootQuery.data ? 'ready' : 'not-configured';
    })();

    return {
        status,
        root: rootQuery.data ?? undefined,
        retry: () => {
            void rootQuery.refetch();
        },
    };
};

export default useLibraryRootFolder;
