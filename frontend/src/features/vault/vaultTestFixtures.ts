import type { VaultItemDto } from '@/types/vault';

export const testSessionToken = 'test-session-token';
export const testSessionExpiresAt = '2099-01-01T00:00:00Z';

export const buildVaultItem = (
    id: number,
    overrides: Partial<VaultItemDto> = {}
): VaultItemDto => ({
    id,
    title: `Item ${id}`,
    username: `usuario${id}`,
    url: `https://site${id}.example.com/login`,
    notes: `Notas ${id}`,
    created_at: '2026-12-10T10:00:00Z',
    updated_at: '2026-12-15T10:00:00Z',
    ...overrides,
});

export const buildVaultItemsPage = (itemIds: number[], page: number, hasNext: boolean) => ({
    items: itemIds.map((itemId) => buildVaultItem(itemId)),
    pagination: { page, page_size: 50, has_next: hasNext, has_prev: page > 1 },
});

export const sessionHeaders = { headers: { 'X-KuraNAS-Vault-Session': testSessionToken } };
