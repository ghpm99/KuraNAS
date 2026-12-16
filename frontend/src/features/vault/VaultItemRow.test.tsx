import { fireEvent, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import type { VaultItemDto } from '@/types/vault';
import VaultItemRow from './VaultItemRow';
import { buildVaultItem } from './vaultTestFixtures';

describe('VaultItemRow', () => {
    it('renders a partial item without crashing', () => {
        const partialItem = { id: 1 } as unknown as VaultItemDto;

        expect(() =>
            renderWithoutBackend(
                <ul>
                    <VaultItemRow item={partialItem} onOpen={jest.fn()} />
                </ul>
            )
        ).not.toThrow();

        expect(screen.getByText('VAULT_UNTITLED')).toBeInTheDocument();
    });

    it('shows title, username and the domain of the address', () => {
        renderWithoutBackend(
            <ul>
                <VaultItemRow item={buildVaultItem(2)} onOpen={jest.fn()} />
            </ul>
        );

        expect(screen.getByText('Item 2')).toBeInTheDocument();
        expect(screen.getByText('usuario2')).toBeInTheDocument();
        expect(screen.getByText('site2.example.com')).toBeInTheDocument();
    });

    it('opens the item on click', () => {
        const onOpen = jest.fn();
        const item = buildVaultItem(2);
        renderWithoutBackend(
            <ul>
                <VaultItemRow item={item} onOpen={onOpen} />
            </ul>
        );

        fireEvent.click(screen.getByRole('button'));

        expect(onOpen).toHaveBeenCalledWith(item);
    });
});
