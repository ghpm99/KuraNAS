import { useCallback, useRef } from 'react';
import { useSnackbar } from 'notistack';
import useI18n from '@/components/i18n/provider/i18nContext';
import useFile, { type FileData } from '@/features/files/providers/fileProvider/fileContext';
import {
    getFileDownloadUrl,
    getFilesZipDownloadSummary,
    getFilesZipDownloadUrl,
    probeFileDownload,
} from '@/service/files';
import { FileType } from '@/utils';
import { isLargeZipDownload } from './zipDownloadConfirmation/isLargeZipDownload';
import { useZipDownloadConfirmation } from './zipDownloadConfirmation/zipDownloadConfirmationContext';
import { triggerBrowserDownload } from '@/service/browserDownload';
import type { FolderPickerResult } from '@/components/folderPicker/folderPicker';
import { useBulkOutcomeNotifier, type OutcomeMessages } from '@/shared/bulk/useBulkOutcomeNotifier';
import { extractBackendErrorMessage, runBulkOperation, type BulkOutcome } from './bulkOutcome';

const moveMessages: OutcomeMessages = {
    singleSuccessKey: 'ACTION_MOVE_SUCCESS',
    multipleSuccessKey: 'FILES_BULK_MOVE_SUCCESS',
    failureKey: 'ERROR_MOVE_FAILED',
};

const copyMessages: OutcomeMessages = {
    singleSuccessKey: 'ACTION_COPY_SUCCESS',
    multipleSuccessKey: 'FILES_BULK_COPY_SUCCESS',
    failureKey: 'ERROR_COPY_FAILED',
};

const deleteMessages: OutcomeMessages = {
    singleSuccessKey: 'ACTION_DELETE_SUCCESS',
    multipleSuccessKey: 'FILES_BULK_DELETE_SUCCESS',
    failureKey: 'ERROR_DELETE_FAILED',
};

const favoriteMessages: OutcomeMessages = {
    singleSuccessKey: 'FILES_FAVORITE_SUCCESS',
    multipleSuccessKey: 'FILES_BULK_FAVORITE_SUCCESS',
    failureKey: 'ERROR_FAVORITE_FAILED',
};

const renameMessages: OutcomeMessages = {
    singleSuccessKey: 'ACTION_RENAME_SUCCESS',
    multipleSuccessKey: 'ACTION_RENAME_SUCCESS',
    failureKey: 'ERROR_RENAME_FAILED',
};

const promoteToHotMessages: OutcomeMessages = {
    singleSuccessKey: 'FILE_PROMOTE_TO_HOT_SUCCESS',
    multipleSuccessKey: 'FILE_PROMOTE_TO_HOT_SUCCESS',
    failureKey: 'ERROR_PROMOTE_TO_HOT_FAILED',
};

export const useFileOperations = () => {
    const { moveFile, copyFile, deleteFile, renameFile, setFilesStarred, promoteFileToHot } =
        useFile();
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();

    const notifyBulkOutcome = useBulkOutcomeNotifier();
    const { confirmLargeZip } = useZipDownloadConfirmation();
    const isDownloadCheckInFlightRef = useRef(false);

    const notifyOutcome = useCallback(
        (outcome: BulkOutcome, messages: OutcomeMessages) =>
            notifyBulkOutcome(
                {
                    succeededCount: outcome.succeededFiles.length,
                    failedCount: outcome.failedFiles.length,
                    firstFailureMessage: outcome.firstFailureMessage,
                },
                messages
            ),
        [notifyBulkOutcome]
    );

    const runAndNotify = useCallback(
        async (
            files: FileData[],
            operation: (file: FileData) => Promise<unknown>,
            messages: OutcomeMessages
        ): Promise<BulkOutcome> => {
            const outcome = await runBulkOperation(files, operation);
            notifyOutcome(outcome, messages);
            return outcome;
        },
        [notifyOutcome]
    );

    const moveFiles = useCallback(
        (files: FileData[], destination: FolderPickerResult) =>
            runAndNotify(
                files,
                (file) => moveFile(file.id, destination.folderId, destination.path),
                moveMessages
            ),
        [moveFile, runAndNotify]
    );

    const copyFiles = useCallback(
        (files: FileData[], destination: FolderPickerResult) =>
            runAndNotify(
                files,
                (file) => copyFile(file.id, destination.folderId, destination.path),
                copyMessages
            ),
        [copyFile, runAndNotify]
    );

    const deleteFiles = useCallback(
        (files: FileData[], permanent = false) =>
            runAndNotify(files, (file) => deleteFile(file.id, permanent), deleteMessages),
        [deleteFile, runAndNotify]
    );

    const renameSingleFile = useCallback(
        (file: FileData, newName: string) =>
            runAndNotify([file], (target) => renameFile(target.id, newName), renameMessages),
        [renameFile, runAndNotify]
    );

    const promoteFilesToHot = useCallback(
        (files: FileData[]) =>
            runAndNotify(files, (file) => promoteFileToHot(file.id), promoteToHotMessages),
        [promoteFileToHot, runAndNotify]
    );

    const toggleFavorites = useCallback(
        async (files: FileData[]): Promise<BulkOutcome> => {
            if (files.length === 0) return { succeededFiles: [], failedFiles: [] };
            const shouldUnfavorite = files.every((file) => file.starred);
            try {
                const updatedIds = await setFilesStarred(
                    files.map((file) => file.id),
                    !shouldUnfavorite
                );
                const outcome: BulkOutcome = {
                    succeededFiles: files.filter((file) => updatedIds.includes(file.id)),
                    failedFiles: [],
                };
                notifyOutcome(outcome, favoriteMessages);
                return outcome;
            } catch (error) {
                const outcome: BulkOutcome = {
                    succeededFiles: [],
                    failedFiles: files,
                    firstFailureMessage: extractBackendErrorMessage(error),
                };
                notifyOutcome(outcome, favoriteMessages);
                return outcome;
            }
        },
        [setFilesStarred, notifyOutcome]
    );

    const downloadFiles = useCallback(
        async (files: FileData[]): Promise<void> => {
            const [firstFile] = files;
            if (!firstFile) return;
            const isSingleFolder = files.length === 1 && firstFile.type === FileType.Directory;
            if (isDownloadCheckInFlightRef.current) return;
            isDownloadCheckInFlightRef.current = true;
            try {
                if (files.length === 1 && !isSingleFolder) {
                    await probeFileDownload(firstFile.id);
                    triggerBrowserDownload(getFileDownloadUrl(firstFile.id), firstFile.name);
                    return;
                }
                const summary = await getFilesZipDownloadSummary(files.map((file) => file.id));
                if (isLargeZipDownload(summary) && !(await confirmLargeZip(summary))) return;
                if (isSingleFolder) {
                    triggerBrowserDownload(getFileDownloadUrl(firstFile.id), firstFile.name);
                    return;
                }
                triggerBrowserDownload(getFilesZipDownloadUrl(files.map((file) => file.id)));
            } catch (error) {
                enqueueSnackbar(extractBackendErrorMessage(error) ?? t('ERROR_DOWNLOAD_FAILED'), {
                    variant: 'error',
                });
            } finally {
                isDownloadCheckInFlightRef.current = false;
            }
        },
        [confirmLargeZip, enqueueSnackbar, t]
    );

    const copyPaths = useCallback(
        async (files: FileData[]) => {
            const clipboard = typeof navigator === 'undefined' ? undefined : navigator.clipboard;
            if (!clipboard?.writeText) {
                enqueueSnackbar(t('ERROR_COPY_PATH_FAILED'), { variant: 'error' });
                return;
            }
            try {
                await clipboard.writeText(files.map((file) => file.path).join('\n'));
                enqueueSnackbar(t('FILES_COPY_PATH_SUCCESS'), { variant: 'success' });
            } catch {
                enqueueSnackbar(t('ERROR_COPY_PATH_FAILED'), { variant: 'error' });
            }
        },
        [enqueueSnackbar, t]
    );

    return {
        moveFiles,
        copyFiles,
        deleteFiles,
        renameSingleFile,
        promoteFilesToHot,
        toggleFavorites,
        downloadFiles,
        copyPaths,
    };
};

export default useFileOperations;
