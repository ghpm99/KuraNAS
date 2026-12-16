import type { ImageLibraryItem } from '@/types/imageLibrary';

export const dedupeImagesByFileId = (images: ImageLibraryItem[]): ImageLibraryItem[] => {
    const seenFileIds = new Set<number>();
    return images.filter((image) => {
        if (seenFileIds.has(image.file_id)) {
            return false;
        }
        seenFileIds.add(image.file_id);
        return true;
    });
};

export const appendRequestedImageIfMissing = (
    loadedImages: ImageLibraryItem[],
    requestedImage: ImageLibraryItem | null
): ImageLibraryItem[] => {
    if (!requestedImage) {
        return loadedImages;
    }
    const isAlreadyLoaded = loadedImages.some((image) => image.file_id === requestedImage.file_id);
    return isAlreadyLoaded ? loadedImages : [...loadedImages, requestedImage];
};
