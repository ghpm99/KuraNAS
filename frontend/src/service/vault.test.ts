import {
    confirmVaultSetup,
    createVaultItem,
    deleteVaultItem,
    getVaultItemPassword,
    listVaultItems,
    regenerateVaultRecoveryCodes,
    updateVaultItem,
    getVaultStatus,
    lockVault,
    startVaultSetup,
    unlockVault,
    vaultSessionHeader,
} from './vault';

const mockGet = jest.fn();
const mockPost = jest.fn();
const mockPut = jest.fn();
const mockDelete = jest.fn();

jest.mock('@/service', () => ({
    apiBase: {
        get: (...args: unknown[]) => mockGet(...args),
        post: (...args: unknown[]) => mockPost(...args),
        put: (...args: unknown[]) => mockPut(...args),
        delete: (...args: unknown[]) => mockDelete(...args),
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
        mockPut.mockReset();
        mockDelete.mockReset();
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

    const itemPayload = {
        id: 5,
        title: 'Banco',
        username: 'eu',
        url: 'https://banco.example.com',
        notes: '',
        created_at: '2026-12-10T10:00:00Z',
        updated_at: '2026-12-15T10:00:00Z',
    };
    const sessionConfig = { headers: { [vaultSessionHeader]: 'open-session' } };
    const expiryHeaders = { 'x-kuranas-vault-session-expires-at': '2026-12-16T12:10:00Z' };

    it('lists items with q, page and page_size and reads the renewed deadline', async () => {
        const pagePayload = {
            items: [itemPayload],
            pagination: { page: 1, page_size: 50, has_next: false, has_prev: false },
        };
        mockGet.mockResolvedValue({ data: pagePayload, headers: expiryHeaders });

        await expect(listVaultItems('banco', 1, 50, 'open-session')).resolves.toEqual({
            data: pagePayload,
            sessionExpiresAt: '2026-12-16T12:10:00Z',
        });
        expect(mockGet).toHaveBeenCalledWith('/vault/items', {
            params: { q: 'banco', page: 1, page_size: 50 },
            ...sessionConfig,
        });
    });

    it('treats a list without pagination as a failure, not as an empty list', async () => {
        mockGet.mockResolvedValue({ data: { items: [] }, headers: {} });

        await expect(listVaultItems('', 1, 50, 'open-session')).rejects.toThrow(
            'invalid vault items response'
        );
    });

    it('fetches the password only from its own route', async () => {
        mockGet.mockResolvedValue({ data: { password: 'segredo' }, headers: expiryHeaders });

        await expect(getVaultItemPassword(5, 'open-session')).resolves.toEqual({
            data: { password: 'segredo' },
            sessionExpiresAt: '2026-12-16T12:10:00Z',
        });
        expect(mockGet).toHaveBeenCalledWith('/vault/items/5/password', sessionConfig);
    });

    it('creates an item and returns it without a password', async () => {
        mockPost.mockResolvedValue({ data: itemPayload, status: 201, headers: {} });
        const itemInput = { title: 'Banco', username: 'eu', password: 'p', url: 'u', notes: '' };

        const created = await createVaultItem(itemInput, 'open-session');

        expect(created.data).toEqual(itemPayload);
        expect(created.data).not.toHaveProperty('password');
        expect(mockPost).toHaveBeenCalledWith('/vault/items', itemInput, sessionConfig);
    });

    it('updates an item through PUT, omitting the password to keep the current one', async () => {
        mockPut.mockResolvedValue({ data: itemPayload, headers: {} });
        const itemInput = { title: 'Banco', username: 'eu', url: 'u', notes: '' };

        await updateVaultItem(5, itemInput, 'open-session');

        expect(mockPut).toHaveBeenCalledWith('/vault/items/5', itemInput, sessionConfig);
        expect(mockPut.mock.calls[0]?.[1]).not.toHaveProperty('password');
    });

    it('deletes an item and reads the renewed deadline from the 204', async () => {
        mockDelete.mockResolvedValue({ data: '', status: 204, headers: expiryHeaders });

        await expect(deleteVaultItem(5, 'open-session')).resolves.toEqual({
            data: undefined,
            sessionExpiresAt: '2026-12-16T12:10:00Z',
        });
        expect(mockDelete).toHaveBeenCalledWith('/vault/items/5', sessionConfig);
    });

    it('regenerates the recovery codes with the session header', async () => {
        const codesPayload = { recovery_codes: ['aaaa-bbbb', 'cccc-dddd'] };
        mockPost.mockResolvedValue({ data: codesPayload, status: 201, headers: expiryHeaders });

        await expect(regenerateVaultRecoveryCodes('open-session')).resolves.toEqual({
            data: codesPayload,
            sessionExpiresAt: '2026-12-16T12:10:00Z',
        });
        expect(mockPost).toHaveBeenCalledWith('/vault/recovery-codes', undefined, sessionConfig);
    });

    it('rejects a recovery codes response without the list', async () => {
        mockPost.mockResolvedValue({ data: {}, headers: {} });

        await expect(regenerateVaultRecoveryCodes('open-session')).rejects.toThrow(
            'invalid vault recovery codes response'
        );
    });
});
