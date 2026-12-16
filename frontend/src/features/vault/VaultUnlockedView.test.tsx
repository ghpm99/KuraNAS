import { fireEvent, screen, waitFor } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultUnlockedView from './VaultUnlockedView';
import useVaultItemEditor from './useVaultItemEditor';
import { buildVaultItemsPage, sessionHeaders } from './vaultTestFixtures';
import WithOpenVaultSession from './WithOpenVaultSession';

const mockGet = jest.fn();
const mockPost = jest.fn();

jest.mock('@/service', () => ({
    apiBase: {
        get: (...args: unknown[]) => mockGet(...args),
        post: (...args: unknown[]) => mockPost(...args),
    },
}));

const UnlockedViewHarness = () => {
    const editor = useVaultItemEditor();
    return (
        <WithOpenVaultSession>
            <VaultUnlockedView editor={editor} />
        </WithOpenVaultSession>
    );
};

const answerItems = (pageBuilder: (page: number, searchText: string) => unknown) => {
    mockGet.mockImplementation(
        (url: string, config?: { params?: { page?: number; q?: string } }) =>
            url === '/vault/items'
                ? pageBuilder(config?.params?.page ?? 1, config?.params?.q ?? '')
                : Promise.reject(new Error('unexpected url'))
    );
};

const respondWith = (itemIds: number[], page: number, hasNext: boolean) =>
    Promise.resolve({ data: buildVaultItemsPage(itemIds, page, hasNext), headers: {} });

const itemsCalls = () => mockGet.mock.calls.filter(([url]) => url === '/vault/items');

const intersectOnObserve = () => {
    window.IntersectionObserver = class {
        constructor(private readonly onIntersect: IntersectionObserverCallback) {}
        observe() {
            this.onIntersect(
                [{ isIntersecting: true } as IntersectionObserverEntry],
                this as unknown as IntersectionObserver
            );
        }
        unobserve() {}
        disconnect() {}
        takeRecords() {
            return [];
        }
        root = null;
        rootMargin = '';
        thresholds = [];
    } as unknown as typeof IntersectionObserver;
};

describe('VaultUnlockedView', () => {
    const originalIntersectionObserver = window.IntersectionObserver;

    beforeEach(() => {
        mockGet.mockReset();
        mockPost.mockReset();
    });

    afterEach(() => {
        window.IntersectionObserver = originalIntersectionObserver;
    });

    it('shows a list error, never the empty state, when the backend is absent', async () => {
        answerItems(() => Promise.reject(new Error('network')));

        renderWithoutBackend(<UnlockedViewHarness />);

        expect(await screen.findByText('VAULT_ITEMS_LOAD_ERROR')).toBeInTheDocument();
        expect(screen.queryByText('VAULT_EMPTY_TITLE')).not.toBeInTheDocument();
    });

    it('lists the first page of items sending page, page_size, q and the session header', async () => {
        answerItems((page) => respondWith([1, 2], page, false));

        renderWithoutBackend(<UnlockedViewHarness />);

        expect(await screen.findByText('Item 1')).toBeInTheDocument();
        expect(screen.getByText('Item 2')).toBeInTheDocument();
        expect(mockGet).toHaveBeenCalledWith('/vault/items', {
            params: { q: '', page: 1, page_size: 50 },
            ...sessionHeaders,
        });
        expect(screen.getByText(/VAULT_ITEMS_TOTAL/)).toBeInTheDocument();
    });

    it('shows the empty state only after a successful empty response', async () => {
        answerItems((page) => respondWith([], page, false));

        renderWithoutBackend(<UnlockedViewHarness />);

        expect(await screen.findByText('VAULT_EMPTY_TITLE')).toBeInTheDocument();
    });

    it('appends the next page keeping the first page on screen', async () => {
        intersectOnObserve();
        answerItems((page) =>
            page === 1 ? respondWith([1, 2], 1, true) : respondWith([3], 2, false)
        );

        renderWithoutBackend(<UnlockedViewHarness />);

        expect(await screen.findByText('Item 3')).toBeInTheDocument();
        expect(screen.getByText('Item 1')).toBeInTheDocument();
        expect(screen.getByText('Item 2')).toBeInTheDocument();
        expect(itemsCalls()).toHaveLength(2);
    });

    it('keeps the loaded items and offers a retry when the next page fails', async () => {
        intersectOnObserve();
        answerItems((page) =>
            page === 1 ? respondWith([1, 2], 1, true) : Promise.reject(new Error('down'))
        );

        renderWithoutBackend(<UnlockedViewHarness />);

        expect(await screen.findByText('VAULT_ITEMS_LOAD_ERROR')).toBeInTheDocument();
        expect(screen.getByText('Item 1')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Tentar novamente' })).toBeInTheDocument();
    });

    it('searches on the server with the typed text after the debounce', async () => {
        answerItems((page, searchText) =>
            searchText === 'banco' ? respondWith([7], page, false) : respondWith([1], page, false)
        );
        renderWithoutBackend(<UnlockedViewHarness />);
        await screen.findByText('Item 1');

        fireEvent.change(screen.getByLabelText('VAULT_SEARCH_PLACEHOLDER'), {
            target: { value: 'banco' },
        });

        expect(await screen.findByText('Item 7')).toBeInTheDocument();
        expect(screen.queryByText('Item 1')).not.toBeInTheDocument();
    });

    it('shows the search empty state with a way to clear it', async () => {
        answerItems((page, searchText) =>
            searchText === 'zzz' ? respondWith([], page, false) : respondWith([1], page, false)
        );
        renderWithoutBackend(<UnlockedViewHarness />);
        await screen.findByText('Item 1');

        fireEvent.change(screen.getByLabelText('VAULT_SEARCH_PLACEHOLDER'), {
            target: { value: 'zzz' },
        });
        fireEvent.click(await screen.findByRole('button', { name: 'VAULT_SEARCH_CLEAR' }));

        expect(await screen.findByText('Item 1')).toBeInTheDocument();
    });

    it('opens the detail of an item', async () => {
        answerItems((page) => respondWith([1], page, false));
        renderWithoutBackend(<UnlockedViewHarness />);

        fireEvent.click(await screen.findByRole('button', { name: /Item 1/ }));

        expect(await screen.findByTestId('vault-password-value')).toBeInTheDocument();
    });

    it('opens the creation form and creates an item, refreshing the list', async () => {
        let hasCreated = false;
        answerItems((page) => respondWith(hasCreated ? [1, 2] : [1], page, false));
        mockPost.mockImplementation(() => {
            hasCreated = true;
            return Promise.resolve({ data: { id: 2, title: 'Novo' }, status: 201, headers: {} });
        });
        renderWithoutBackend(<UnlockedViewHarness />);
        await screen.findByText('Item 1');

        fireEvent.click(screen.getByRole('button', { name: 'VAULT_NEW_ITEM' }));
        fireEvent.change(await screen.findByLabelText(/VAULT_FIELD_TITLE/), {
            target: { value: 'Novo' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'VAULT_FORM_SAVE' }));

        await waitFor(() => expect(mockPost).toHaveBeenCalled());
        expect(await screen.findByText('Item 2')).toBeInTheDocument();
    });
});
