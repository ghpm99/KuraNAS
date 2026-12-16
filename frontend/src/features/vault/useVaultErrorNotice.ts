import { useSnackbar } from 'notistack';
import { useCallback } from 'react';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { isVaultLockedError } from './vaultErrors';

/**
 * Devolve `notifyVaultError(error, fallbackMessage)`: mostra a mensagem do servidor (ou a
 * própria quando não há resposta). Sessão trancada não gera aviso: a tela já voltou ao trancado.
 */
const useVaultErrorNotice = () => {
    const { enqueueSnackbar } = useSnackbar();

    return useCallback(
        (error: unknown, fallbackMessage: string) => {
            if (isVaultLockedError(error)) return;
            enqueueSnackbar(extractBackendErrorMessage(error) ?? fallbackMessage, {
                variant: 'error',
            });
        },
        [enqueueSnackbar]
    );
};

export default useVaultErrorNotice;
