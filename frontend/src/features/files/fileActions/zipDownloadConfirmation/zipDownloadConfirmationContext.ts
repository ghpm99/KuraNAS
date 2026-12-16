import { createContext, useContext } from 'react';
import type { FilesZipDownloadSummary } from '@/service/files';

export type ConfirmLargeZip = (summary: FilesZipDownloadSummary) => Promise<boolean>;

const alwaysConfirmed: ConfirmLargeZip = () => Promise.resolve(true);

export const ZipDownloadConfirmationContext = createContext<ConfirmLargeZip>(alwaysConfirmed);

/**
 * Returns `confirmLargeZip(summary)`, which opens the confirmation dialog and resolves
 * true when the user confirms and false when they cancel or close it.
 * Outside a ZipDownloadConfirmationProvider it resolves true without asking.
 */
export const useZipDownloadConfirmation = (): { confirmLargeZip: ConfirmLargeZip } => ({
    confirmLargeZip: useContext(ZipDownloadConfirmationContext),
});
