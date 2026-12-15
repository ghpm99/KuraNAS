import { useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import { Button, Tooltip } from '@mui/material';
import { FolderPlus, Upload } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { documentsQueryKey } from '@/shared/queryKeys/fileQueryKeys';
import { createFolder } from '@/service/files';
import CreateFolderDialog from '@/features/files/fileActions/createFolderDialog';
import { extractBackendErrorMessage } from '@/features/files/fileActions/bulkOutcome';
import useDocumentsFilePicker from './useDocumentsFilePicker';

interface DocumentsUploadActionsProps {
    selectedFolderId?: number;
}

const DocumentsUploadActions = ({ selectedFolderId }: DocumentsUploadActionsProps) => {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const queryClient = useQueryClient();
    const { isReady, destinationFolderId, isFolderNotConfigured, openFilePicker, filePickerInput } =
        useDocumentsFilePicker(selectedFolderId, 'documents-file-picker');
    const [isCreateFolderOpen, setIsCreateFolderOpen] = useState(false);

    const disabledReason = isFolderNotConfigured ? t('DOCUMENTS_ACTIONS_NOT_CONFIGURED') : '';

    const confirmFolderCreation = async (folderName: string) => {
        try {
            await createFolder(folderName, destinationFolderId);
        } catch (error) {
            const errorMessage =
                extractBackendErrorMessage(error) ?? t('ERROR_CREATE_FOLDER_FAILED');
            enqueueSnackbar(errorMessage, { variant: 'error' });
            return { errorMessage };
        }
        await queryClient.invalidateQueries({ queryKey: [documentsQueryKey] });
        enqueueSnackbar(t('ACTION_CREATE_FOLDER_SUCCESS'), { variant: 'success' });
        setIsCreateFolderOpen(false);
        return { errorMessage: null };
    };

    return (
        <>
            <Tooltip title={disabledReason}>
                <span>
                    <Button
                        size="small"
                        variant="outlined"
                        startIcon={<Upload size={16} />}
                        disabled={!isReady}
                        onClick={openFilePicker}
                    >
                        {t('UPLOAD_FILE')}
                    </Button>
                </span>
            </Tooltip>
            <Tooltip title={disabledReason}>
                <span>
                    <Button
                        size="small"
                        variant="outlined"
                        startIcon={<FolderPlus size={16} />}
                        disabled={!isReady}
                        onClick={() => setIsCreateFolderOpen(true)}
                    >
                        {t('NEW_FOLDER')}
                    </Button>
                </span>
            </Tooltip>
            {filePickerInput}
            <CreateFolderDialog
                isOpen={isCreateFolderOpen}
                onClose={() => setIsCreateFolderOpen(false)}
                onConfirm={confirmFolderCreation}
            />
        </>
    );
};

export default DocumentsUploadActions;
