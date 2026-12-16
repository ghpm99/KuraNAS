import { isLargeZipDownload } from './isLargeZipDownload';

const oneGibibyte = 1024 ** 3;

describe('isLargeZipDownload', () => {
    it('treats exactly 1 GiB as not large and one byte more as large', () => {
        expect(isLargeZipDownload({ fileCount: 2, totalSizeBytes: oneGibibyte })).toBe(false);
        expect(isLargeZipDownload({ fileCount: 2, totalSizeBytes: oneGibibyte + 1 })).toBe(true);
    });

    it('treats 1000 files as not large and 1001 as large', () => {
        expect(isLargeZipDownload({ fileCount: 1000, totalSizeBytes: 10 })).toBe(false);
        expect(isLargeZipDownload({ fileCount: 1001, totalSizeBytes: 10 })).toBe(true);
    });
});
