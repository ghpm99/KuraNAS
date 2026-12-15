import { Alert, Button } from '@mui/material';
import { Download } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { getFileDownloadUrl } from '@/service/files';

type DocumentFailedNoticeProps = {
    fileId: number;
    serverError?: string;
};

const DocumentFailedNotice = ({ fileId, serverError }: DocumentFailedNoticeProps) => {
    const { t } = useI18n();

    return (
        <Alert
            severity="error"
            action={
                <Button
                    color="inherit"
                    size="small"
                    startIcon={<Download size={16} />}
                    href={getFileDownloadUrl(fileId)}
                    download
                >
                    {t('DOCUMENTS_VIEWER_DOWNLOAD')}
                </Button>
            }
        >
            {t('DOCUMENTS_VIEWER_FAILED')}
            {serverError ? <div>{serverError}</div> : null}
        </Alert>
    );
};

export default DocumentFailedNotice;
