import { getImageLibraryPage } from '@/service/image';
import type { ImageLibraryFilters, ImageLibraryOrdering } from '@/types/imageLibrary';
import { useQuery } from '@tanstack/react-query';
import { buildHomeQueryFailure } from './homeQueryFailure';
import { homeContentQueryFreshness } from './homeContentQueryFreshness';

const homeImagesLimit = 6;

const unfilteredLibrary: ImageLibraryFilters = {
    nameQuery: '',
    categories: [],
    isStarredOnly: false,
    formats: [],
    camera: '',
    takenFrom: '',
    takenTo: '',
    folder: '',
};

const recentlyAddedFirst: ImageLibraryOrdering = { sort: 'added_at', order: 'desc' };

const useHomeImagesBlock = () => {
    const imagesQuery = useQuery({
        queryKey: ['home', 'images'],
        queryFn: () =>
            getImageLibraryPage({
                filters: unfilteredLibrary,
                ordering: recentlyAddedFirst,
                pageSize: homeImagesLimit,
            }),
        ...homeContentQueryFreshness,
        retry: false,
    });

    return {
        recentImages: imagesQuery.data?.items?.slice(0, homeImagesLimit) ?? [],
        isLoading: imagesQuery.isLoading,
        failure: buildHomeQueryFailure(imagesQuery),
    };
};

export default useHomeImagesBlock;
