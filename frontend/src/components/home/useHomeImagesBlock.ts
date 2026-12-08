import { getImageFiles } from '@/service/image';
import { useQuery } from '@tanstack/react-query';
import { buildHomeQueryFailure } from './homeQueryFailure';

const homeImagesLimit = 6;

const useHomeImagesBlock = () => {
    const imagesQuery = useQuery({
        queryKey: ['home', 'images'],
        queryFn: () => getImageFiles(1, homeImagesLimit, 'date'),
        retry: false,
    });

    return {
        recentImages: imagesQuery.data?.items?.slice(0, homeImagesLimit) ?? [],
        isLoading: imagesQuery.isLoading,
        failure: buildHomeQueryFailure(imagesQuery),
    };
};

export default useHomeImagesBlock;
