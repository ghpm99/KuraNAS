import { useMutation } from '@tanstack/react-query';
import useI18n from '@/components/i18n/provider/i18nContext';
import { regenerateVaultRecoveryCodes } from '@/service/vault';
import useVaultErrorNotice from './useVaultErrorNotice';
import useVaultRequest from './useVaultRequest';

const useVaultRecoveryCodesRegeneration = () => {
    const { t } = useI18n();
    const runVaultRequest = useVaultRequest();
    const notifyVaultError = useVaultErrorNotice();

    const regenerationMutation = useMutation({
        mutationFn: () => runVaultRequest((token) => regenerateVaultRecoveryCodes(token)),
        onError: (error) => notifyVaultError(error, t('VAULT_RECOVERY_CODES_REGENERATE_FAILED')),
    });

    return {
        regenerate: regenerationMutation.mutate,
        isRegenerating: regenerationMutation.isPending,
        newRecoveryCodes: regenerationMutation.data?.recovery_codes,
        discardNewRecoveryCodes: regenerationMutation.reset,
    };
};

export default useVaultRecoveryCodesRegeneration;
