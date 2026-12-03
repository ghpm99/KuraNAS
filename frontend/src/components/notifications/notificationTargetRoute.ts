import type { Notification } from '@/types/notification';
import { resolveTargetRoute } from '@/shared/navigation/targetRoute';

export const resolveNotificationTargetRoute = (notification: Notification): string | undefined =>
    resolveTargetRoute(notification.target_type, notification.target_id);
