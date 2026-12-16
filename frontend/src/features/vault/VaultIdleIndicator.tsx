import { Typography } from '@mui/material';
import { Timer } from 'lucide-react';
import { useEffect, useRef } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { listVaultItems } from '@/service/vault';
import styles from './VaultScreen.module.css';
import { formatCountdown } from './formatCountdown';
import useSecondsUntil from './useSecondsUntil';
import useVaultRequest from './useVaultRequest';
import { useVaultSession } from './vaultSessionContext';

/**
 * Tempo até o cofre trancar por inatividade. Ao zerar, confirma com o servidor: se a sessão
 * de fato venceu, a resposta `401 locked` leva a tela ao estado trancado; se o relógio do
 * navegador estava adiantado, a resposta renova o prazo.
 */
const VaultIdleIndicator = () => {
    const { t } = useI18n();
    const { sessionExpiresAt } = useVaultSession();
    const runVaultRequest = useVaultRequest();
    const secondsUntilLock = useSecondsUntil(sessionExpiresAt);
    const lastConfirmedDeadlineRef = useRef<string | undefined>(undefined);

    useEffect(() => {
        if (!sessionExpiresAt || secondsUntilLock > 0) return;
        if (lastConfirmedDeadlineRef.current === sessionExpiresAt) return;
        lastConfirmedDeadlineRef.current = sessionExpiresAt;
        runVaultRequest((token) => listVaultItems('', 1, 1, token)).catch(() => undefined);
    }, [sessionExpiresAt, secondsUntilLock, runVaultRequest]);

    if (!sessionExpiresAt) return null;

    return (
        <Typography
            variant="caption"
            role="timer"
            className={styles.idleIndicator}
            aria-label={t('VAULT_IDLE_LABEL')}
        >
            <Timer size={14} aria-hidden="true" />
            {t('VAULT_IDLE_COUNTDOWN', { time: formatCountdown(secondsUntilLock) })}
        </Typography>
    );
};

export default VaultIdleIndicator;
