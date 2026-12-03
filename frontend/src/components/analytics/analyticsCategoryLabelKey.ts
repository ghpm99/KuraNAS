import { getFileTypeInfo } from '@/utils/fileTypeInfo';

const OTHER_CATEGORY_LABEL_KEY = 'FILES_SEARCH_KIND_OTHER';

const categoryLabelKeys: Record<string, string> = {
    image: 'FILES_SEARCH_KIND_IMAGE',
    video: 'FILES_SEARCH_KIND_VIDEO',
    audio: 'FILES_SEARCH_KIND_AUDIO',
    document: 'FILES_SEARCH_KIND_DOCUMENT',
    text: 'FILES_SEARCH_KIND_DOCUMENT',
    other: OTHER_CATEGORY_LABEL_KEY,
};

export const getAnalyticsCategoryLabelKey = (category: string): string =>
    categoryLabelKeys[category] ?? OTHER_CATEGORY_LABEL_KEY;

export const getFileCategoryLabelKey = (format: string): string =>
    getAnalyticsCategoryLabelKey(getFileTypeInfo(format).type);
