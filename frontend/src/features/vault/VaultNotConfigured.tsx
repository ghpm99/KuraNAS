import { Alert, Button, Typography } from '@mui/material';
import { ShieldCheck } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import styles from './VaultScreen.module.css';

type VaultNotConfiguredProps = {
    onStartSetup: () => void;
};

const VaultNotConfigured = ({ onStartSetup }: VaultNotConfiguredProps) => {
    const { t } = useI18n();

    return (
        <section className={styles.centeredPanel} aria-label={t('VAULT_NOT_CONFIGURED_TITLE')}>
            <ShieldCheck size={32} aria-hidden="true" />
            <Typography variant="h2" className={styles.panelTitle}>
                {t('VAULT_NOT_CONFIGURED_TITLE')}
            </Typography>
            <Typography variant="body2" color="text.secondary">
                {t('VAULT_NOT_CONFIGURED_DESCRIPTION')}
            </Typography>
            <Alert severity="warning">{t('VAULT_KEY_BACKUP_WARNING')}</Alert>
            <Button variant="contained" onClick={onStartSetup}>
                {t('VAULT_SETUP_START')}
            </Button>
        </section>
    );
};

export default VaultNotConfigured;
