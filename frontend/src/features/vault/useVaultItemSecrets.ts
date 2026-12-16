import { useCallback, useEffect, useRef, useState } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { getVaultItemPassword } from '@/service/vault';
import useVaultClipboard from './useVaultClipboard';
import useVaultErrorNotice from './useVaultErrorNotice';
import useVaultRequest from './useVaultRequest';

export const passwordRevealDurationMs = 15_000;

/**
 * Senha de um item sob demanda: "revelar" mantém o texto em estado por 15 s e depois o descarta;
 * "copiar" busca a senha, grava na área de transferência e a descarta sem guardá-la.
 * A senha nunca entra no cache de consultas.
 */
const useVaultItemSecrets = (itemId: number) => {
    const { t } = useI18n();
    const runVaultRequest = useVaultRequest();
    const copyToClipboard = useVaultClipboard();
    const notifyVaultError = useVaultErrorNotice();
    const hideTimeoutRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
    const [revealedPassword, setRevealedPassword] = useState<string | undefined>(undefined);
    const [revealExpiresAt, setRevealExpiresAt] = useState<string | undefined>(undefined);
    const [isFetchingPassword, setIsFetchingPassword] = useState(false);

    const hidePassword = useCallback(() => {
        clearTimeout(hideTimeoutRef.current);
        setRevealedPassword(undefined);
        setRevealExpiresAt(undefined);
    }, []);

    useEffect(() => hidePassword, [hidePassword, itemId]);

    const fetchPassword = useCallback(async (): Promise<string | undefined> => {
        setIsFetchingPassword(true);
        try {
            const passwordResponse = await runVaultRequest((token) =>
                getVaultItemPassword(itemId, token)
            );
            return passwordResponse.password;
        } catch (error) {
            notifyVaultError(error, t('VAULT_PASSWORD_FETCH_FAILED'));
            return undefined;
        } finally {
            setIsFetchingPassword(false);
        }
    }, [itemId, runVaultRequest, notifyVaultError, t]);

    const revealPassword = useCallback(async () => {
        const fetchedPassword = await fetchPassword();
        if (fetchedPassword === undefined) return;
        clearTimeout(hideTimeoutRef.current);
        setRevealedPassword(fetchedPassword);
        setRevealExpiresAt(new Date(Date.now() + passwordRevealDurationMs).toISOString());
        hideTimeoutRef.current = setTimeout(hidePassword, passwordRevealDurationMs);
    }, [fetchPassword, hidePassword]);

    const copyPassword = useCallback(async () => {
        const fetchedPassword = await fetchPassword();
        if (fetchedPassword === undefined) return;
        await copyToClipboard(fetchedPassword, t('VAULT_PASSWORD_COPIED'));
    }, [fetchPassword, copyToClipboard, t]);

    return {
        revealedPassword,
        revealExpiresAt,
        isFetchingPassword,
        revealPassword,
        hidePassword,
        copyPassword,
    };
};

export default useVaultItemSecrets;
