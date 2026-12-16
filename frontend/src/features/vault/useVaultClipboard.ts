import { useSnackbar } from 'notistack';
import { useCallback } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';

/**
 * Devolve `copyToClipboard(text, successMessage)`: grava na área de transferência e avisa
 * sucesso ou falha por snackbar. O texto copiado nunca é guardado nem registrado.
 */
const useVaultClipboard = () => {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();

    return useCallback(
        async (textToCopy: string, successMessage: string): Promise<boolean> => {
            try {
                await navigator.clipboard.writeText(textToCopy);
                enqueueSnackbar(successMessage, { variant: 'success' });
                return true;
            } catch {
                enqueueSnackbar(t('VAULT_COPY_FAILED'), { variant: 'error' });
                return false;
            }
        },
        [enqueueSnackbar, t]
    );
};

export default useVaultClipboard;
