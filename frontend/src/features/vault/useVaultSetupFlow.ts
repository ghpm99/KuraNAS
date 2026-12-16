import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
import { confirmVaultSetup, startVaultSetup } from '@/service/vault';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { VaultSetupConfirmationDto } from '@/types/vault';
import { isVaultLockedError } from './vaultErrors';
import { vaultStatusQueryKey } from './vaultQueryKeys';
import { useVaultSession } from './vaultSessionContext';

const useVaultSetupFlow = () => {
    const { sessionToken, startSession, endSession } = useVaultSession();
    const queryClient = useQueryClient();
    const hasRequestedSetupRef = useRef(false);
    const [confirmation, setConfirmation] = useState<VaultSetupConfirmationDto | undefined>(
        undefined
    );
    const [failedConfirmationCount, setFailedConfirmationCount] = useState(0);

    const setupMutation = useMutation({
        mutationFn: () => startVaultSetup(sessionToken),
        onError: (error) => {
            if (isVaultLockedError(error)) endSession();
        },
    });

    const confirmMutation = useMutation({
        mutationFn: (code: string) => confirmVaultSetup(code, sessionToken),
        onSuccess: setConfirmation,
        onError: (error) => {
            if (isVaultLockedError(error)) {
                endSession();
                return;
            }
            setFailedConfirmationCount((currentCount) => currentCount + 1);
        },
    });

    const { mutate: requestSetup } = setupMutation;

    useEffect(() => {
        if (hasRequestedSetupRef.current) return;
        hasRequestedSetupRef.current = true;
        requestSetup();
    }, [requestSetup]);

    const finishSetup = () => {
        if (!confirmation) return;
        startSession(confirmation.session_token, confirmation.session_expires_at);
        void queryClient.invalidateQueries({ queryKey: vaultStatusQueryKey });
    };

    return {
        setup: setupMutation.data,
        isStartingSetup: setupMutation.isPending || setupMutation.isIdle,
        setupErrorMessage: setupMutation.isError
            ? (extractBackendErrorMessage(setupMutation.error) ?? '')
            : undefined,
        retrySetup: () => requestSetup(),
        confirmCode: confirmMutation.mutate,
        isConfirming: confirmMutation.isPending,
        confirmErrorMessage: confirmMutation.isError
            ? (extractBackendErrorMessage(confirmMutation.error) ?? '')
            : undefined,
        failedConfirmationCount,
        recoveryCodes: confirmation?.recovery_codes,
        finishSetup,
    };
};

export default useVaultSetupFlow;
