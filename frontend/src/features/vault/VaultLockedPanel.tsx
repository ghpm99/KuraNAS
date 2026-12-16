import { Alert, Button, Stack, Typography } from '@mui/material';
import { Lock } from 'lucide-react';
import { useState } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import styles from './VaultScreen.module.css';
import VaultCodeInput from './VaultCodeInput';
import VaultRecoveryCodeForm from './VaultRecoveryCodeForm';
import { formatCountdown } from './formatCountdown';
import useSecondsUntil from './useSecondsUntil';
import useVaultUnlock from './useVaultUnlock';

type VaultLockedPanelProps = {
    lockedUntil?: string | null;
};

const VaultLockedPanel = ({ lockedUntil }: VaultLockedPanelProps) => {
    const { t } = useI18n();
    const { unlock, isUnlocking, failure, failedAttemptCount } = useVaultUnlock();
    const [isUsingRecoveryCode, setIsUsingRecoveryCode] = useState(false);

    const secondsUntilUnblocked = useSecondsUntil(failure?.lockedUntil ?? lockedUntil ?? undefined);
    const isBlocked = secondsUntilUnblocked > 0;
    const isFailureVisible = failure !== undefined && !isBlocked;

    const renderFailure = () => {
        if (isBlocked) {
            return (
                <Alert severity="warning" role="alert">
                    {failure?.message ?? t('VAULT_UNLOCK_BLOCKED')}{' '}
                    {t('VAULT_UNLOCK_BLOCKED_COUNTDOWN', {
                        time: formatCountdown(secondsUntilUnblocked),
                    })}
                </Alert>
            );
        }
        if (!isFailureVisible) return null;
        return (
            <Alert severity="error" role="alert">
                {failure.message ?? t('VAULT_UNLOCK_FAILED')}
                {failure.remainingAttempts !== undefined
                    ? ` ${t('VAULT_UNLOCK_REMAINING_ATTEMPTS', {
                          count: String(failure.remainingAttempts),
                      })}`
                    : null}
            </Alert>
        );
    };

    return (
        <section className={styles.centeredPanel} aria-label={t('VAULT_LOCKED_TITLE')}>
            <Lock size={32} aria-hidden="true" />
            <Typography variant="h2" className={styles.panelTitle}>
                {t('VAULT_LOCKED_TITLE')}
            </Typography>
            <Typography variant="body2" color="text.secondary">
                {isUsingRecoveryCode
                    ? t('VAULT_LOCKED_RECOVERY_DESCRIPTION')
                    : t('VAULT_LOCKED_DESCRIPTION')}
            </Typography>
            {renderFailure()}
            {isUsingRecoveryCode ? (
                <VaultRecoveryCodeForm
                    key={failedAttemptCount}
                    isDisabled={isBlocked || isUnlocking}
                    onSubmit={(recoveryCode) => unlock({ recovery_code: recoveryCode })}
                />
            ) : (
                <VaultCodeInput
                    key={failedAttemptCount}
                    label={t('VAULT_CODE_LABEL')}
                    isDisabled={isBlocked || isUnlocking}
                    onComplete={(code) => unlock({ code })}
                />
            )}
            <Stack direction="row" sx={{ justifyContent: 'center' }}>
                <Button
                    size="small"
                    onClick={() =>
                        setIsUsingRecoveryCode((isCurrentlyRecovery) => !isCurrentlyRecovery)
                    }
                >
                    {isUsingRecoveryCode
                        ? t('VAULT_USE_AUTHENTICATOR_CODE')
                        : t('VAULT_USE_RECOVERY_CODE')}
                </Button>
            </Stack>
        </section>
    );
};

export default VaultLockedPanel;
