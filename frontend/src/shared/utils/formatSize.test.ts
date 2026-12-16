import { formatSize } from './formatSize';

describe('formatSize', () => {
    const bytesIn508Point46Megabytes = 533_158_953;

    it('uses the decimal separator of pt-BR', () => {
        expect(formatSize(bytesIn508Point46Megabytes, 'pt-BR')).toBe('508,46 MB');
        expect(formatSize(1229, 'pt-BR')).toBe('1,20 KB');
    });

    it('keeps the dotted output in en-US', () => {
        expect(formatSize(bytesIn508Point46Megabytes, 'en-US')).toBe('508.46 MB');
        expect(formatSize(1229, 'en-US')).toBe('1.20 KB');
    });

    it('prints plain bytes below one kilobyte', () => {
        expect(formatSize(512, 'pt-BR')).toBe('512 B');
    });
});
