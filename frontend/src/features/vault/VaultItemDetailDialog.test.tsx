import { act, fireEvent, screen, waitFor } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import type { VaultItemDto } from '@/types/vault';
import VaultItemDetailDialog from './VaultItemDetailDialog';
import { buildVaultItem, sessionHeaders } from './vaultTestFixtures';
import WithOpenVaultSession from './WithOpenVaultSession';

const mockGet = jest.fn();
const mockDelete = jest.fn();

jest.mock('@/service', () => ({
    apiBase: {
        get: (...args: unknown[]) => mockGet(...args),
        delete: (...args: unknown[]) => mockDelete(...args),
    },
}));

const renderDetail = (item: VaultItemDto, handlers = { onClose: jest.fn(), onEdit: jest.fn() }) =>
    renderWithoutBackend(
        <WithOpenVaultSession>
            <VaultItemDetailDialog item={item} {...handlers} />
        </WithOpenVaultSession>
    );

const answerPassword = (password = 's3nh4-secreta') =>
    mockGet.mockImplementation((url: string) =>
        url === '/vault/items/5/password'
            ? Promise.resolve({ data: { password }, headers: {} })
            : Promise.reject(new Error('unexpected url'))
    );

describe('VaultItemDetailDialog', () => {
    beforeEach(() => {
        mockGet.mockReset();
        mockDelete.mockReset();
    });

    it('renders a partial item without crashing and hides the password', async () => {
        const partialItem = { id: 5 } as unknown as VaultItemDto;

        renderDetail(partialItem);

        expect(await screen.findByTestId('vault-password-value')).toHaveTextContent('••••');
    });

    it('never shows the password until revealed, then hides it after 15 seconds', async () => {
        jest.useFakeTimers();
        answerPassword();
        renderDetail(buildVaultItem(5));
        await act(async () => {
            await jest.advanceTimersByTimeAsync(10);
        });
        expect(screen.queryByText('s3nh4-secreta')).not.toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'VAULT_REVEAL_PASSWORD' }));
        await act(async () => {
            await jest.advanceTimersByTimeAsync(10);
        });

        expect(screen.getByTestId('vault-password-value')).toHaveTextContent('s3nh4-secreta');
        expect(mockGet).toHaveBeenCalledWith('/vault/items/5/password', sessionHeaders);

        await act(async () => {
            await jest.advanceTimersByTimeAsync(15_000);
        });

        expect(screen.getByTestId('vault-password-value')).not.toHaveTextContent('s3nh4-secreta');
        jest.useRealTimers();
    });

    it('copies the password without showing it', async () => {
        answerPassword();
        const writeText = jest.fn().mockResolvedValue(undefined);
        Object.assign(navigator, { clipboard: { writeText } });
        renderDetail(buildVaultItem(5));

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_COPY_PASSWORD' }));

        await waitFor(() => expect(writeText).toHaveBeenCalledWith('s3nh4-secreta'));
        expect(screen.getByTestId('vault-password-value')).not.toHaveTextContent('s3nh4-secreta');
    });

    it('copies the username', async () => {
        const writeText = jest.fn().mockResolvedValue(undefined);
        Object.assign(navigator, { clipboard: { writeText } });
        renderDetail(buildVaultItem(5));

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_COPY_USERNAME' }));

        await waitFor(() => expect(writeText).toHaveBeenCalledWith('usuario5'));
    });

    it('asks for confirmation before deleting and then calls the delete route', async () => {
        mockDelete.mockResolvedValue({ data: undefined, status: 204, headers: {} });
        const onClose = jest.fn();
        renderDetail(buildVaultItem(5), { onClose, onEdit: jest.fn() });

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_DELETE_ACTION' }));
        expect(mockDelete).not.toHaveBeenCalled();
        expect(screen.getByText('VAULT_DELETE_CONFIRM_TITLE')).toBeInTheDocument();

        const confirmButtons = screen.getAllByRole('button', { name: 'VAULT_DELETE_ACTION' });
        fireEvent.click(confirmButtons[confirmButtons.length - 1] as HTMLElement);

        await waitFor(() =>
            expect(mockDelete).toHaveBeenCalledWith('/vault/items/5', sessionHeaders)
        );
        await waitFor(() => expect(onClose).toHaveBeenCalled());
    });

    it('shows the server message when the delete is refused', async () => {
        mockDelete.mockRejectedValue({
            response: { status: 404, data: { error: 'Item não encontrado' } },
        });
        renderDetail(buildVaultItem(5));

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_DELETE_ACTION' }));
        const confirmButtons = screen.getAllByRole('button', { name: 'VAULT_DELETE_ACTION' });
        fireEvent.click(confirmButtons[confirmButtons.length - 1] as HTMLElement);

        expect(await screen.findByText('Item não encontrado')).toBeInTheDocument();
    });

    it('asks to edit the item', async () => {
        const onEdit = jest.fn();
        const item = buildVaultItem(5);
        renderDetail(item, { onClose: jest.fn(), onEdit });

        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_EDIT_ACTION' }));

        expect(onEdit).toHaveBeenCalledWith(item);
    });
});
