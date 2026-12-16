import { useCallback } from 'react';
import type { VaultResponse } from '@/service/vault';
import { isVaultLockedError } from './vaultErrors';
import { useVaultSession } from './vaultSessionContext';

/**
 * Devolve `runVaultRequest(call)`: executa uma chamada do cofre com o token da sessão em memória,
 * renova o prazo de inatividade pelo cabeçalho da resposta e, se o servidor responder
 * `401 locked`, encerra a sessão local (a tela volta ao estado trancado) e repassa o erro.
 */
const useVaultRequest = () => {
    const { sessionToken, renewSession, endSession } = useVaultSession();

    return useCallback(
        async <TData>(call: (sessionToken: string) => Promise<VaultResponse<TData>>) => {
            if (!sessionToken) throw new Error('vault is locked');
            try {
                const response = await call(sessionToken);
                if (response.sessionExpiresAt) renewSession(response.sessionExpiresAt);
                return response.data;
            } catch (error) {
                if (isVaultLockedError(error)) endSession();
                throw error;
            }
        },
        [sessionToken, renewSession, endSession]
    );
};

export default useVaultRequest;
