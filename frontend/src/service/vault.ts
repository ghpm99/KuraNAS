import { apiBase } from '@/service';
import type {
    VaultItemDto,
    VaultItemInput,
    VaultItemPasswordDto,
    VaultItemsPage,
    VaultRecoveryCodesDto,
    VaultSessionDto,
    VaultSetupConfirmationDto,
    VaultSetupDto,
    VaultStatusDto,
    VaultUnlockCredentials,
} from '@/types/vault';

export const vaultSessionHeader = 'X-KuraNAS-Vault-Session';
const vaultSessionExpiresAtHeader = 'x-kuranas-vault-session-expires-at';

export type VaultResponse<TData> = {
    data: TData;
    sessionExpiresAt?: string;
};

const readSessionExpiresAt = (headers: unknown): string | undefined => {
    const headerValue = (headers as Record<string, unknown> | undefined)?.[
        vaultSessionExpiresAtHeader
    ];
    return typeof headerValue === 'string' && headerValue !== '' ? headerValue : undefined;
};

const toVaultResponse = <TData>(response: {
    data: TData;
    headers?: unknown;
}): VaultResponse<TData> => ({
    data: response.data,
    sessionExpiresAt: readSessionExpiresAt(response.headers),
});

const buildSessionConfig = (sessionToken?: string) =>
    sessionToken ? { headers: { [vaultSessionHeader]: sessionToken } } : undefined;

const isRecord = (payload: unknown): payload is Record<string, unknown> =>
    typeof payload === 'object' && payload !== null;

const isStringArray = (payload: unknown): payload is string[] =>
    Array.isArray(payload) && payload.every((entry) => typeof entry === 'string');

const isVaultStatus = (payload: unknown): payload is VaultStatusDto =>
    isRecord(payload) && typeof payload.configured === 'boolean';

const isVaultSetup = (payload: unknown): payload is VaultSetupDto =>
    isRecord(payload) &&
    typeof payload.secret === 'string' &&
    typeof payload.qr_png_base64 === 'string';

const isVaultSession = (payload: unknown): payload is VaultSessionDto =>
    isRecord(payload) &&
    typeof payload.session_token === 'string' &&
    payload.session_token !== '' &&
    typeof payload.session_expires_at === 'string';

const isVaultSetupConfirmation = (payload: unknown): payload is VaultSetupConfirmationDto =>
    isVaultSession(payload) &&
    isStringArray((payload as { recovery_codes?: unknown }).recovery_codes);

const isVaultItem = (payload: unknown): payload is VaultItemDto =>
    isRecord(payload) && typeof payload.id === 'number' && typeof payload.title === 'string';

const isVaultItemsPage = (payload: unknown): payload is VaultItemsPage =>
    isRecord(payload) &&
    Array.isArray(payload.items) &&
    payload.items.every(isVaultItem) &&
    isRecord(payload.pagination) &&
    typeof payload.pagination.has_next === 'boolean' &&
    typeof payload.pagination.page === 'number';

const isVaultItemPassword = (payload: unknown): payload is VaultItemPasswordDto =>
    isRecord(payload) && typeof payload.password === 'string';

const isVaultRecoveryCodes = (payload: unknown): payload is VaultRecoveryCodesDto =>
    isRecord(payload) && isStringArray(payload.recovery_codes);

const requireShape = <TData>(
    payload: unknown,
    isExpectedShape: (payload: unknown) => payload is TData,
    errorMessage: string
): TData => {
    if (!isExpectedShape(payload)) {
        throw new Error(errorMessage);
    }
    return payload;
};

export const getVaultStatus = async (sessionToken?: string): Promise<VaultStatusDto> => {
    const response = await apiBase.get<VaultStatusDto>(
        '/vault/status',
        buildSessionConfig(sessionToken)
    );
    return requireShape(response.data, isVaultStatus, 'invalid vault status response');
};

export const startVaultSetup = async (sessionToken?: string): Promise<VaultSetupDto> => {
    const response = await apiBase.post<VaultSetupDto>(
        '/vault/setup',
        undefined,
        buildSessionConfig(sessionToken)
    );
    return requireShape(response.data, isVaultSetup, 'invalid vault setup response');
};

export const confirmVaultSetup = async (
    code: string,
    sessionToken?: string
): Promise<VaultSetupConfirmationDto> => {
    const response = await apiBase.post<VaultSetupConfirmationDto>(
        '/vault/setup/confirm',
        { code },
        buildSessionConfig(sessionToken)
    );
    return requireShape(
        response.data,
        isVaultSetupConfirmation,
        'invalid vault setup confirmation response'
    );
};

export const unlockVault = async (
    credentials: VaultUnlockCredentials
): Promise<VaultSessionDto> => {
    const response = await apiBase.post<VaultSessionDto>('/vault/unlock', credentials);
    return requireShape(response.data, isVaultSession, 'invalid vault unlock response');
};

export const lockVault = async (sessionToken: string): Promise<void> => {
    await apiBase.post('/vault/lock', undefined, buildSessionConfig(sessionToken));
};

export const listVaultItems = async (
    searchText: string,
    page: number,
    pageSize: number,
    sessionToken: string
): Promise<VaultResponse<VaultItemsPage>> => {
    const response = await apiBase.get<VaultItemsPage>('/vault/items', {
        params: { q: searchText, page, page_size: pageSize },
        ...buildSessionConfig(sessionToken),
    });
    requireShape(response.data, isVaultItemsPage, 'invalid vault items response');
    return toVaultResponse(response);
};

export const getVaultItemPassword = async (
    itemId: number,
    sessionToken: string
): Promise<VaultResponse<VaultItemPasswordDto>> => {
    const response = await apiBase.get<VaultItemPasswordDto>(
        `/vault/items/${itemId}/password`,
        buildSessionConfig(sessionToken)
    );
    requireShape(response.data, isVaultItemPassword, 'invalid vault password response');
    return toVaultResponse(response);
};

export const createVaultItem = async (
    itemInput: VaultItemInput,
    sessionToken: string
): Promise<VaultResponse<VaultItemDto>> => {
    const response = await apiBase.post<VaultItemDto>(
        '/vault/items',
        itemInput,
        buildSessionConfig(sessionToken)
    );
    requireShape(response.data, isVaultItem, 'invalid vault item response');
    return toVaultResponse(response);
};

export const updateVaultItem = async (
    itemId: number,
    itemInput: VaultItemInput,
    sessionToken: string
): Promise<VaultResponse<VaultItemDto>> => {
    const response = await apiBase.put<VaultItemDto>(
        `/vault/items/${itemId}`,
        itemInput,
        buildSessionConfig(sessionToken)
    );
    requireShape(response.data, isVaultItem, 'invalid vault item response');
    return toVaultResponse(response);
};

export const deleteVaultItem = async (
    itemId: number,
    sessionToken: string
): Promise<VaultResponse<void>> => {
    const response = await apiBase.delete(
        `/vault/items/${itemId}`,
        buildSessionConfig(sessionToken)
    );
    return toVaultResponse({ data: undefined, headers: response.headers });
};

export const regenerateVaultRecoveryCodes = async (
    sessionToken: string
): Promise<VaultResponse<VaultRecoveryCodesDto>> => {
    const response = await apiBase.post<VaultRecoveryCodesDto>(
        '/vault/recovery-codes',
        undefined,
        buildSessionConfig(sessionToken)
    );
    requireShape(response.data, isVaultRecoveryCodes, 'invalid vault recovery codes response');
    return toVaultResponse(response);
};
