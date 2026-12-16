import type { UploadEntry } from './uploadQueueTypes';

type Translate = (key: string, variables?: Record<string, string>) => string;

type ClipboardSource = Pick<DataTransfer, 'files' | 'items'>;

const GENERIC_CLIPBOARD_NAME = /^image(\.[^.]+)?$/i;

const pad = (amount: number): string => String(amount).padStart(2, '0');

const formatTimestamp = (moment: Date): string =>
    `${moment.getFullYear()}-${pad(moment.getMonth() + 1)}-${pad(moment.getDate())} ` +
    `${pad(moment.getHours())}-${pad(moment.getMinutes())}-${pad(moment.getSeconds())}`;

const extensionOf = (fileName: string): string => {
    const dotIndex = fileName.lastIndexOf('.');
    return dotIndex > 0 ? fileName.slice(dotIndex) : '';
};

const collectClipboardFiles = (clipboard: ClipboardSource): File[] => {
    const filesFromList = Array.from(clipboard.files ?? []);
    const filesFromItems = Array.from(clipboard.items ?? [])
        .filter((clipboardItem) => clipboardItem.kind === 'file')
        .map((clipboardItem) => clipboardItem.getAsFile())
        .filter((file): file is File => file !== null);
    return [...filesFromList, ...filesFromItems];
};

const isSameFile = (first: File, second: File): boolean =>
    first === second ||
    (first.name === second.name &&
        first.size === second.size &&
        first.type === second.type &&
        first.lastModified === second.lastModified);

const withoutDuplicates = (files: File[]): File[] =>
    files.reduce<File[]>(
        (uniqueFiles, file) =>
            uniqueFiles.some((kept) => isSameFile(kept, file))
                ? uniqueFiles
                : [...uniqueFiles, file],
        []
    );

/**
 * Returns the upload entries for the images in a paste clipboard. Files that
 * are not images are ignored, duplicates exposed through both `files` and
 * `items` are collapsed, and images carrying the browser's generic clipboard
 * name are renamed to a translated, timestamped, unique name.
 */
export const pastedImageEntries = (
    clipboard: ClipboardSource | null | undefined,
    t: Translate,
    now: Date
): UploadEntry[] => {
    if (!clipboard) return [];
    const images = withoutDuplicates(collectClipboardFiles(clipboard)).filter((file) =>
        file.type.startsWith('image/')
    );
    const timestamp = formatTimestamp(now);
    let genericNameCount = 0;

    return images.map((image) => {
        if (!GENERIC_CLIPBOARD_NAME.test(image.name)) return { file: image };
        genericNameCount += 1;
        const baseName = t('FILES_UPLOAD_PASTED_IMAGE_NAME', { timestamp });
        const numbering = genericNameCount > 1 ? ` (${genericNameCount})` : '';
        const renamedFile = new File([image], `${baseName}${numbering}${extensionOf(image.name)}`, {
            type: image.type,
            lastModified: image.lastModified,
        });
        return { file: renamedFile };
    });
};
