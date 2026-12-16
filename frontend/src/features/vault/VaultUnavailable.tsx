import { Alert, AlertTitle, Button } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import styles from './VaultScreen.module.css';

type VaultUnavailableProps = {
    serverMessage?: string;
    onRetry: () => void;
};

const VaultUnavailable = ({ serverMessage, onRetry }: VaultUnavailableProps) => {
    const { t } = useI18n();

    return (
        <section className={styles.centeredPanel}>
            <Alert severity="error" role="alert">
                <AlertTitle>{t('VAULT_UNAVAILABLE_TITLE')}</AlertTitle>
                {serverMessage}
                <p>{t('VAULT_UNAVAILABLE_HINT')}</p>
            </Alert>
            <Button variant="outlined" onClick={onRetry}>
                {t('TRY_AGAIN')}
            </Button>
        </section>
    );
};

export default VaultUnavailable;
