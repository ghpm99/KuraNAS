import { Link } from 'react-router-dom';
import { Button } from '@mui/material';
import { FileText, Upload } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import EmptyState from '@/components/emptyState/emptyState';
import { appRoutes } from '@/app/routes';
import useDocumentsFilePicker from './useDocumentsFilePicker';

interface DocumentsLibraryEmptyStateProps {
    selectedFolderId?: number;
}

const librariesSettingsUrl = `${appRoutes.settings}#libraries`;

const DocumentsLibraryEmptyState = ({ selectedFolderId }: DocumentsLibraryEmptyStateProps) => {
    const { t } = useI18n();
    const { isReady, isFolderNotConfigured, openFilePicker, filePickerInput } =
        useDocumentsFilePicker(selectedFolderId, 'documents-empty-file-picker');

    return (
        <EmptyState
            icon={<FileText size={32} aria-hidden="true" />}
            title={t('DOCUMENTS_EMPTY_TITLE')}
            description={t('DOCUMENTS_EMPTY_DESCRIPTION')}
            actions={
                <>
                    <Button
                        size="small"
                        variant="contained"
                        startIcon={<Upload size={16} />}
                        disabled={!isReady}
                        onClick={openFilePicker}
                    >
                        {t('DOCUMENTS_EMPTY_UPLOAD')}
                    </Button>
                    {isFolderNotConfigured ? (
                        <Button
                            size="small"
                            variant="outlined"
                            component={Link}
                            to={librariesSettingsUrl}
                        >
                            {t('DOCUMENTS_EMPTY_CONFIGURE_FOLDER')}
                        </Button>
                    ) : null}
                    {filePickerInput}
                </>
            }
        />
    );
};

export default DocumentsLibraryEmptyState;
