import { useMutation } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import useI18n from '@/components/i18n/provider/i18nContext';
import { lockVault } from '@/service/vault';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { isVaultLockedError } from './vaultErrors';
import { useVaultSession } from './vaultSessionContext';

const useVaultLock = () => {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const { sessionToken, endSession } = useVaultSession();

    const lockMutation = useMutation({
        mutationFn: () => lockVault(sessionToken ?? ''),
        onSuccess: endSession,
        onError: (error) => {
            if (isVaultLockedError(error)) {
                endSession();
                return;
            }
            enqueueSnackbar(extractBackendErrorMessage(error) ?? t('VAULT_LOCK_FAILED'), {
                variant: 'error',
            });
        },
    });

    return { lock: lockMutation.mutate, isLocking: lockMutation.isPending };
};

export default useVaultLock;
