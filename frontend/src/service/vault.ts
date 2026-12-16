import { apiBase } from '@/service';
import type {
    VaultSessionDto,
    VaultSetupConfirmationDto,
    VaultSetupDto,
    VaultStatusDto,
    VaultUnlockCredentials,
} from '@/types/vault';

export const vaultSessionHeader = 'X-KuraNAS-Vault-Session';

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
