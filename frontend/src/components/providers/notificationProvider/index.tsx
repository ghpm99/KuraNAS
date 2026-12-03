import { getNotifications, getUnreadCount } from '@/service/notifications';
import { useMarkNotificationsAsRead } from '@/components/notifications/useMarkNotificationsAsRead';
import { useQuery } from '@tanstack/react-query';
import { useMemo } from 'react';
import { NotificationContextProvider } from './notificationContext';

export const NotificationProvider = ({ children }: { children: React.ReactNode }) => {
    const unreadQuery = useQuery({
        queryKey: ['notifications-unread-count'],
        queryFn: getUnreadCount,
        refetchInterval: 30000,
    });

    const listQuery = useQuery({
        queryKey: ['notifications'],
        queryFn: () => getNotifications({ page: 1, pageSize: 5 }),
    });

    const { markOneMutation, markAllMutation } = useMarkNotificationsAsRead();

    const value = useMemo(
        () => ({
            unreadCount: unreadQuery.data?.unread_count ?? 0,
            notifications: listQuery.data?.items ?? [],
            isMarkingAllAsRead: markAllMutation.isPending,
            isLoading: unreadQuery.isLoading || listQuery.isLoading,
            markAsRead: async (id: number) => {
                await markOneMutation.mutateAsync(id).catch(() => undefined);
            },
            markAllAsRead: async () => {
                await markAllMutation.mutateAsync().catch(() => undefined);
            },
            refetch: async () => {
                await Promise.all([unreadQuery.refetch(), listQuery.refetch()]);
            },
        }),
        [markOneMutation, markAllMutation, unreadQuery, listQuery]
    );

    return <NotificationContextProvider value={value}>{children}</NotificationContextProvider>;
};

export default NotificationProvider;
