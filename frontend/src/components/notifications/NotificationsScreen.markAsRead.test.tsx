import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { MemoryRouter } from 'react-router-dom';
import NotificationsScreen from './NotificationsScreen';
import NotificationDropdown from './NotificationDropdown';
import NotificationProvider from '@/components/providers/notificationProvider';
import { apiBase } from '@/service';
import { buildServerPage } from '@/shared/test/buildServerPage';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), put: jest.fn() },
}));

jest.mock('@/service/jobs', () => ({
    listJobs: jest.fn().mockResolvedValue({ items: [] }),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; put: jest.Mock };

const PAGE_SIZE = 3;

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

let serverUnreadIds: number[] = [];
let unreadCountOnServer = 0;

interface ListParams {
    before_created_at?: string;
    before_id?: number;
}

const createdAtOf = (id: number) => new Date(Date.UTC(2026, 5, 1, 0, 0, 100 - id)).toISOString();

const serveNotifications = ({ before_id: beforeId }: ListParams) => {
    const remainingIds = beforeId
        ? serverUnreadIds.filter((id) => id > beforeId)
        : serverUnreadIds;
    const pageIds = remainingIds.slice(0, PAGE_SIZE);
    const hasNext = remainingIds.length > PAGE_SIZE;
    const lastId = pageIds[pageIds.length - 1] ?? 0;
    return {
        ...buildServerPage(
            pageIds.map((id) => buildNotification(id, { created_at: createdAtOf(id) })),
            { page: 1, pageSize: PAGE_SIZE, hasNext }
        ),
        next_cursor: hasNext ? { created_at: createdAtOf(lastId), id: lastId } : null,
    };
};

const listRequests = () =>
    mockedApi.get.mock.calls.filter(([url]) => url === '/notifications');

const cursorRequests = () => listRequests().filter(([, config]) => config?.params?.before_id);

const renderWithClient = (ui: React.ReactNode, initialEntry = '/') => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
        <QueryClientProvider client={client}>
            <SnackbarProvider>
                <MemoryRouter initialEntries={[initialEntry]}>{ui}</MemoryRouter>
            </SnackbarProvider>
        </QueryClientProvider>
    );
    return client;
};

const loadAllUnreadPages = async () => {
    await screen.findByText('Notificacao 1');
    for (const lastTitleOfPage of ['Notificacao 6', 'Notificacao 9']) {
        fireEvent.click(await screen.findByRole('button', { name: 'LOAD_MORE' }));
        await screen.findByText(lastTitleOfPage);
    }
};

describe('mark notifications as read (optimistic cache update)', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        serverUnreadIds = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12];
        unreadCountOnServer = 12;
        mockedApi.get.mockImplementation((url: string, config?: { params?: ListParams }) =>
            Promise.resolve({
                data:
                    url === '/notifications/unread-count'
                        ? { unread_count: unreadCountOnServer }
                        : serveNotifications(config?.params ?? {}),
            })
        );
        mockedApi.put.mockImplementation((url: string) => {
            if (url === '/notifications/read-all') {
                serverUnreadIds = [];
                unreadCountOnServer = 0;
                return Promise.resolve({ data: undefined });
            }
            const markedId = Number(url.split('/')[2]);
            serverUnreadIds = serverUnreadIds.filter((id) => id !== markedId);
            unreadCountOnServer -= 1;
            return Promise.resolve({ data: undefined });
        });
    });

    it('removes the item from the unread tab in place without refetching loaded pages or repeating items on the next page', async () => {
        renderWithClient(<NotificationsScreen />, '/?is_read=false');
        await loadAllUnreadPages();
        const requestsBefore = mockedApi.get.mock.calls.length;

        fireEvent.click(screen.getByText('Notificacao 1'));

        await waitFor(() => expect(screen.queryByText('Notificacao 1')).not.toBeInTheDocument());
        expect(screen.getByText('Notificacao 2')).toBeInTheDocument();
        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledWith('/notifications/1/read'));
        await waitFor(() =>
            expect(
                mockedApi.get.mock.calls
                    .slice(requestsBefore)
                    .filter(([url]) => url === '/notifications/unread-count')
            ).toHaveLength(1)
        );
        expect(
            mockedApi.get.mock.calls
                .slice(requestsBefore)
                .filter(([url]) => url === '/notifications')
        ).toHaveLength(0);
        expect(listRequests()).toHaveLength(3);
        expect(cursorRequests()).toHaveLength(2);
        expect(cursorRequests().map(([, config]) => config.params.before_id)).toEqual([3, 6]);

        fireEvent.click(screen.getByRole('button', { name: 'LOAD_MORE' }));

        await screen.findByText('Notificacao 12');
        expect(screen.getAllByText('Notificacao 9')).toHaveLength(1);
        expect(screen.getAllByText(/^Notificacao \d+$/)).toHaveLength(11);
        expect(cursorRequests().map(([, config]) => config.params.before_id)).toEqual([3, 6, 9]);
        expect(screen.getAllByText(/^Notificacao \d+$/).map((node) => node.textContent)).toEqual(
            [2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12].map((id) => `Notificacao ${id}`)
        );
        expect(screen.queryByRole('button', { name: 'LOAD_MORE' })).not.toBeInTheDocument();
    });

    it('restores the item and shows the server message when marking one as read fails', async () => {
        renderWithClient(<NotificationsScreen />, '/?is_read=false');
        await screen.findByText('Notificacao 1');
        mockedApi.put.mockRejectedValue({ response: { data: { error: 'nao deu para marcar' } } });

        fireEvent.click(screen.getByText('Notificacao 1'));

        expect(await screen.findByText('nao deu para marcar')).toBeInTheDocument();
        expect(screen.getByText('Notificacao 1')).toBeInTheDocument();
        expect(screen.getAllByText(/^Notificacao \d+$/)).toHaveLength(3);
    });

    it('marks the item as read in place on the all tab and lowers the unread count immediately', async () => {
        let releaseMark: () => void = () => undefined;
        mockedApi.put.mockImplementation(
            () =>
                new Promise<{ data: undefined }>((resolve) => {
                    releaseMark = () => resolve({ data: undefined });
                })
        );
        renderWithClient(<NotificationsScreen />);
        await screen.findByText('Notificacao 1');
        expect(screen.getAllByText('UNREAD')).toHaveLength(4);

        fireEvent.click(screen.getByText('Notificacao 1'));

        await waitFor(() => expect(screen.getAllByText('UNREAD')).toHaveLength(3));
        expect(screen.getByText('Notificacao 1')).toBeInTheDocument();
        releaseMark();
    });

    it('mark all empties the unread tab optimistically and disables the button while pending', async () => {
        let releaseMarkAll: () => void = () => undefined;
        mockedApi.put.mockImplementation(
            () =>
                new Promise<{ data: undefined }>((resolve) => {
                    releaseMarkAll = () => resolve({ data: undefined });
                })
        );
        renderWithClient(<NotificationsScreen />, '/?is_read=false');
        await screen.findByText('Notificacao 1');

        fireEvent.click(screen.getByRole('button', { name: 'MARK_ALL_AS_READ' }));

        expect(await screen.findByText('NOTIFICATIONS_FILTER_EMPTY')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'MARK_ALL_AS_READ' })).toBeDisabled();
        fireEvent.click(screen.getByRole('button', { name: 'MARK_ALL_AS_READ' }));
        releaseMarkAll();
        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
    });

    it('mark all restores the list and shows the server message when it fails', async () => {
        mockedApi.put.mockRejectedValue({ response: { data: { error: 'falha ao marcar todas' } } });
        renderWithClient(<NotificationsScreen />, '/?is_read=false');
        await screen.findByText('Notificacao 1');

        fireEvent.click(screen.getByRole('button', { name: 'MARK_ALL_AS_READ' }));

        expect(await screen.findByText('falha ao marcar todas')).toBeInTheDocument();
        expect(screen.getByText('Notificacao 1')).toBeInTheDocument();
        expect(screen.queryByText('NOTIFICATIONS_FILTER_EMPTY')).not.toBeInTheDocument();
        await waitFor(() =>
            expect(screen.getByRole('button', { name: 'MARK_ALL_AS_READ' })).toBeEnabled()
        );
    });

    it('bell dropdown marks one as read optimistically and rolls back with the server message on error', async () => {
        renderWithClient(
            <NotificationProvider>
                <NotificationDropdown onClose={jest.fn()} />
            </NotificationProvider>
        );
        await screen.findByText('Notificacao 1');
        mockedApi.put.mockRejectedValue({ response: { data: { error: 'dropdown falhou' } } });

        fireEvent.click(screen.getByText('Notificacao 1'));

        expect(await screen.findByText('dropdown falhou')).toBeInTheDocument();
        expect(screen.getAllByText('UNREAD').length).toBeGreaterThan(0);
        expect(screen.getByRole('button', { name: 'MARK_ALL_AS_READ' })).toBeEnabled();
    });

    it('bell dropdown disables mark all while it is pending', async () => {
        let releaseMarkAll: () => void = () => undefined;
        mockedApi.put.mockImplementation(
            () =>
                new Promise<{ data: undefined }>((resolve) => {
                    releaseMarkAll = () => resolve({ data: undefined });
                })
        );
        renderWithClient(
            <NotificationProvider>
                <NotificationDropdown onClose={jest.fn()} />
            </NotificationProvider>
        );
        await screen.findByText('Notificacao 1');

        fireEvent.click(screen.getByRole('button', { name: 'MARK_ALL_AS_READ' }));

        await waitFor(() =>
            expect(screen.queryByRole('button', { name: 'MARK_ALL_AS_READ' })).not.toBeInTheDocument()
        );
        expect(screen.queryAllByText('UNREAD')).toHaveLength(0);
        releaseMarkAll();
        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
    });
});
