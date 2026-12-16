import { useEffect, type ReactNode } from 'react';
import VaultSessionProvider from './VaultSessionProvider';
import { useVaultSession } from './vaultSessionContext';
import { testSessionExpiresAt, testSessionToken } from './vaultTestFixtures';

const SessionStarter = ({ children }: { children: ReactNode }) => {
    const { sessionToken, startSession } = useVaultSession();

    useEffect(() => {
        startSession(testSessionToken, testSessionExpiresAt);
    }, [startSession]);

    return sessionToken ? <>{children}</> : null;
};

const WithOpenVaultSession = ({ children }: { children: ReactNode }) => (
    <VaultSessionProvider>
        <SessionStarter>{children}</SessionStarter>
    </VaultSessionProvider>
);

export default WithOpenVaultSession;
