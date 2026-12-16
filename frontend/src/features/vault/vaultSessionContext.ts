import { createContext, useContext } from 'react';

export type VaultSessionContextValue = {
    sessionToken: string | undefined;
    sessionExpiresAt: string | undefined;
    startSession: (sessionToken: string, sessionExpiresAt: string) => void;
    renewSession: (sessionExpiresAt: string) => void;
    endSession: () => void;
};

const noSession: VaultSessionContextValue = {
    sessionToken: undefined,
    sessionExpiresAt: undefined,
    startSession: () => undefined,
    renewSession: () => undefined,
    endSession: () => undefined,
};

export const VaultSessionContext = createContext<VaultSessionContextValue>(noSession);

export const useVaultSession = (): VaultSessionContextValue => useContext(VaultSessionContext);
