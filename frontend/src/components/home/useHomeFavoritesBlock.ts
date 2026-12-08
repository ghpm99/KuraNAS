import { getStarredFiles } from '@/service/files';
import { homeFavoritesQueryKey } from '@/shared/queryKeys/fileQueryKeys';
import { useQuery } from '@tanstack/react-query';
import { buildHomeQueryFailure } from './homeQueryFailure';
import { homeContentQueryFreshness } from './homeContentQueryFreshness';

const homeFavoritesLimit = 6;

const useHomeFavoritesBlock = () => {
    const favoritesQuery = useQuery({
        queryKey: homeFavoritesQueryKey,
        queryFn: () =>
            getStarredFiles({ page: 1, pageSize: homeFavoritesLimit, sort: 'starred_at' }),
        ...homeContentQueryFreshness,
        retry: false,
    });

    return {
        favoriteItems: favoritesQuery.data?.items?.slice(0, homeFavoritesLimit) ?? [],
        isLoading: favoritesQuery.isLoading,
        failure: buildHomeQueryFailure(favoritesQuery),
    };
};

export default useHomeFavoritesBlock;
