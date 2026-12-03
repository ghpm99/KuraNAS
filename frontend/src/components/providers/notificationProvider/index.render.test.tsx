import { screen, waitFor } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import { useNotifications } from './notificationContext';
import NotificationProvider from './index';

function NotificationStateProbe() {
    const { unreadCount, notifications, isLoading } = useNotifications();

    return (
        <div>
            <span data-testid="unread-count">{String(unreadCount)}</span>
            <span data-testid="notifications-size">{String(notifications.length)}</span>
            <span data-testid="is-loading">{String(isLoading)}</span>
        </div>
    );
}

describe('NotificationProvider without mocks', () => {
    it('falls back to zero unread and an empty list when the backend is absent', async () => {
        renderWithoutBackend(
            <NotificationProvider>
                <NotificationStateProbe />
            </NotificationProvider>
        );

        await waitFor(() => expect(screen.getByTestId('is-loading')).toHaveTextContent('false'));
        expect(screen.getByTestId('unread-count')).toHaveTextContent('0');
        expect(screen.getByTestId('notifications-size')).toHaveTextContent('0');
    });
});
