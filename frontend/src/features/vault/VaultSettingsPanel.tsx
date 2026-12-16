import { Button, Dialog, DialogContent, Typography } from '@mui/material';
import { KeyRound, RefreshCw } from 'lucide-react';
import { useState } from 'react';
import ConfirmDialog from '@/components/confirmDialog/ConfirmDialog';
import useI18n from '@/components/i18n/provider/i18nContext';
import styles from './VaultScreen.module.css';
import VaultRecoveryCodes from './VaultRecoveryCodes';
import VaultSetupFlow from './VaultSetupFlow';
import useVaultRecoveryCodesRegeneration from './useVaultRecoveryCodesRegeneration';

const VaultSettingsPanel = () => {
    const { t } = useI18n();
    const [isReconfiguring, setIsReconfiguring] = useState(false);
    const [isConfirmingRegeneration, setIsConfirmingRegeneration] = useState(false);
    const { regenerate, isRegenerating, newRecoveryCodes, discardNewRecoveryCodes } =
        useVaultRecoveryCodesRegeneration();

    const confirmRegeneration = () => {
        setIsConfirmingRegeneration(false);
        regenerate();
    };

    return (
        <section className={styles.settingsPanel} aria-label={t('VAULT_SETTINGS_TITLE')}>
            <Typography variant="h2" className={styles.panelTitle}>
                {t('VAULT_SETTINGS_TITLE')}
            </Typography>
            <div className={styles.settingsActions}>
                <Button
                    size="small"
                    variant="outlined"
                    startIcon={<KeyRound size={16} />}
                    onClick={() => setIsReconfiguring(true)}
                >
                    {t('VAULT_RECONFIGURE_ACTION')}
                </Button>
                <Button
                    size="small"
                    variant="outlined"
                    startIcon={<RefreshCw size={16} />}
                    disabled={isRegenerating}
                    onClick={() => setIsConfirmingRegeneration(true)}
                >
                    {t('VAULT_RECOVERY_CODES_REGENERATE')}
                </Button>
            </div>
            <Dialog open={isReconfiguring} maxWidth="xs" fullWidth>
                <DialogContent>
                    <VaultSetupFlow
                        onFinished={() => setIsReconfiguring(false)}
                        onCancel={() => setIsReconfiguring(false)}
                    />
                </DialogContent>
            </Dialog>
            <ConfirmDialog
                isOpen={isConfirmingRegeneration}
                title={t('VAULT_RECOVERY_CODES_REGENERATE_TITLE')}
                message={t('VAULT_RECOVERY_CODES_REGENERATE_MESSAGE')}
                confirmLabel={t('VAULT_RECOVERY_CODES_REGENERATE')}
                isDestructive
                onCancel={() => setIsConfirmingRegeneration(false)}
                onConfirm={confirmRegeneration}
            />
            <Dialog open={newRecoveryCodes !== undefined} maxWidth="xs" fullWidth>
                <DialogContent>
                    {newRecoveryCodes ? (
                        <VaultRecoveryCodes
                            recoveryCodes={newRecoveryCodes}
                            continueLabel={t('VAULT_RECOVERY_CODES_DONE')}
                            onContinue={discardNewRecoveryCodes}
                        />
                    ) : null}
                </DialogContent>
            </Dialog>
        </section>
    );
};

export default VaultSettingsPanel;
