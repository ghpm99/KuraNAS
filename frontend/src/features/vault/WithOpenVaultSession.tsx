import { useEffect, type ReactNode } from 'react';
import VaultSessionProvider from './VaultSessionProvider';
import { useVaultSession } from './vaultSessionContext';
import { testSessionExpiresAt, testSessionToken } from './vaultTestFixtures';

type SessionStarterProps = {
    sessionExpiresAt: string;
    children: ReactNode;
};

const SessionStarter = ({ sessionExpiresAt, children }: SessionStarterProps) => {
    const { sessionToken, startSession } = useVaultSession();

    useEffect(() => {
        startSession(testSessionToken, sessionExpiresAt);
    }, [startSession, sessionExpiresAt]);

    return sessionToken ? <>{children}</> : null;
};

type WithOpenVaultSessionProps = {
    sessionExpiresAt?: string;
    children: ReactNode;
};

const WithOpenVaultSession = ({
    sessionExpiresAt = testSessionExpiresAt,
    children,
}: WithOpenVaultSessionProps) => (
    <VaultSessionProvider>
        <SessionStarter sessionExpiresAt={sessionExpiresAt}>{children}</SessionStarter>
    </VaultSessionProvider>
);

export default WithOpenVaultSession;
