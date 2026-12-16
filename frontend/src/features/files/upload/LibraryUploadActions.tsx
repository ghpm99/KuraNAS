import { useState } from 'react';
import { useSnackbar } from 'notistack';
import { Button, Tooltip } from '@mui/material';
import { FolderOpen, Upload } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import FolderPicker, { type FolderPickerResult } from '@/components/folderPicker/folderPicker';
import { getFileByDiskPath } from '@/service/files';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { LibraryCategory } from '@/types/libraries';
import useLibraryFilePicker from './useLibraryFilePicker';
import styles from './LibraryUploadActions.module.css';

interface LibraryUploadActionsProps {
    category: LibraryCategory;
}

const LibraryUploadActions = ({ category }: LibraryUploadActionsProps) => {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const [isFolderPickerOpen, setIsFolderPickerOpen] = useState(false);

    const resolveFolderIdByPath = async (folderPath: string) => {
        try {
            return (await getFileByDiskPath(folderPath)).id;
        } catch (error) {
            const errorMessage = extractBackendErrorMessage(error) ?? t('FOLDER_PICKER_LOAD_ERROR');
            enqueueSnackbar(errorMessage, { variant: 'error' });
            return undefined;
        }
    };

    const { isReady, isFolderNotConfigured, openFilePicker, openFilePickerFor, filePickerInput } =
        useLibraryFilePicker(category, `${category}-file-picker`, resolveFolderIdByPath);

    const disabledReason = isFolderNotConfigured ? t('LIBRARY_UPLOAD_NOT_CONFIGURED') : '';

    const uploadToPickedFolder = (pickedFolder: FolderPickerResult) => {
        setIsFolderPickerOpen(false);
        if (pickedFolder.folderId === undefined && !pickedFolder.path) return;
        openFilePickerFor(pickedFolder);
    };

    return (
        <>
            <Tooltip title={disabledReason}>
                <span>
                    <Button
                        size="small"
                        className={styles.actionButton}
                        variant="outlined"
                        startIcon={<Upload size={16} />}
                        disabled={!isReady}
                        onClick={openFilePicker}
                    >
                        {t('UPLOAD_FILE')}
                    </Button>
                </span>
            </Tooltip>
            <Button
                size="small"
                className={styles.actionButton}
                variant="outlined"
                startIcon={<FolderOpen size={16} />}
                onClick={() => setIsFolderPickerOpen(true)}
            >
                {t('UPLOAD_TO_OTHER_FOLDER')}
            </Button>
            {filePickerInput}
            <FolderPicker
                open={isFolderPickerOpen}
                mode="upload"
                onClose={() => setIsFolderPickerOpen(false)}
                onSelect={uploadToPickedFolder}
            />
        </>
    );
};

export default LibraryUploadActions;
