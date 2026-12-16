import { fireEvent, screen, waitFor } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultSetupFlow from './VaultSetupFlow';

const mockPost = jest.fn();

jest.mock('@/service', () => ({
    apiBase: {
        get: () => Promise.reject(new Error('no backend')),
        post: (...args: unknown[]) => mockPost(...args),
    },
}));

const setupPayload = {
    secret: 'JBSWY3DPEHPK3PXP',
    otpauth_url: 'otpauth://totp/KuraNAS:Cofre?secret=JBSWY3DPEHPK3PXP&issuer=KuraNAS',
    qr_png_base64: 'iVBORw0KGgo=',
};

const confirmationPayload = {
    recovery_codes: ['aaaa-bbbb', 'cccc-dddd'],
    session_token: 'token-from-server',
    session_expires_at: '2026-12-16T12:05:00Z',
};

describe('VaultSetupFlow', () => {
    beforeEach(() => {
        mockPost.mockReset();
    });

    it('survives an absent backend showing the failure with a retry', async () => {
        mockPost.mockRejectedValue(new Error('network'));

        renderWithoutBackend(<VaultSetupFlow onFinished={jest.fn()} />);

        expect(await screen.findByText('VAULT_SETUP_FAILED')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Tentar novamente' })).toBeInTheDocument();
    });

    it('shows the QR code and the secret, then the recovery codes after confirming', async () => {
        mockPost.mockImplementation((url: string) => {
            if (url === '/vault/setup') return Promise.resolve({ data: setupPayload });
            if (url === '/vault/setup/confirm') {
                return Promise.resolve({ data: confirmationPayload, status: 201 });
            }
            return Promise.reject(new Error('unexpected url'));
        });
        const onFinished = jest.fn();
        renderWithoutBackend(<VaultSetupFlow onFinished={onFinished} />);

        const qrCode = await screen.findByAltText('VAULT_SETUP_QR_ALT');
        expect(qrCode).toHaveAttribute('src', 'data:image/png;base64,iVBORw0KGgo=');
        expect(screen.getByText('JBSWY3DPEHPK3PXP')).toBeInTheDocument();

        fireEvent.change(screen.getByLabelText('VAULT_SETUP_CODE_LABEL'), {
            target: { value: '123456' },
        });

        expect(await screen.findByText('aaaa-bbbb')).toBeInTheDocument();
        expect(mockPost).toHaveBeenCalledWith(
            '/vault/setup/confirm',
            { code: '123456' },
            undefined
        );
        expect(onFinished).not.toHaveBeenCalled();

        fireEvent.click(screen.getByLabelText('VAULT_RECOVERY_CODES_SAVED'));
        fireEvent.click(screen.getByRole('button', { name: 'VAULT_SETUP_CONTINUE' }));

        expect(onFinished).toHaveBeenCalledTimes(1);
    });

    it('shows the server message for a wrong first code and lets the user retry', async () => {
        mockPost.mockImplementation((url: string) => {
            if (url === '/vault/setup') return Promise.resolve({ data: setupPayload });
            return Promise.reject({
                response: { status: 401, data: { error: 'Código inválido' } },
            });
        });
        renderWithoutBackend(<VaultSetupFlow onFinished={jest.fn()} />);

        await screen.findByAltText('VAULT_SETUP_QR_ALT');
        fireEvent.change(screen.getByLabelText('VAULT_SETUP_CODE_LABEL'), {
            target: { value: '000000' },
        });

        expect(await screen.findByText('Código inválido')).toBeInTheDocument();
        await waitFor(() =>
            expect(screen.getByLabelText('VAULT_SETUP_CODE_LABEL')).toHaveValue('')
        );
    });

    it('requests the setup only once', async () => {
        mockPost.mockResolvedValue({ data: setupPayload });

        renderWithoutBackend(<VaultSetupFlow onFinished={jest.fn()} />);

        await screen.findByAltText('VAULT_SETUP_QR_ALT');
        expect(mockPost.mock.calls.filter(([url]) => url === '/vault/setup')).toHaveLength(1);
    });

    it('offers cancel when the caller allows it', async () => {
        mockPost.mockResolvedValue({ data: setupPayload });
        const onCancel = jest.fn();
        renderWithoutBackend(<VaultSetupFlow onFinished={jest.fn()} onCancel={onCancel} />);

        await screen.findByAltText('VAULT_SETUP_QR_ALT');
        fireEvent.click(screen.getByRole('button', { name: 'ACTION_CANCEL' }));

        expect(onCancel).toHaveBeenCalledTimes(1);
    });
});
