import type { Pagination } from '@/types/pagination';

export type VaultStatusDto = {
    configured: boolean;
    unlocked: boolean;
    locked_until: string | null;
    session_expires_at: string | null;
};

export type VaultSetupDto = {
    secret: string;
    otpauth_url: string;
    qr_png_base64: string;
};

export type VaultSessionDto = {
    session_token: string;
    session_expires_at: string;
};

export type VaultSetupConfirmationDto = VaultSessionDto & {
    recovery_codes: string[];
};

export type VaultRecoveryCodesDto = {
    recovery_codes: string[];
};

export type VaultUnlockCredentials = { code: string } | { recovery_code: string };

export type VaultUnlockFailure = {
    message?: string;
    remainingAttempts?: number;
    lockedUntil?: string;
};

export type VaultItemDto = {
    id: number;
    title: string;
    username: string;
    url: string;
    notes: string;
    created_at: string;
    updated_at: string;
};

export type VaultItemsPage = Pagination<VaultItemDto>;

export type VaultItemInput = {
    title: string;
    username: string;
    password?: string;
    url: string;
    notes: string;
};

export type VaultItemPasswordDto = {
    password: string;
};
