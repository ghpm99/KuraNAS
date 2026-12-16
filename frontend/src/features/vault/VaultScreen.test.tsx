import { fireEvent, screen, waitFor } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultScreen from './VaultScreen';

const mockGet = jest.fn();
const mockPost = jest.fn();

jest.mock('@/service', () => ({
    apiBase: {
        get: (...args: unknown[]) => mockGet(...args),
        post: (...args: unknown[]) => mockPost(...args),
    },
}));

const buildStatus = (overrides: Record<string, unknown> = {}) => ({
    configured: true,
    unlocked: false,
    locked_until: null,
    session_expires_at: null,
    ...overrides,
});

const sessionPayload = {
    session_token: 'token-from-server',
    session_expires_at: '2026-12-16T12:05:00Z',
};

const emptyItemsPage = {
    data: { items: [], pagination: { page: 1, page_size: 50, has_next: false, has_prev: false } },
    headers: {},
};

const answerStatus = (statusResponse: unknown) => {
    mockGet.mockImplementation((url: string) => {
        if (url === '/vault/status') return statusResponse;
        if (url === '/vault/items') return Promise.resolve(emptyItemsPage);
        return Promise.reject(new Error('unexpected url'));
    });
};

describe('VaultScreen', () => {
    beforeEach(() => {
        mockGet.mockReset();
        mockPost.mockReset();
    });

    it('survives an absent backend with an error state, never an item list', async () => {
        answerStatus(Promise.reject(new Error('network')));

        renderWithoutBackend(<VaultScreen />);

        expect(await screen.findByText('VAULT_LOAD_ERROR')).toBeInTheDocument();
        expect(screen.queryByText('VAULT_EMPTY_TITLE')).not.toBeInTheDocument();
    });

    it('shows the server message and the VAULT_KEY hint on 503', async () => {
        answerStatus(
            Promise.reject({ response: { status: 503, data: { error: 'Chave do cofre ausente' } } })
        );

        renderWithoutBackend(<VaultScreen />);

        expect(await screen.findByText(/Chave do cofre ausente/)).toBeInTheDocument();
        expect(screen.getByText('VAULT_UNAVAILABLE_HINT')).toBeInTheDocument();
    });

    it('offers the setup when the vault is not configured', async () => {
        answerStatus(Promise.resolve({ data: buildStatus({ configured: false }) }));
        mockPost.mockResolvedValue({
            data: { secret: 'ABCDEF', otpauth_url: 'otpauth://x', qr_png_base64: 'AA==' },
        });

        renderWithoutBackend(<VaultScreen />);

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_SETUP_START' }));

        expect(await screen.findByText('ABCDEF')).toBeInTheDocument();
    });

    it('shows the locked state with a focused code field', async () => {
        answerStatus(Promise.resolve({ data: buildStatus() }));

        renderWithoutBackend(<VaultScreen />);

        const codeInput = await screen.findByLabelText('VAULT_CODE_LABEL');
        expect(codeInput).toHaveFocus();
        expect(screen.queryByText('VAULT_EMPTY_TITLE')).not.toBeInTheDocument();
    });

    it('unlocks with six digits, locks again, and never writes the token to web storage', async () => {
        answerStatus(Promise.resolve({ data: buildStatus() }));
        mockPost.mockImplementation((url: string) => {
            if (url === '/vault/unlock') return Promise.resolve({ data: sessionPayload });
            if (url === '/vault/lock') return Promise.resolve({ data: undefined, status: 204 });
            return Promise.reject(new Error('unexpected url'));
        });
        renderWithoutBackend(<VaultScreen />);

        fireEvent.change(await screen.findByLabelText('VAULT_CODE_LABEL'), {
            target: { value: '123456' },
        });

        expect(await screen.findByText('VAULT_EMPTY_TITLE')).toBeInTheDocument();
        expect(mockPost).toHaveBeenCalledWith('/vault/unlock', { code: '123456' });
        expect(JSON.stringify({ ...localStorage })).not.toContain('token-from-server');
        expect(JSON.stringify({ ...sessionStorage })).not.toContain('token-from-server');
        expect(document.cookie).not.toContain('token-from-server');
        expect(window.location.href).not.toContain('token-from-server');

        fireEvent.click(screen.getByRole('button', { name: 'VAULT_LOCK_ACTION' }));

        expect(await screen.findByLabelText('VAULT_CODE_LABEL')).toBeInTheDocument();
        expect(mockPost).toHaveBeenCalledWith('/vault/lock', undefined, {
            headers: { 'X-KuraNAS-Vault-Session': 'token-from-server' },
        });
    });

    it('shows the server error and the remaining attempts after a wrong code', async () => {
        answerStatus(Promise.resolve({ data: buildStatus() }));
        mockPost.mockRejectedValue({
            response: { status: 401, data: { error: 'Código inválido', remaining_attempts: 3 } },
        });
        renderWithoutBackend(<VaultScreen />);

        fireEvent.change(await screen.findByLabelText('VAULT_CODE_LABEL'), {
            target: { value: '000000' },
        });

        expect(await screen.findByText(/Código inválido/)).toBeInTheDocument();
        expect(screen.getByText(/VAULT_UNLOCK_REMAINING_ATTEMPTS/)).toBeInTheDocument();
        await waitFor(() => expect(screen.getByLabelText('VAULT_CODE_LABEL')).toHaveValue(''));
    });

    it('blocks the field with a countdown on 429', async () => {
        answerStatus(Promise.resolve({ data: buildStatus() }));
        const lockedUntil = new Date(Date.now() + 300_000).toISOString();
        mockPost.mockRejectedValue({
            response: { status: 429, data: { error: 'Bloqueado', locked_until: lockedUntil } },
        });
        renderWithoutBackend(<VaultScreen />);

        fireEvent.change(await screen.findByLabelText('VAULT_CODE_LABEL'), {
            target: { value: '000000' },
        });

        expect(await screen.findByText(/VAULT_UNLOCK_BLOCKED_COUNTDOWN/)).toBeInTheDocument();
        expect(screen.getByLabelText('VAULT_CODE_LABEL')).toBeDisabled();
    });

    it('unlocks with a recovery code', async () => {
        answerStatus(Promise.resolve({ data: buildStatus() }));
        mockPost.mockResolvedValue({ data: sessionPayload });
        renderWithoutBackend(<VaultScreen />);

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_USE_RECOVERY_CODE' }));
        fireEvent.change(screen.getByLabelText('VAULT_RECOVERY_CODE_LABEL'), {
            target: { value: 'aaaa-bbbb' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'VAULT_UNLOCK_ACTION' }));

        expect(await screen.findByText('VAULT_EMPTY_TITLE')).toBeInTheDocument();
        expect(mockPost).toHaveBeenCalledWith('/vault/unlock', { recovery_code: 'aaaa-bbbb' });
    });

    it('starts blocked when the status already reports locked_until', async () => {
        const lockedUntil = new Date(Date.now() + 120_000).toISOString();
        answerStatus(Promise.resolve({ data: buildStatus({ locked_until: lockedUntil }) }));

        renderWithoutBackend(<VaultScreen />);

        expect(await screen.findByText(/VAULT_UNLOCK_BLOCKED_COUNTDOWN/)).toBeInTheDocument();
    });

    it('goes back to locked on 401 locked and restores the item form after unlocking again', async () => {
        const itemsPage = {
            data: {
                items: [
                    {
                        id: 1,
                        title: 'Banco',
                        username: 'eu',
                        url: '',
                        notes: '',
                        created_at: '',
                        updated_at: '',
                    },
                ],
                pagination: { page: 1, page_size: 50, has_next: false, has_prev: false },
            },
            headers: {},
        };
        mockGet.mockImplementation((url: string) => {
            if (url === '/vault/status') return Promise.resolve({ data: buildStatus() });
            if (url === '/vault/items') return Promise.resolve(itemsPage);
            return Promise.reject(new Error('unexpected url'));
        });
        mockPost.mockImplementation((url: string) => {
            if (url === '/vault/unlock') return Promise.resolve({ data: sessionPayload });
            return Promise.reject({
                response: { status: 401, data: { error: 'Cofre trancado', reason: 'locked' } },
            });
        });
        renderWithoutBackend(<VaultScreen />);

        fireEvent.change(await screen.findByLabelText('VAULT_CODE_LABEL'), {
            target: { value: '123456' },
        });
        expect(await screen.findByText('Banco')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'VAULT_NEW_ITEM' }));
        fireEvent.change(await screen.findByLabelText(/VAULT_FIELD_TITLE/), {
            target: { value: 'Rascunho em andamento' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'VAULT_FORM_SAVE' }));

        expect(await screen.findByLabelText('VAULT_CODE_LABEL')).toBeInTheDocument();
        expect(screen.queryByText('Banco')).not.toBeInTheDocument();
        expect(screen.queryByText('Rascunho em andamento')).not.toBeInTheDocument();

        fireEvent.change(screen.getByLabelText('VAULT_CODE_LABEL'), {
            target: { value: '654321' },
        });

        expect(await screen.findByDisplayValue('Rascunho em andamento')).toBeInTheDocument();
    });
});
