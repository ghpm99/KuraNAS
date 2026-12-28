import type { ReactNode } from 'react';
import type { ImageLibraryItem } from '@/types/imageLibrary';
import { estimateRowsHeight, splitIntoChunks } from '../imageRowsHeight';
import { useIsNearViewport } from '../useIsNearViewport';
import styles from '../ImageContent.module.css';

const ROWS_PER_CHUNK = 4;
const INITIALLY_MOUNTED_CHUNKS = 3;

type ImageRowsChunkProps = {
    images: ImageLibraryItem[];
    columnCount: number;
    columnWidth: number;
    isInitiallyMounted: boolean;
    renderItem: (image: ImageLibraryItem) => ReactNode;
};

function ImageRowsChunk({
    images,
    columnCount,
    columnWidth,
    isInitiallyMounted,
    renderItem,
}: ImageRowsChunkProps) {
    const { observedRef, isNear } = useIsNearViewport<HTMLDivElement>(isInitiallyMounted);

    return (
        <div
            ref={observedRef}
            data-image-grid
            className={styles.grid}
            style={
                isNear
                    ? undefined
                    : { height: estimateRowsHeight(images, columnCount, columnWidth) }
            }
        >
            {isNear && images.map(renderItem)}
        </div>
    );
}

type ImageRowsWindowProps = {
    items: ImageLibraryItem[];
    columnCount: number;
    columnWidth: number;
    isAtGalleryStart: boolean;
    renderItem: (image: ImageLibraryItem) => ReactNode;
};

/** Grid of images that only mounts the rows close to the visible area. */
export default function ImageRowsWindow({
    items,
    columnCount,
    columnWidth,
    isAtGalleryStart,
    renderItem,
}: ImageRowsWindowProps) {
    const chunks = splitIntoChunks(items, columnCount * ROWS_PER_CHUNK);

    return (
        <div className={styles.gridChunks}>
            {chunks.map((images, chunkIndex) => (
                <ImageRowsChunk
                    key={`${columnCount}-${images[0]?.file_id}`}
                    images={images}
                    columnCount={columnCount}
                    columnWidth={columnWidth}
                    isInitiallyMounted={isAtGalleryStart && chunkIndex < INITIALLY_MOUNTED_CHUNKS}
                    renderItem={renderItem}
                />
            ))}
        </div>
    );
}
