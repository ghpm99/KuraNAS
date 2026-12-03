import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import NotificationsScreen from './NotificationsScreen';
import { I18nContextProvider } from '@/components/i18n/provider/i18nContext';
import { apiBase } from '@/service';
import { buildServerPage } from '@/shared/test/buildServerPage';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), put: jest.fn(), delete: jest.fn() },
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; put: jest.Mock; delete: jest.Mock };

const buildNotification = (id: number, isRead: boolean) => ({
    id,
    type: 'info',
    title: `Notificacao ${id}`,
    message: 'ok',
    is_read: isRead,
    created_at: '2026-06-01T00:00:00Z',
    group_count: 1,
    is_grouped: false,
    target_type: 'file',
    target_id: 7,
});

const translate = (key: string, options?: Record<string, string>) =>
    options?.count ? `${key}:${options.count}` : key;

let serverNotifications: ReturnType<typeof buildNotification>[] = [];

const serveList = () =>
    Promise.resolve({
        data: {
            ...buildServerPage(serverNotifications, { page: 1, pageSize: 50, hasNext: false }),
            next_cursor: null,
        },
    });

const serveUnreadCount = () =>
    Promise.resolve({
        data: { unread_count: serverNotifications.filter((item) => !item.is_read).length },
    });

const renderScreen = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
        <I18nContextProvider value={{ t: translate }}>
            <QueryClientProvider client={client}>
                <SnackbarProvider>
                    <MemoryRouter initialEntries={['/notifications']}>
                        <Routes>
                            <Route path="/notifications" element={<NotificationsScreen />} />
                            <Route path="*" element={<div>other route</div>} />
                        </Routes>
                    </MemoryRouter>
                </SnackbarProvider>
            </QueryClientProvider>
        </I18nContextProvider>
    );
    return client;
};

const menuButtonOf = (title: string): HTMLElement => {
    const buttons = screen.getAllByRole('button', { name: 'NOTIFICATION_ITEM_MENU' });
    const titles = screen.getAllByText(/^Notificacao \d+$/).map((element) => element.textContent);
    return buttons[titles.indexOf(title)] as HTMLElement;
};

const unreadCountRequests = () =>
    mockedApi.get.mock.calls.filter(([url]) => url === '/notifications/unread-count');

describe('notification item menu and clear read', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        serverNotifications = [buildNotification(1, false), buildNotification(2, true)];
        mockedApi.get.mockImplementation((url: string) =>
            url === '/notifications/unread-count' ? serveUnreadCount() : serveList()
        );
    });

    it('opens the menu without navigating or marking as read', async () => {
        renderScreen();
        await screen.findByText('Notificacao 1');

        fireEvent.click(menuButtonOf('Notificacao 1'));

        expect(await screen.findByText('NOTIFICATION_MARK_AS_READ')).toBeInTheDocument();
        expect(screen.queryByText('other route')).not.toBeInTheDocument();
        expect(mockedApi.put).not.toHaveBeenCalled();
    });

    it('marks a read notification as unread optimistically and sends PUT /:id/unread', async () => {
        mockedApi.put.mockImplementation(() => {
            serverNotifications = [buildNotification(1, false), buildNotification(2, false)];
            return Promise.resolve({ data: undefined });
        });
        renderScreen();
        await screen.findByText('Notificacao 2');
        const requestsBefore = unreadCountRequests().length;

        fireEvent.click(menuButtonOf('Notificacao 2'));
        fireEvent.click(await screen.findByText('NOTIFICATION_MARK_AS_UNREAD'));

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledWith('/notifications/2/unread'));
        expect(screen.queryByText('other route')).not.toBeInTheDocument();
        await waitFor(() => expect(unreadCountRequests().length).toBeGreaterThan(requestsBefore));
    });

    it('disables only the menu button of the item while its mutation is pending', async () => {
        mockedApi.put.mockReturnValue(new Promise(() => undefined));
        renderScreen();
        await screen.findByText('Notificacao 2');

        fireEvent.click(menuButtonOf('Notificacao 2'));
        fireEvent.click(await screen.findByText('NOTIFICATION_MARK_AS_UNREAD'));

        await waitFor(() => expect(menuButtonOf('Notificacao 2')).toBeDisabled());
        expect(menuButtonOf('Notificacao 1')).toBeEnabled();
    });

    it('rolls back mark as unread and shows the server message on failure', async () => {
        mockedApi.put.mockRejectedValue({ response: { data: { error: 'servidor recusou' } } });
        renderScreen();
        await screen.findByText('Notificacao 2');

        fireEvent.click(menuButtonOf('Notificacao 2'));
        fireEvent.click(await screen.findByText('NOTIFICATION_MARK_AS_UNREAD'));

        expect(await screen.findByText('servidor recusou')).toBeInTheDocument();
        fireEvent.click(menuButtonOf('Notificacao 2'));
        expect(await screen.findByText('NOTIFICATION_MARK_AS_UNREAD')).toBeInTheDocument();
    });

    it('asks for confirmation, then removes the item optimistically and sends DELETE /:id', async () => {
        mockedApi.delete.mockImplementation(() => {
            serverNotifications = [buildNotification(2, true)];
            return Promise.resolve({ data: undefined });
        });
        renderScreen();
        await screen.findByText('Notificacao 1');

        fireEvent.click(menuButtonOf('Notificacao 1'));
        fireEvent.click(await screen.findByText('DELETE'));
        expect(mockedApi.delete).not.toHaveBeenCalled();
        const dialog = await screen.findByRole('dialog');
        fireEvent.click(within(dialog).getByRole('button', { name: 'DELETE' }));

        await waitFor(() => expect(screen.queryByText('Notificacao 1')).not.toBeInTheDocument());
        expect(mockedApi.delete).toHaveBeenCalledWith('/notifications/1');
        expect(screen.getByText('Notificacao 2')).toBeInTheDocument();
        expect(screen.queryByText('other route')).not.toBeInTheDocument();
    });

    it('cancelling the delete confirmation sends nothing', async () => {
        renderScreen();
        await screen.findByText('Notificacao 1');

        fireEvent.click(menuButtonOf('Notificacao 1'));
        fireEvent.click(await screen.findByText('DELETE'));
        fireEvent.click(within(await screen.findByRole('dialog')).getByText('ACTION_CANCEL'));

        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
        expect(mockedApi.delete).not.toHaveBeenCalled();
        expect(screen.getByText('Notificacao 1')).toBeInTheDocument();
    });

    it('restores the item and shows the server message when delete fails', async () => {
        let rejectDelete: (reason: unknown) => void = () => undefined;
        mockedApi.delete.mockReturnValue(
            new Promise((_resolve, reject) => {
                rejectDelete = reject;
            })
        );
        renderScreen();
        await screen.findByText('Notificacao 1');

        fireEvent.click(menuButtonOf('Notificacao 1'));
        fireEvent.click(await screen.findByText('DELETE'));
        fireEvent.click(
            within(await screen.findByRole('dialog')).getByRole('button', { name: 'DELETE' })
        );
        await waitFor(() => expect(screen.queryByText('Notificacao 1')).not.toBeInTheDocument());

        rejectDelete({ response: { data: { error: 'nao foi possivel excluir' } } });

        expect(await screen.findByText('nao foi possivel excluir')).toBeInTheDocument();
        expect(screen.getByText('Notificacao 1')).toBeInTheDocument();
    });

    it('clear read: confirm, request, snackbar with the deleted count and reload from the start', async () => {
        mockedApi.delete.mockImplementation(() => {
            serverNotifications = [buildNotification(1, false)];
            return Promise.resolve({ data: { deleted: 1 } });
        });
        renderScreen();
        await screen.findByText('Notificacao 2');

        fireEvent.click(screen.getByRole('button', { name: 'NOTIFICATIONS_CLEAR_READ' }));
        const dialog = await screen.findByRole('dialog');
        expect(mockedApi.delete).not.toHaveBeenCalled();
        fireEvent.click(within(dialog).getByRole('button', { name: 'NOTIFICATIONS_CLEAR_READ' }));

        expect(await screen.findByText('NOTIFICATIONS_READ_CLEARED:1')).toBeInTheDocument();
        expect(mockedApi.delete).toHaveBeenCalledWith('/notifications/read');
        await waitFor(() => expect(screen.queryByText('Notificacao 2')).not.toBeInTheDocument());
    });

    it('clear read: cancel sends nothing', async () => {
        renderScreen();
        await screen.findByText('Notificacao 2');

        fireEvent.click(screen.getByRole('button', { name: 'NOTIFICATIONS_CLEAR_READ' }));
        fireEvent.click(within(await screen.findByRole('dialog')).getByText('ACTION_CANCEL'));

        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
        expect(mockedApi.delete).not.toHaveBeenCalled();
    });

    it('clear read: disables the button while pending and shows the server message on error', async () => {
        let rejectClear: (reason: unknown) => void = () => undefined;
        mockedApi.delete.mockReturnValue(
            new Promise((_resolve, reject) => {
                rejectClear = reject;
            })
        );
        renderScreen();
        await screen.findByText('Notificacao 2');

        fireEvent.click(screen.getByRole('button', { name: 'NOTIFICATIONS_CLEAR_READ' }));
        fireEvent.click(
            within(await screen.findByRole('dialog')).getByRole('button', {
                name: 'NOTIFICATIONS_CLEAR_READ',
            })
        );

        await waitFor(() =>
            expect(screen.getByRole('button', { name: 'NOTIFICATIONS_CLEAR_READ' })).toBeDisabled()
        );
        rejectClear({ response: { data: { error: 'falha ao limpar' } } });

        expect(await screen.findByText('falha ao limpar')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'NOTIFICATIONS_CLEAR_READ' })).toBeEnabled();
    });
});
