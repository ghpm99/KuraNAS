import { useQueryClient } from '@tanstack/react-query';
import { useCallback, useMemo, useState, type ReactNode } from 'react';
import { vaultItemsQueryKey, vaultStatusQueryKey } from './vaultQueryKeys';
import { VaultSessionContext } from './vaultSessionContext';

type VaultSessionState = {
    sessionToken: string;
    sessionExpiresAt: string;
};

type VaultSessionProviderProps = {
    children: ReactNode;
};

/**
 * Holds the vault session token in React memory only. Ending the session drops the token
 * and every cached vault item, so a locked vault never keeps anything on screen.
 */
const VaultSessionProvider = ({ children }: VaultSessionProviderProps) => {
    const queryClient = useQueryClient();
    const [session, setSession] = useState<VaultSessionState | undefined>(undefined);

    const startSession = useCallback((sessionToken: string, sessionExpiresAt: string) => {
        setSession({ sessionToken, sessionExpiresAt });
    }, []);

    const renewSession = useCallback((sessionExpiresAt: string) => {
        setSession((currentSession) =>
            currentSession ? { ...currentSession, sessionExpiresAt } : currentSession
        );
    }, []);

    const endSession = useCallback(() => {
        setSession(undefined);
        queryClient.removeQueries({ queryKey: vaultItemsQueryKey });
        void queryClient.invalidateQueries({ queryKey: vaultStatusQueryKey });
    }, [queryClient]);

    const contextValue = useMemo(
        () => ({
            sessionToken: session?.sessionToken,
            sessionExpiresAt: session?.sessionExpiresAt,
            startSession,
            renewSession,
            endSession,
        }),
        [session, startSession, renewSession, endSession]
    );

    return (
        <VaultSessionContext.Provider value={contextValue}>{children}</VaultSessionContext.Provider>
    );
};

export default VaultSessionProvider;
