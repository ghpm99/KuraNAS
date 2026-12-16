import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import useI18n from '@/components/i18n/provider/i18nContext';
import { createVaultItem, deleteVaultItem, updateVaultItem } from '@/service/vault';
import type { VaultItemDto, VaultItemInput } from '@/types/vault';
import { vaultItemsQueryKey } from './vaultQueryKeys';
import useVaultErrorNotice from './useVaultErrorNotice';
import useVaultRequest from './useVaultRequest';

type UpdateVaultItemVariables = {
    itemId: number;
    itemInput: VaultItemInput;
};

type VaultItemMutationCallbacks = {
    onSaved?: (item: VaultItemDto) => void;
    onDeleted?: () => void;
};

const useVaultItemMutations = ({ onSaved, onDeleted }: VaultItemMutationCallbacks = {}) => {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const queryClient = useQueryClient();
    const runVaultRequest = useVaultRequest();
    const notifyVaultError = useVaultErrorNotice();

    const refreshItems = () => queryClient.invalidateQueries({ queryKey: vaultItemsQueryKey });

    const createMutation = useMutation({
        mutationFn: (itemInput: VaultItemInput) =>
            runVaultRequest((token) => createVaultItem(itemInput, token)),
        onSuccess: (savedItem) => {
            enqueueSnackbar(t('VAULT_ITEM_CREATED'), { variant: 'success' });
            void refreshItems();
            onSaved?.(savedItem);
        },
    });

    const updateMutation = useMutation({
        mutationFn: ({ itemId, itemInput }: UpdateVaultItemVariables) =>
            runVaultRequest((token) => updateVaultItem(itemId, itemInput, token)),
        onSuccess: (savedItem) => {
            enqueueSnackbar(t('VAULT_ITEM_UPDATED'), { variant: 'success' });
            void refreshItems();
            onSaved?.(savedItem);
        },
    });

    const deleteMutation = useMutation({
        mutationFn: (itemId: number) => runVaultRequest((token) => deleteVaultItem(itemId, token)),
        onSuccess: () => {
            enqueueSnackbar(t('VAULT_ITEM_DELETED'), { variant: 'success' });
            void refreshItems();
            onDeleted?.();
        },
        onError: (error) => notifyVaultError(error, t('VAULT_ITEM_DELETE_FAILED')),
    });

    return {
        createItem: createMutation.mutate,
        updateItem: updateMutation.mutate,
        deleteItem: deleteMutation.mutate,
        isSaving: createMutation.isPending || updateMutation.isPending,
        isDeleting: deleteMutation.isPending,
        saveError: createMutation.error ?? updateMutation.error ?? undefined,
        resetSaveError: () => {
            createMutation.reset();
            updateMutation.reset();
        },
    };
};

export default useVaultItemMutations;
