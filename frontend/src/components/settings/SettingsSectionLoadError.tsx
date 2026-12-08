import { Alert, Button } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';

type SettingsSectionLoadErrorProps = {
    error?: unknown;
    fallbackMessageKey: string;
    onRetry: () => void;
};

const SettingsSectionLoadError = ({
    error,
    fallbackMessageKey,
    onRetry,
}: SettingsSectionLoadErrorProps) => {
    const { t } = useI18n();
    return (
        <Alert
            severity="error"
            action={
                <Button color="inherit" size="small" onClick={onRetry}>
                    {t('SETTINGS_SECTION_RETRY')}
                </Button>
            }
        >
            {extractBackendErrorMessage(error) ?? t(fallbackMessageKey)}
        </Alert>
    );
};

export default SettingsSectionLoadError;
