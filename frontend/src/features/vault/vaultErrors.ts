import type { VaultUnlockFailure } from '@/types/vault';

type VaultErrorResponse = {
    response?: { status?: number; data?: Record<string, unknown> };
};

const readResponse = (error: unknown) => (error as VaultErrorResponse | null)?.response;

export const isVaultUnavailableError = (error: unknown): boolean =>
    readResponse(error)?.status === 503;

export const isVaultLockedError = (error: unknown): boolean => {
    const response = readResponse(error);
    return response?.status === 401 && response.data?.reason === 'locked';
};

export const readVaultUnlockFailure = (error: unknown): VaultUnlockFailure => {
    const responseData = readResponse(error)?.data;
    const {
        error: message,
        remaining_attempts: remainingAttempts,
        locked_until: lockedUntil,
    } = responseData ?? {};
    return {
        message: typeof message === 'string' && message !== '' ? message : undefined,
        remainingAttempts: typeof remainingAttempts === 'number' ? remainingAttempts : undefined,
        lockedUntil: typeof lockedUntil === 'string' ? lockedUntil : undefined,
    };
};
