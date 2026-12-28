import { buildImageLibraryItem } from './imageLibraryTestFixtures';
import { estimateRowsHeight, splitIntoChunks } from './imageRowsHeight';

const landscape = buildImageLibraryItem({ width: 800, height: 600 });
const portrait = buildImageLibraryItem({ width: 600, height: 800 });

describe('imageRowsHeight', () => {
    it('splits a list keeping the leftovers in the last chunk', () => {
        expect(splitIntoChunks([1, 2, 3, 4, 5], 2)).toEqual([[1, 2], [3, 4], [5]]);
        expect(splitIntoChunks([], 2)).toEqual([]);
    });

    it('uses the tallest image of each row plus the gaps', () => {
        expect(estimateRowsHeight([landscape, landscape, landscape, portrait], 2, 240)).toBe(510);
        expect(estimateRowsHeight([], 2, 240)).toBe(0);
    });
});
