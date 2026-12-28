import type { ImageLibraryItem } from '@/types/imageLibrary';

const PORTRAIT_HEIGHT_RATIO = 4 / 3;
const LANDSCAPE_HEIGHT_RATIO = 3 / 4;
const ROW_GAP = 10;

export const isPortraitImage = (image: ImageLibraryItem): boolean => image.height > image.width;

export const splitIntoChunks = <Element>(elements: Element[], chunkSize: number): Element[][] => {
    const chunks: Element[][] = [];
    for (let start = 0; start < elements.length; start += chunkSize) {
        chunks.push(elements.slice(start, start + chunkSize));
    }
    return chunks;
};

/** Height the grid rows of these images take, before they are ever rendered. */
export const estimateRowsHeight = (
    images: ImageLibraryItem[],
    columnCount: number,
    columnWidth: number
): number => {
    const rowHeights = splitIntoChunks(images, columnCount).map(
        (row) =>
            columnWidth *
            (row.some(isPortraitImage) ? PORTRAIT_HEIGHT_RATIO : LANDSCAPE_HEIGHT_RATIO)
    );
    const gapsHeight = Math.max(rowHeights.length - 1, 0) * ROW_GAP;
    return rowHeights.reduce((totalHeight, rowHeight) => totalHeight + rowHeight, gapsHeight);
};
