import { fireEvent, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultItemList from './VaultItemList';
import type useVaultItems from './useVaultItems';
import { buildVaultItem } from './vaultTestFixtures';

type ItemsState = ReturnType<typeof useVaultItems>;

const buildItemsState = (overrides: Partial<ItemsState> = {}): ItemsState => ({
    items: [],
    isLoading: false,
    isError: false,
    isNextPageError: false,
    hasNextPage: false,
    isFetchingNextPage: false,
    errorMessage: undefined,
    fetchNextPage: jest.fn(),
    retryFailedPage: jest.fn(),
    reload: jest.fn(),
    ...overrides,
});

describe('VaultItemList', () => {
    it('renders the loading state without a backend', () => {
        renderWithoutBackend(
            <VaultItemList
                itemsState={buildItemsState({ isLoading: true })}
                hasSearch={false}
                onClearSearch={jest.fn()}
                onOpenItem={jest.fn()}
            />
        );

        expect(screen.getByLabelText('VAULT_ITEMS_LOADING')).toBeInTheDocument();
        expect(screen.queryByText('VAULT_EMPTY_TITLE')).not.toBeInTheDocument();
    });

    it('shows the server message on a first page failure instead of the empty state', () => {
        renderWithoutBackend(
            <VaultItemList
                itemsState={buildItemsState({ isError: true, errorMessage: 'Falha do servidor' })}
                hasSearch={false}
                onClearSearch={jest.fn()}
                onOpenItem={jest.fn()}
            />
        );

        expect(screen.getByText('Falha do servidor')).toBeInTheDocument();
        expect(screen.queryByText('VAULT_EMPTY_TITLE')).not.toBeInTheDocument();
    });

    it('offers to clear the search when nothing matches', () => {
        const onClearSearch = jest.fn();
        renderWithoutBackend(
            <VaultItemList
                itemsState={buildItemsState()}
                hasSearch
                onClearSearch={onClearSearch}
                onOpenItem={jest.fn()}
            />
        );

        fireEvent.click(screen.getByRole('button', { name: 'VAULT_SEARCH_CLEAR' }));

        expect(onClearSearch).toHaveBeenCalledTimes(1);
    });

    it('lists the items with the total at the end', () => {
        renderWithoutBackend(
            <VaultItemList
                itemsState={buildItemsState({ items: [buildVaultItem(1), buildVaultItem(2)] })}
                hasSearch={false}
                onClearSearch={jest.fn()}
                onOpenItem={jest.fn()}
            />
        );

        expect(screen.getAllByRole('listitem')).toHaveLength(2);
        expect(screen.getByText(/VAULT_ITEMS_TOTAL/)).toBeInTheDocument();
    });
});
