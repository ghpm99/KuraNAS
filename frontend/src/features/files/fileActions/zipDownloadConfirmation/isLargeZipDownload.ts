import type { FilesZipDownloadSummary } from '@/service/files';

export const largeZipSizeThresholdBytes = 1024 ** 3;
export const largeZipFileCountThreshold = 1000;

/** True when the zip exceeds 1 GiB or 1000 files and deserves a confirmation. */
export const isLargeZipDownload = (summary: FilesZipDownloadSummary): boolean =>
    summary.totalSizeBytes > largeZipSizeThresholdBytes ||
    summary.fileCount > largeZipFileCountThreshold;
