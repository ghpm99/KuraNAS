import { buildImageLibraryItem } from './imageLibraryTestFixtures';
import { appendRequestedImageIfMissing, dedupeImagesByFileId } from './imageListDeduplication';

describe('imageListDeduplication', () => {
    it('removes repeated file_id keeping first occurrence and order', () => {
        const first = buildImageLibraryItem({ file_id: 1 });
        const second = buildImageLibraryItem({ file_id: 2 });
        const repeated = buildImageLibraryItem({ file_id: 1, name: 'again.jpg' });

        const deduped = dedupeImagesByFileId([first, second, repeated]);

        expect(deduped).toEqual([first, second]);
    });

    it('appends the requested image when it is not loaded yet', () => {
        const loaded = [buildImageLibraryItem({ file_id: 1 })];
        const requested = buildImageLibraryItem({ file_id: 9 });

        expect(appendRequestedImageIfMissing(loaded, requested)).toEqual([...loaded, requested]);
    });

    it('does not append the requested image once its page was loaded', () => {
        const loaded = [
            buildImageLibraryItem({ file_id: 1 }),
            buildImageLibraryItem({ file_id: 9 }),
        ];
        const requested = buildImageLibraryItem({ file_id: 9 });

        const viewerImages = appendRequestedImageIfMissing(loaded, requested);

        expect(viewerImages.map((image) => image.file_id)).toEqual([1, 9]);
    });

    it('returns loaded images untouched when nothing was requested', () => {
        const loaded = [buildImageLibraryItem({ file_id: 1 })];
        expect(appendRequestedImageIfMissing(loaded, null)).toBe(loaded);
    });
});
