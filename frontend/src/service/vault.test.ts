import {
    confirmVaultSetup,
    getVaultStatus,
    lockVault,
    startVaultSetup,
    unlockVault,
    vaultSessionHeader,
} from './vault';

const mockGet = jest.fn();
const mockPost = jest.fn();

jest.mock('@/service', () => ({
    apiBase: {
        get: (...args: unknown[]) => mockGet(...args),
        post: (...args: unknown[]) => mockPost(...args),
    },
}));

const sessionPayload = {
    session_token: 'token-from-server',
    session_expires_at: '2026-12-16T12:05:00Z',
};

describe('vault service', () => {
    beforeEach(() => {
        mockGet.mockReset();
        mockPost.mockReset();
    });

    it('reads the status from /vault/status', async () => {
        const statusPayload = {
            configured: true,
            unlocked: false,
            locked_until: null,
            session_expires_at: null,
        };
        mockGet.mockResolvedValue({ data: statusPayload });

        await expect(getVaultStatus()).resolves.toEqual(statusPayload);
        expect(mockGet).toHaveBeenCalledWith('/vault/status', undefined);
    });

    it('rejects a status payload without the configured flag', async () => {
        mockGet.mockResolvedValue({ data: { unlocked: false } });

        await expect(getVaultStatus()).rejects.toThrow('invalid vault status response');
    });

    it('starts the setup and returns the secret and the QR code', async () => {
        const setupPayload = {
            secret: 'JBSWY3DPEHPK3PXP',
            otpauth_url: 'otpauth://totp/KuraNAS:Cofre?secret=JBSWY3DPEHPK3PXP&issuer=KuraNAS',
            qr_png_base64: 'iVBORw0KGgo=',
        };
        mockPost.mockResolvedValue({ data: setupPayload });

        await expect(startVaultSetup()).resolves.toEqual(setupPayload);
        expect(mockPost).toHaveBeenCalledWith('/vault/setup', undefined, undefined);
    });

    it('sends the session header when reconfiguring', async () => {
        mockPost.mockResolvedValue({
            data: { secret: 'ABC', otpauth_url: 'otpauth://x', qr_png_base64: 'AA==' },
        });

        await startVaultSetup('open-session');

        expect(mockPost).toHaveBeenCalledWith('/vault/setup', undefined, {
            headers: { [vaultSessionHeader]: 'open-session' },
        });
    });

    it('rejects a setup payload without the secret', async () => {
        mockPost.mockResolvedValue({ data: { qr_png_base64: 'AA==' } });

        await expect(startVaultSetup()).rejects.toThrow('invalid vault setup response');
    });

    it('confirms the setup with the first code and returns recovery codes and session', async () => {
        const confirmationPayload = {
            recovery_codes: ['aaaa-bbbb', 'cccc-dddd'],
            ...sessionPayload,
        };
        mockPost.mockResolvedValue({ data: confirmationPayload, status: 201 });

        await expect(confirmVaultSetup('123456')).resolves.toEqual(confirmationPayload);
        expect(mockPost).toHaveBeenCalledWith(
            '/vault/setup/confirm',
            { code: '123456' },
            undefined
        );
    });

    it('rejects a confirmation without recovery codes', async () => {
        mockPost.mockResolvedValue({ data: sessionPayload });

        await expect(confirmVaultSetup('123456')).rejects.toThrow(
            'invalid vault setup confirmation response'
        );
    });

    it('unlocks with a TOTP code', async () => {
        mockPost.mockResolvedValue({ data: sessionPayload });

        await expect(unlockVault({ code: '654321' })).resolves.toEqual(sessionPayload);
        expect(mockPost).toHaveBeenCalledWith('/vault/unlock', { code: '654321' });
    });

    it('unlocks with a recovery code', async () => {
        mockPost.mockResolvedValue({ data: sessionPayload });

        await unlockVault({ recovery_code: 'aaaa-bbbb' });

        expect(mockPost).toHaveBeenCalledWith('/vault/unlock', { recovery_code: 'aaaa-bbbb' });
    });

    it('rejects an unlock payload without a session token', async () => {
        mockPost.mockResolvedValue({ data: { session_expires_at: 'x' } });

        await expect(unlockVault({ code: '654321' })).rejects.toThrow(
            'invalid vault unlock response'
        );
    });

    it('locks sending the session header', async () => {
        mockPost.mockResolvedValue({ data: undefined, status: 204 });

        await lockVault('open-session');

        expect(mockPost).toHaveBeenCalledWith('/vault/lock', undefined, {
            headers: { [vaultSessionHeader]: 'open-session' },
        });
    });
});
