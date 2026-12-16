import { fireEvent, screen, waitFor } from '@testing-library/react';
import { useState } from 'react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultItemFormDialog from './VaultItemFormDialog';
import { emptyVaultItemDraft, type VaultItemDraft } from './vaultItemDraft';
import { buildVaultItem, sessionHeaders } from './vaultTestFixtures';
import WithOpenVaultSession from './WithOpenVaultSession';

const mockPost = jest.fn();
const mockPut = jest.fn();

jest.mock('@/service', () => ({
    apiBase: {
        post: (...args: unknown[]) => mockPost(...args),
        put: (...args: unknown[]) => mockPut(...args),
    },
}));

type FormHarnessProps = {
    editedItemId?: number;
    initialDraft?: Partial<VaultItemDraft>;
    onSaved?: jest.Mock;
};

const FormHarness = ({ editedItemId, initialDraft, onSaved = jest.fn() }: FormHarnessProps) => {
    const [draft, setDraft] = useState({ ...emptyVaultItemDraft, ...initialDraft });
    return (
        <WithOpenVaultSession>
            <VaultItemFormDialog
                editorState={{ editedItemId, draft }}
                onChangeDraft={(changes) => setDraft((current) => ({ ...current, ...changes }))}
                onSaved={onSaved}
                onClose={jest.fn()}
            />
        </WithOpenVaultSession>
    );
};

describe('VaultItemFormDialog', () => {
    beforeEach(() => {
        mockPost.mockReset();
        mockPut.mockReset();
    });

    it('renders an empty form without a backend', async () => {
        renderWithoutBackend(<FormHarness />);

        expect(await screen.findByLabelText(/VAULT_FIELD_TITLE/)).toHaveValue('');
        expect(mockPost).not.toHaveBeenCalled();
    });

    it('requires a title before saving', async () => {
        renderWithoutBackend(<FormHarness />);

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_FORM_SAVE' }));

        expect(await screen.findByText('VAULT_FORM_TITLE_REQUIRED')).toBeInTheDocument();
        expect(mockPost).not.toHaveBeenCalled();
    });

    it('creates an item posting every field to /vault/items', async () => {
        mockPost.mockResolvedValue({ data: buildVaultItem(9), status: 201, headers: {} });
        const onSaved = jest.fn();
        renderWithoutBackend(
            <FormHarness
                onSaved={onSaved}
                initialDraft={{
                    title: 'Banco',
                    username: 'eu',
                    password: 'senha-123',
                    url: 'https://banco.example.com',
                    notes: 'nota',
                }}
            />
        );

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_FORM_SAVE' }));

        await waitFor(() => expect(onSaved).toHaveBeenCalledWith(buildVaultItem(9)));
        expect(mockPost).toHaveBeenCalledWith(
            '/vault/items',
            {
                title: 'Banco',
                username: 'eu',
                password: 'senha-123',
                url: 'https://banco.example.com',
                notes: 'nota',
            },
            sessionHeaders
        );
    });

    it('updates keeping the current password when the field is blank', async () => {
        mockPut.mockResolvedValue({ data: buildVaultItem(4), headers: {} });
        renderWithoutBackend(
            <FormHarness editedItemId={4} initialDraft={{ title: 'Banco', username: 'eu' }} />
        );

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_FORM_SAVE' }));

        await waitFor(() => expect(mockPut).toHaveBeenCalled());
        const [url, body, config] = mockPut.mock.calls[0] as [
            string,
            Record<string, unknown>,
            unknown,
        ];
        expect(url).toBe('/vault/items/4');
        expect(body).not.toHaveProperty('password');
        expect(body).toMatchObject({ title: 'Banco', username: 'eu' });
        expect(config).toEqual(sessionHeaders);
    });

    it('shows the server message when saving is refused', async () => {
        mockPost.mockRejectedValue({
            response: { status: 400, data: { error: 'Título obrigatório no servidor' } },
        });
        renderWithoutBackend(<FormHarness initialDraft={{ title: 'x' }} />);

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_FORM_SAVE' }));

        expect(await screen.findByText('Título obrigatório no servidor')).toBeInTheDocument();
    });

    it('fills the password with the generated one and reveals it', async () => {
        renderWithoutBackend(<FormHarness initialDraft={{ title: 'x' }} />);

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_GENERATE_PASSWORD' }));
        const generated = screen.getByTestId('vault-generated-password').textContent ?? '';
        fireEvent.click(screen.getByRole('button', { name: 'VAULT_GENERATOR_USE' }));

        const passwordField = screen.getByLabelText(/VAULT_FIELD_PASSWORD/);
        expect(passwordField).toHaveValue(generated);
        expect(passwordField).toHaveAttribute('type', 'text');
    });

    it('toggles the password visibility', async () => {
        renderWithoutBackend(<FormHarness initialDraft={{ password: 'abc' }} />);

        const passwordField = await screen.findByLabelText(/VAULT_FIELD_PASSWORD/);
        expect(passwordField).toHaveAttribute('type', 'password');
        fireEvent.click(screen.getByRole('button', { name: 'VAULT_SHOW_PASSWORD' }));

        expect(passwordField).toHaveAttribute('type', 'text');
    });
});
