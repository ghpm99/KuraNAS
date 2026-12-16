import { IconButton, Tooltip } from '@mui/material';
import { Download } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { FileData } from '@/features/files/providers/fileProvider/fileContext';
import useFileOperations from './useFileOperations';

/**
 * Icon button that downloads `file` (a folder goes out as a zip, asking confirmation when large).
 */
const FileDownloadButton = ({ file }: { file: FileData }) => {
    const { t } = useI18n();
    const { downloadFiles } = useFileOperations();

    return (
        <Tooltip title={t('DOWNLOAD')}>
            <IconButton
                size="small"
                aria-label={t('DOWNLOAD')}
                onClick={() => void downloadFiles([file])}
            >
                <Download size={18} />
            </IconButton>
        </Tooltip>
    );
};

export default FileDownloadButton;
