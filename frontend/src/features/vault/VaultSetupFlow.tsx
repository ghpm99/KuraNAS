import { Alert, Button, CircularProgress, Typography } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import styles from './VaultScreen.module.css';
import VaultCodeInput from './VaultCodeInput';
import VaultRecoveryCodes from './VaultRecoveryCodes';
import useVaultSetupFlow from './useVaultSetupFlow';

type VaultSetupFlowProps = {
    onFinished: () => void;
    onCancel?: () => void;
};

const VaultSetupFlow = ({ onFinished, onCancel }: VaultSetupFlowProps) => {
    const { t } = useI18n();
    const {
        setup,
        isStartingSetup,
        setupErrorMessage,
        retrySetup,
        confirmCode,
        isConfirming,
        confirmErrorMessage,
        failedConfirmationCount,
        recoveryCodes,
        finishSetup,
    } = useVaultSetupFlow();

    const cancelButton = onCancel ? (
        <Button size="small" onClick={onCancel}>
            {t('ACTION_CANCEL')}
        </Button>
    ) : null;

    if (recoveryCodes) {
        return (
            <VaultRecoveryCodes
                recoveryCodes={recoveryCodes}
                continueLabel={t('VAULT_SETUP_CONTINUE')}
                onContinue={() => {
                    finishSetup();
                    onFinished();
                }}
            />
        );
    }

    if (setupErrorMessage !== undefined) {
        return (
            <section className={styles.centeredPanel}>
                <Alert severity="error" role="alert">
                    {setupErrorMessage || t('VAULT_SETUP_FAILED')}
                </Alert>
                <Button variant="outlined" onClick={retrySetup}>
                    {t('TRY_AGAIN')}
                </Button>
                {cancelButton}
            </section>
        );
    }

    if (isStartingSetup || !setup) {
        return (
            <section className={styles.centeredPanel} aria-busy="true">
                <CircularProgress size={24} />
                <Typography variant="body2">{t('VAULT_SETUP_LOADING')}</Typography>
            </section>
        );
    }

    return (
        <section className={styles.centeredPanel} aria-label={t('VAULT_SETUP_TITLE')}>
            <Typography variant="h2" className={styles.panelTitle}>
                {t('VAULT_SETUP_TITLE')}
            </Typography>
            <Typography variant="body2" color="text.secondary">
                {t('VAULT_SETUP_SCAN_INSTRUCTIONS')}
            </Typography>
            <img
                className={styles.qrCode}
                src={`data:image/png;base64,${setup.qr_png_base64}`}
                alt={t('VAULT_SETUP_QR_ALT')}
            />
            <Typography variant="caption" color="text.secondary">
                {t('VAULT_SETUP_SECRET_LABEL')}
            </Typography>
            <code className={styles.secretText}>{setup.secret}</code>
            {confirmErrorMessage !== undefined ? (
                <Alert severity="error" role="alert">
                    {confirmErrorMessage || t('VAULT_SETUP_CONFIRM_FAILED')}
                </Alert>
            ) : null}
            <VaultCodeInput
                key={failedConfirmationCount}
                label={t('VAULT_SETUP_CODE_LABEL')}
                isDisabled={isConfirming}
                onComplete={confirmCode}
            />
            {cancelButton}
        </section>
    );
};

export default VaultSetupFlow;
