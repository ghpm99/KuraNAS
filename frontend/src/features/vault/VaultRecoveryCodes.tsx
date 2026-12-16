import { Alert, Button, Checkbox, FormControlLabel, Stack, Typography } from '@mui/material';
import { Copy, Download } from 'lucide-react';
import { useState } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import styles from './VaultScreen.module.css';
import { downloadRecoveryCodes, joinRecoveryCodes } from './buildRecoveryCodesFile';
import useVaultClipboard from './useVaultClipboard';

type VaultRecoveryCodesProps = {
    recoveryCodes: string[];
    continueLabel: string;
    onContinue: () => void;
};

/**
 * Shows the one-time recovery codes with copy and download actions; "Continue" stays
 * disabled until the user confirms having saved them.
 */
const VaultRecoveryCodes = ({
    recoveryCodes,
    continueLabel,
    onContinue,
}: VaultRecoveryCodesProps) => {
    const { t } = useI18n();
    const copyToClipboard = useVaultClipboard();
    const [hasSavedCodes, setHasSavedCodes] = useState(false);

    return (
        <section className={styles.centeredPanel} aria-label={t('VAULT_RECOVERY_CODES_TITLE')}>
            <Typography variant="h2" className={styles.panelTitle}>
                {t('VAULT_RECOVERY_CODES_TITLE')}
            </Typography>
            <Alert severity="warning">{t('VAULT_RECOVERY_CODES_WARNING')}</Alert>
            <ul className={styles.recoveryCodeList} aria-label={t('VAULT_RECOVERY_CODES_TITLE')}>
                {recoveryCodes.map((recoveryCode) => (
                    <li key={recoveryCode}>{recoveryCode}</li>
                ))}
            </ul>
            <Stack direction="row" spacing={1} sx={{ justifyContent: 'center' }}>
                <Button
                    size="small"
                    variant="outlined"
                    startIcon={<Copy size={16} />}
                    onClick={() =>
                        void copyToClipboard(
                            joinRecoveryCodes(recoveryCodes),
                            t('VAULT_RECOVERY_CODES_COPIED')
                        )
                    }
                >
                    {t('COPY')}
                </Button>
                <Button
                    size="small"
                    variant="outlined"
                    startIcon={<Download size={16} />}
                    onClick={() => downloadRecoveryCodes(recoveryCodes)}
                >
                    {t('VAULT_RECOVERY_CODES_DOWNLOAD')}
                </Button>
            </Stack>
            <FormControlLabel
                control={
                    <Checkbox
                        checked={hasSavedCodes}
                        onChange={(event) => setHasSavedCodes(event.target.checked)}
                    />
                }
                label={t('VAULT_RECOVERY_CODES_SAVED')}
            />
            <Button variant="contained" disabled={!hasSavedCodes} onClick={onContinue}>
                {continueLabel}
            </Button>
        </section>
    );
};

export default VaultRecoveryCodes;
