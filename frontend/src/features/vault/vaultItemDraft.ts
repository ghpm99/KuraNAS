import type { VaultItemDto, VaultItemInput } from '@/types/vault';

export type VaultItemDraft = {
    title: string;
    username: string;
    password: string;
    url: string;
    notes: string;
};

export const emptyVaultItemDraft: VaultItemDraft = {
    title: '',
    username: '',
    password: '',
    url: '',
    notes: '',
};

export const buildDraftFromItem = (item: VaultItemDto): VaultItemDraft => ({
    title: item.title ?? '',
    username: item.username ?? '',
    password: '',
    url: item.url ?? '',
    notes: item.notes ?? '',
});

export const buildItemInputFromDraft = (draft: VaultItemDraft): VaultItemInput => {
    const { password, ...otherFields } = draft;
    return password === '' ? otherFields : { ...otherFields, password };
};
