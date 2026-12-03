import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { MemoryRouter, useLocation } from 'react-router-dom';
import NotificationsScreen from './NotificationsScreen';
import { apiBase } from '@/service';
import { buildServerPage } from '@/shared/test/buildServerPage';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), put: jest.fn() },
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; put: jest.Mock };

const buildNotification = (id: number, overrides: Record<string, unknown> = {}) => ({
    id,
    type: 'info',
    title: `Notificacao ${id}`,
    message: 'ok',
    is_read: false,
    created_at: '2026-06-01T00:00:00Z',
    group_count: 1,
    is_grouped: false,
    target_type: null,
    target_id: null,
    ...overrides,
});

const NEXT_CURSOR = { created_at: '2026-06-01T00:00:00Z', id: 1 };

const buildPage = (items: unknown[], page = 1, hasNext = false) => ({
    ...buildServerPage(items, { page, pageSize: 50, hasNext }),
    next_cursor: hasNext ? NEXT_CURSOR : null,
});

const LocationProbe = () => {
    const location = useLocation();
    return (
        <>
            <span data-testid="location">{location.pathname}</span>
            <span data-testid="search">{location.search}</span>
        </>
    );
};

const renderScreen = (initialEntry = '/') => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const rendered = render(
        <QueryClientProvider client={client}>
            <SnackbarProvider>
                <MemoryRouter initialEntries={[initialEntry]}>
                    <NotificationsScreen />
                    <LocationProbe />
                </MemoryRouter>
            </SnackbarProvider>
        </QueryClientProvider>
    );
    return { ...rendered, queryClient: client };
};

let mockedUnreadCount = 1;
let mockedList: () => unknown = () => buildPage([]);

const listCalls = () => mockedApi.get.mock.calls.filter(([url]) => url === '/notifications');

const lastListParams = () => listCalls()[listCalls().length - 1]?.[1].params;

describe('components/notifications/NotificationsScreen (seam)', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockedUnreadCount = 1;
        mockedList = () => buildPage([buildNotification(9, { title: 'Backup terminou' })]);
        mockedApi.get.mockImplementation((url: string) =>
            Promise.resolve({
                data:
                    url === '/notifications/unread-count'
                        ? { unread_count: mockedUnreadCount }
                        : mockedList(),
            })
        );
        mockedApi.put.mockResolvedValue({ data: undefined });
    });

    it('renders the page header and an error state with retry when the backend is absent', async () => {
        mockedApi.get.mockRejectedValueOnce({ response: { data: { error: 'falha no servidor' } } });

        renderScreen();

        expect(
            screen.getByRole('heading', { level: 1, name: 'NOTIFICATIONS' })
        ).toBeInTheDocument();
        expect(await screen.findByText('falha no servidor')).toBeInTheDocument();
        expect(screen.getByText('NOTIFICATIONS_LOAD_ERROR')).toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'TRY_AGAIN' }));

        expect(await screen.findByText('Backup terminou')).toBeInTheDocument();
    });

    it('shows the shared empty state when there are no notifications', async () => {
        mockedApi.get.mockResolvedValue({ data: buildPage([]) });

        renderScreen();

        expect(await screen.findByRole('status')).toHaveTextContent('NO_NOTIFICATIONS');
    });

    it('clicking an unread item issues PUT /notifications/:id/read', async () => {
        renderScreen();
        await screen.findByText('Backup terminou');

        fireEvent.click(screen.getByRole('button', { name: /Backup terminou/ }));

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledWith('/notifications/9/read'));
        expect(screen.getByTestId('location')).toHaveTextContent('/');
    });

    it('clicking a notification with a target marks it read and navigates there', async () => {
        mockedApi.get.mockResolvedValue({
            data: buildPage([
                buildNotification(4, {
                    title: 'Captura pronta',
                    target_type: 'capture',
                    target_id: '4',
                }),
            ]),
        });

        renderScreen();
        await screen.findByText('Captura pronta');

        fireEvent.click(screen.getByRole('button', { name: /Captura pronta/ }));

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledWith('/notifications/4/read'));
        expect(screen.getByTestId('location')).toHaveTextContent('/captures');
    });

    it('mark-all issues PUT /notifications/read-all', async () => {
        renderScreen();
        await screen.findByText('Backup terminou');

        fireEvent.click(screen.getByText('MARK_ALL_AS_READ'));

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledWith('/notifications/read-all'));
    });

    it('loads the next page through the shared load-more sentinel', async () => {
        mockedApi.get.mockImplementation(
            (_url: string, config: { params: { before_id?: number } }) => {
                const requestedPage = config.params.before_id ? 2 : 1;
                return Promise.resolve({
                    data: buildPage(
                        [buildNotification(requestedPage, { title: `Pagina ${requestedPage}` })],
                        requestedPage,
                        requestedPage === 1
                    ),
                });
            }
        );

        renderScreen();
        await screen.findByText('Pagina 1');

        fireEvent.click(screen.getByRole('button', { name: 'LOAD_MORE' }));

        expect(await screen.findByText('Pagina 2')).toBeInTheDocument();
        expect(mockedApi.get).toHaveBeenCalledWith('/notifications', {
            params: expect.objectContaining({
                before_created_at: NEXT_CURSOR.created_at,
                before_id: NEXT_CURSOR.id,
                page_size: 50,
            }),
        });
        expect(listCalls()[1][1].params.page).toBeUndefined();
    });

    it('requests only unread notifications when the unread filter is selected', async () => {
        renderScreen();
        await screen.findByText('Backup terminou');

        fireEvent.click(screen.getByRole('tab', { name: 'UNREAD' }));

        await waitFor(() =>
            expect(mockedApi.get).toHaveBeenCalledWith('/notifications', {
                params: expect.objectContaining({ is_read: false }),
            })
        );
    });

    it('keeps page one and shows the error below when page two fails, then retries only page two', async () => {
        let hasPageTwoFailed = false;
        mockedApi.get.mockImplementation((_url: string, config: { params: { before_id?: number } }) => {
            const requestedPage = config.params.before_id ? 2 : 1;
            if (requestedPage === 2 && !hasPageTwoFailed) {
                hasPageTwoFailed = true;
                return Promise.reject({ response: { data: { error: 'falha na pagina 2' } } });
            }
            return Promise.resolve({
                data: buildPage(
                    [buildNotification(requestedPage, { title: `Pagina ${requestedPage}` })],
                    requestedPage,
                    requestedPage === 1
                ),
            });
        });

        renderScreen();
        await screen.findByText('Pagina 1');

        fireEvent.click(screen.getByRole('button', { name: 'LOAD_MORE' }));

        expect(await screen.findByText('falha na pagina 2')).toBeInTheDocument();
        expect(screen.getByText('Pagina 1')).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'LOAD_MORE' })).not.toBeInTheDocument();

        mockedApi.get.mockClear();
        fireEvent.click(screen.getByRole('button', { name: 'TRY_AGAIN' }));

        expect(await screen.findByText('Pagina 2')).toBeInTheDocument();
        expect(screen.getByText('Pagina 1')).toBeInTheDocument();
        expect(mockedApi.get).toHaveBeenCalledTimes(1);
        expect(mockedApi.get).toHaveBeenCalledWith('/notifications', {
            params: expect.objectContaining({ before_id: NEXT_CURSOR.id }),
        });
    });

    it('shows the error state instead of the empty state when the server is down from the start', async () => {
        mockedApi.get.mockRejectedValue({ response: { data: { error: 'servidor fora' } } });

        renderScreen();

        expect(await screen.findByText('servidor fora')).toBeInTheDocument();
        expect(screen.queryByText('NO_NOTIFICATIONS')).not.toBeInTheDocument();
    });

    it('keeps the notifications without an error when a background revalidation fails', async () => {
        const { queryClient } = renderScreen();
        await screen.findByText('Backup terminou');

        mockedApi.get.mockClear();
        mockedApi.get.mockRejectedValue({ response: { data: { error: 'servidor fora' } } });
        await act(() => queryClient.refetchQueries());

        expect(mockedApi.get).toHaveBeenCalled();
        expect(screen.getByText('Backup terminou')).toBeInTheDocument();
        expect(screen.queryByRole('alert')).not.toBeInTheDocument();
        expect(screen.queryByText('servidor fora')).not.toBeInTheDocument();
    });

    it('reads the type filter from the URL and requests it', async () => {
        renderScreen('/?type=error');

        await screen.findByText('Backup terminou');

        expect(lastListParams()).toMatchObject({ type: 'error', page: 1 });
        expect(screen.getByRole('tab', { name: 'NOTIFICATION_TYPE_ERROR' })).toHaveAttribute(
            'aria-selected',
            'true'
        );
    });

    it('reads the unread filter from the URL', async () => {
        renderScreen('/?is_read=false');

        await screen.findByText('Backup terminou');

        expect(lastListParams()).toMatchObject({ is_read: false });
        expect(screen.getByRole('tab', { name: 'UNREAD' })).toHaveAttribute(
            'aria-selected',
            'true'
        );
    });

    it('ignores invalid filter values in the URL', async () => {
        renderScreen('/?type=banana&is_read=maybe');

        await screen.findByText('Backup terminou');

        expect(lastListParams().type).toBeUndefined();
        expect(lastListParams().is_read).toBeUndefined();
        expect(screen.getByRole('tab', { name: 'ALL' })).toHaveAttribute('aria-selected', 'true');
    });

    it('writes the selected tab to the URL and goes back to page one', async () => {
        mockedList = () => buildPage([buildNotification(9, { title: 'Backup terminou' })], 1, true);
        renderScreen();
        await screen.findByText('Backup terminou');
        fireEvent.click(screen.getByRole('button', { name: 'LOAD_MORE' }));
        await waitFor(() => expect(lastListParams()).toMatchObject({ before_id: NEXT_CURSOR.id }));

        fireEvent.click(screen.getByRole('tab', { name: 'NOTIFICATION_TYPE_WARNING' }));

        await waitFor(() =>
            expect(screen.getByTestId('search')).toHaveTextContent('?type=warning')
        );
        await waitFor(() => expect(lastListParams()).toMatchObject({ type: 'warning', page: 1 }));
    });

    it('disables mark-all when there are no unread notifications', async () => {
        mockedUnreadCount = 0;
        renderScreen();
        await screen.findByText('Backup terminou');

        expect(screen.getByRole('button', { name: 'MARK_ALL_AS_READ' })).toBeDisabled();
    });

    it('enables mark-all when there are unread notifications', async () => {
        renderScreen();
        await screen.findByText('Backup terminou');

        await waitFor(() =>
            expect(screen.getByRole('button', { name: 'MARK_ALL_AS_READ' })).toBeEnabled()
        );
    });

    it('reload returns to page one keeping the list', async () => {
        mockedList = () => buildPage([buildNotification(9, { title: 'Backup terminou' })], 1, true);
        renderScreen();
        await screen.findByText('Backup terminou');

        mockedList = () =>
            buildPage([
                buildNotification(10, { title: 'Nova notificacao' }),
                buildNotification(9, { title: 'Backup terminou' }),
            ]);
        fireEvent.click(screen.getByRole('button', { name: /NOTIFICATIONS_RELOAD/ }));

        expect(await screen.findByText('Nova notificacao')).toBeInTheDocument();
        expect(screen.getByText('Backup terminou')).toBeInTheDocument();
        expect(lastListParams()).toMatchObject({ page: 1, page_size: 50 });
    });

    it('keeps the list and shows the server message when the reload fails', async () => {
        renderScreen();
        await screen.findByText('Backup terminou');

        mockedApi.get.mockRejectedValueOnce({
            response: { data: { error: 'banco indisponivel' } },
        });
        fireEvent.click(screen.getByRole('button', { name: /NOTIFICATIONS_RELOAD/ }));

        expect(await screen.findByText('banco indisponivel')).toBeInTheDocument();
        expect(screen.getByText('Backup terminou')).toBeInTheDocument();
    });

    it('shows the total only when there is no next page', async () => {
        mockedApi.get.mockImplementation((url: string, config?: { params: { before_id?: number } }) => {
            if (url === '/notifications/unread-count')
                return Promise.resolve({ data: { unread_count: 1 } });
            const page = config?.params.before_id ? 2 : 1;
            return Promise.resolve({
                data: buildPage(
                    [buildNotification(page, { title: `Pagina ${page}` })],
                    page,
                    page === 1
                ),
            });
        });
        renderScreen();
        await screen.findByText('Pagina 1');
        expect(screen.queryByText(/NOTIFICATIONS_TOTAL/)).not.toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'LOAD_MORE' }));

        expect(await screen.findByText(/NOTIFICATIONS_TOTAL/)).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'LOAD_MORE' })).not.toBeInTheDocument();
    });

    it('shows the filtered-empty state with a clear action, distinct from the empty state', async () => {
        mockedList = () => buildPage([]);
        renderScreen('/?type=error');

        expect(await screen.findByText('NOTIFICATIONS_FILTER_EMPTY')).toBeInTheDocument();
        expect(screen.queryByText('NO_NOTIFICATIONS')).not.toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'NOTIFICATIONS_FILTER_CLEAR' }));

        await waitFor(() => expect(screen.getByTestId('search')).toHaveTextContent(/^$/));
        expect(await screen.findByText('NO_NOTIFICATIONS')).toBeInTheDocument();
    });
});
