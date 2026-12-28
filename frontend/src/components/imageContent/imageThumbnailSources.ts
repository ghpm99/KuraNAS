import { getApiV1BaseUrl } from '@/service/apiUrl';
import { isPreviewOnlyImageFormat } from '@/utils';

export const GRID_THUMBNAIL_SIZE = 400;
export const FILMSTRIP_THUMBNAIL_SIZE = 160;
export const PREVIEW_IMAGE_SIZE = 1600;

export const thumbnailUrl = (fileId: number, boxSize: number): string =>
    `${getApiV1BaseUrl()}/files/thumbnail/${fileId}?width=${boxSize}&height=${boxSize}`;

export const originalImageUrl = (fileId: number): string =>
    `${getApiV1BaseUrl()}/files/blob/${fileId}`;

export const viewerImageUrl = (fileId: number, zoom: number, format?: string): string =>
    zoom > 1 && !isPreviewOnlyImageFormat(format)
        ? originalImageUrl(fileId)
        : thumbnailUrl(fileId, PREVIEW_IMAGE_SIZE);

export const downloadOriginalUrl = (fileId: number): string =>
    `${getApiV1BaseUrl()}/files/download/${fileId}`;
