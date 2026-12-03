import { screen, waitFor } from '@testing-library/react';
import NotificationProvider from '@/components/providers/notificationProvider';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import NotificationDropdown from './NotificationDropdown';

describe('NotificationDropdown without mocks', () => {
    it('mounts against an absent backend and shows the empty state', async () => {
        renderWithoutBackend(
            <NotificationProvider>
                <NotificationDropdown onClose={jest.fn()} />
            </NotificationProvider>
        );

        expect(await screen.findByText('NO_NOTIFICATIONS')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'VIEW_ALL_NOTIFICATIONS' })).toBeInTheDocument();
        await waitFor(() =>
            expect(screen.queryByRole('button', { name: 'MARK_ALL_AS_READ' })).not.toBeInTheDocument()
        );
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });
});
