import { fireEvent, screen, waitFor } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultSettingsPanel from './VaultSettingsPanel';
import { sessionHeaders } from './vaultTestFixtures';
import WithOpenVaultSession from './WithOpenVaultSession';

const mockPost = jest.fn();

jest.mock('@/service', () => ({
    apiBase: {
        get: () => Promise.reject(new Error('no backend')),
        post: (...args: unknown[]) => mockPost(...args),
    },
}));

const renderPanel = () =>
    renderWithoutBackend(
        <WithOpenVaultSession>
            <VaultSettingsPanel />
        </WithOpenVaultSession>
    );

describe('VaultSettingsPanel', () => {
    beforeEach(() => {
        mockPost.mockReset();
    });

    it('renders both actions without a backend', async () => {
        renderPanel();

        expect(
            await screen.findByRole('button', { name: 'VAULT_RECONFIGURE_ACTION' })
        ).toBeInTheDocument();
        expect(
            screen.getByRole('button', { name: 'VAULT_RECOVERY_CODES_REGENERATE' })
        ).toBeInTheDocument();
        expect(mockPost).not.toHaveBeenCalled();
    });

    it('asks for confirmation, then regenerates and shows the new recovery codes', async () => {
        mockPost.mockResolvedValue({
            data: { recovery_codes: ['nnnn-oooo', 'pppp-qqqq'] },
            status: 201,
            headers: {},
        });
        renderPanel();

        fireEvent.click(
            await screen.findByRole('button', { name: 'VAULT_RECOVERY_CODES_REGENERATE' })
        );
        expect(mockPost).not.toHaveBeenCalled();
        const regenerateButtons = screen.getAllByRole('button', {
            name: 'VAULT_RECOVERY_CODES_REGENERATE',
        });
        fireEvent.click(regenerateButtons[regenerateButtons.length - 1] as HTMLElement);

        expect(await screen.findByText('nnnn-oooo')).toBeInTheDocument();
        expect(mockPost).toHaveBeenCalledWith('/vault/recovery-codes', undefined, sessionHeaders);

        fireEvent.click(screen.getByLabelText('VAULT_RECOVERY_CODES_SAVED'));
        fireEvent.click(screen.getByRole('button', { name: 'VAULT_RECOVERY_CODES_DONE' }));
        await waitFor(() => expect(screen.queryByText('nnnn-oooo')).not.toBeInTheDocument());
    });

    it('shows the server message when regenerating is refused', async () => {
        mockPost.mockRejectedValue({ response: { status: 500, data: { error: 'Falha interna' } } });
        renderPanel();

        fireEvent.click(
            await screen.findByRole('button', { name: 'VAULT_RECOVERY_CODES_REGENERATE' })
        );
        const regenerateButtons = screen.getAllByRole('button', {
            name: 'VAULT_RECOVERY_CODES_REGENERATE',
        });
        fireEvent.click(regenerateButtons[regenerateButtons.length - 1] as HTMLElement);

        expect(await screen.findByText('Falha interna')).toBeInTheDocument();
    });

    it('reconfigures the authenticator sending the open session, then closes', async () => {
        mockPost.mockImplementation((url: string) => {
            if (url === '/vault/setup') {
                return Promise.resolve({
                    data: {
                        secret: 'NEWSECRET',
                        otpauth_url: 'otpauth://x',
                        qr_png_base64: 'AA==',
                    },
                });
            }
            return Promise.resolve({
                data: {
                    recovery_codes: ['rrrr-ssss'],
                    session_token: 'renewed-token',
                    session_expires_at: '2026-12-16T12:30:00Z',
                },
                status: 201,
            });
        });
        renderPanel();

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_RECONFIGURE_ACTION' }));
        expect(await screen.findByText('NEWSECRET')).toBeInTheDocument();
        expect(mockPost).toHaveBeenCalledWith('/vault/setup', undefined, sessionHeaders);

        fireEvent.change(screen.getByLabelText('VAULT_SETUP_CODE_LABEL'), {
            target: { value: '123456' },
        });
        expect(await screen.findByText('rrrr-ssss')).toBeInTheDocument();
        expect(mockPost).toHaveBeenCalledWith(
            '/vault/setup/confirm',
            { code: '123456' },
            sessionHeaders
        );

        fireEvent.click(screen.getByLabelText('VAULT_RECOVERY_CODES_SAVED'));
        fireEvent.click(screen.getByRole('button', { name: 'VAULT_SETUP_CONTINUE' }));

        await waitFor(() => expect(screen.queryByText('rrrr-ssss')).not.toBeInTheDocument());
    });

    it('lets the user cancel the reconfiguration', async () => {
        mockPost.mockResolvedValue({
            data: { secret: 'NEWSECRET', otpauth_url: 'otpauth://x', qr_png_base64: 'AA==' },
        });
        renderPanel();

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_RECONFIGURE_ACTION' }));
        await screen.findByText('NEWSECRET');
        fireEvent.click(screen.getByRole('button', { name: 'ACTION_CANCEL' }));

        await waitFor(() => expect(screen.queryByText('NEWSECRET')).not.toBeInTheDocument());
    });
});
