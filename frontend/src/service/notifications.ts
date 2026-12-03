import type {
    DeletedNotificationsCount,
    NotificationCursor,
    NotificationsPage,
    UnreadCount,
} from '@/types/notification';
import { apiBase } from './index';

interface ListNotificationsParams {
    page?: number;
    pageSize?: number;
    type?: string;
    is_read?: boolean;
    cursor?: NotificationCursor;
}

export const getNotifications = async ({
    page = 1,
    pageSize = 20,
    type: notifType,
    is_read,
    cursor,
}: ListNotificationsParams = {}) => {
    const response = await apiBase.get<NotificationsPage>('/notifications', {
        params: {
            page: cursor ? undefined : page,
            page_size: pageSize,
            type: notifType,
            is_read,
            before_created_at: cursor?.created_at,
            before_id: cursor?.id,
        },
    });
    if (!Array.isArray(response.data?.items)) {
        throw new Error('invalid notifications response');
    }
    return response.data;
};

export const getUnreadCount = async () => {
    const response = await apiBase.get<UnreadCount>('/notifications/unread-count');
    return response.data;
};

export const markNotificationAsRead = async (id: number) => {
    await apiBase.put(`/notifications/${id}/read`);
};

export const markAllNotificationsAsRead = async () => {
    await apiBase.put('/notifications/read-all');
};

export const markNotificationAsUnread = async (id: number) => {
    await apiBase.put(`/notifications/${id}/unread`);
};

export const deleteNotification = async (id: number) => {
    await apiBase.delete(`/notifications/${id}`);
};

export const deleteReadNotifications = async (): Promise<DeletedNotificationsCount> => {
    const response = await apiBase.delete<DeletedNotificationsCount>('/notifications/read');
    if (typeof response.data?.deleted !== 'number') {
        throw new Error('invalid delete read notifications response');
    }
    return { deleted: response.data.deleted };
};
