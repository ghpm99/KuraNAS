import { pastedImageEntries } from './pastedImageEntries';

const translate = (key: string, variables?: Record<string, string>) =>
    `${key}|${variables?.timestamp ?? ''}`;

const moment = new Date(2026, 11, 5, 9, 8, 7);

const buildClipboard = (files: File[], items: File[] = []) =>
    ({
        files,
        items: items.map((file) => ({ kind: 'file', getAsFile: () => file })),
    }) as unknown as DataTransfer;

const image = (name: string, type = 'image/png') => new File(['x'], name, { type });

describe('pastedImageEntries', () => {
    it('returns nothing for an empty or missing clipboard', () => {
        expect(pastedImageEntries(buildClipboard([]), translate, moment)).toEqual([]);
        expect(pastedImageEntries(null, translate, moment)).toEqual([]);
    });

    it('keeps only images', () => {
        const entries = pastedImageEntries(
            buildClipboard([
                image('a.png'),
                image('b.pdf', 'application/pdf'),
                image('c.txt', 'text/plain'),
            ]),
            translate,
            moment
        );
        expect(entries.map((entry) => entry.file.name)).toEqual(['a.png']);
    });

    it('collapses the same file exposed in files and items', () => {
        const pasted = image('photo.png');
        const entries = pastedImageEntries(buildClipboard([pasted], [pasted]), translate, moment);
        expect(entries).toHaveLength(1);
    });

    it('collects images exposed only through items', () => {
        const entries = pastedImageEntries(
            buildClipboard([], [image('photo.png')]),
            translate,
            moment
        );
        expect(entries.map((entry) => entry.file.name)).toEqual(['photo.png']);
    });

    it('renames the generic clipboard name with the timestamp and keeps the extension', () => {
        const [entry] = pastedImageEntries(
            buildClipboard([image('Image.JPG', 'image/jpeg')]),
            translate,
            moment
        );
        expect(entry?.file.name).toBe('FILES_UPLOAD_PASTED_IMAGE_NAME|2026-12-05 09-08-07.JPG');
        expect(entry?.file.type).toBe('image/jpeg');
    });

    it('numbers the second image onward', () => {
        const entries = pastedImageEntries(
            buildClipboard(
                [image('image.png'), image('image.png'), image('real.png')].map((file, index) =>
                    index === 1 ? new File(['yy'], 'image.png', { type: 'image/png' }) : file
                )
            ),
            translate,
            moment
        );
        expect(entries.map((entry) => entry.file.name)).toEqual([
            'FILES_UPLOAD_PASTED_IMAGE_NAME|2026-12-05 09-08-07.png',
            'FILES_UPLOAD_PASTED_IMAGE_NAME|2026-12-05 09-08-07 (2).png',
            'real.png',
        ]);
    });

    it('keeps real file names untouched', () => {
        const [entry] = pastedImageEntries(
            buildClipboard([image('holiday.png')]),
            translate,
            moment
        );
        expect(entry?.file.name).toBe('holiday.png');
    });
});
