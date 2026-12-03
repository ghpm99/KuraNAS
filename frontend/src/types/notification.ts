import type { Pagination } from '@/types/pagination';

export type NotificationType = 'info' | 'success' | 'warning' | 'error' | 'system';

export type NotificationTargetType =
    | 'file'
    | 'job'
    | 'capture'
    | 'ingest_download'
    | 'takeout_import'
    | 'email_account'
    | 'email_message'
    | 'screen';

export interface Notification {
    id: number;
    type: NotificationType;
    title: string;
    message: string;
    metadata?: Record<string, unknown>;
    is_read: boolean;
    created_at: string;
    group_key?: string;
    group_count: number;
    is_grouped: boolean;
    target_type: NotificationTargetType | null;
    target_id: string | null;
}

export interface NotificationCursor {
    created_at: string;
    id: number;
}

export interface UnreadCount {
    unread_count: number;
}

export interface DeletedNotificationsCount {
    deleted: number;
}

export interface NotificationsPage extends Pagination<Notification> {
    next_cursor?: NotificationCursor | null;
}
