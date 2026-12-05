import { Alert, Button } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import styles from './IndexingStatusPanel.module.css';

type IndexingBlockErrorProps = {
    error: unknown;
    fallbackMessageKey: string;
    onRetry: () => void;
};

const IndexingBlockError = ({ error, fallbackMessageKey, onRetry }: IndexingBlockErrorProps) => {
    const { t } = useI18n();
    return (
        <Alert
            severity="error"
            action={
                <Button color="inherit" size="small" onClick={onRetry}>
                    {t('SETTINGS_INDEXING_RETRY')}
                </Button>
            }
            className={styles.error}
        >
            {extractBackendErrorMessage(error) ?? t(fallbackMessageKey)}
        </Alert>
    );
};

export default IndexingBlockError;
