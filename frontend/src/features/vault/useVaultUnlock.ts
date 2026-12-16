import { useMutation } from '@tanstack/react-query';
import { useState } from 'react';
import { unlockVault } from '@/service/vault';
import type { VaultUnlockCredentials, VaultUnlockFailure } from '@/types/vault';
import { readVaultUnlockFailure } from './vaultErrors';
import { useVaultSession } from './vaultSessionContext';

const useVaultUnlock = () => {
    const { startSession } = useVaultSession();
    const [failedAttemptCount, setFailedAttemptCount] = useState(0);

    const unlockMutation = useMutation({
        mutationFn: (credentials: VaultUnlockCredentials) => unlockVault(credentials),
        onSuccess: (session) => startSession(session.session_token, session.session_expires_at),
        onError: () => setFailedAttemptCount((currentCount) => currentCount + 1),
    });

    const failure: VaultUnlockFailure | undefined = unlockMutation.isError
        ? readVaultUnlockFailure(unlockMutation.error)
        : undefined;

    return {
        unlock: unlockMutation.mutate,
        isUnlocking: unlockMutation.isPending,
        failure,
        failedAttemptCount,
    };
};

export default useVaultUnlock;
