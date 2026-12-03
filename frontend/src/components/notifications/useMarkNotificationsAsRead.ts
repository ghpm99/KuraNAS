import { useMutation, useQueryClient } from '@tanstack/react-query';
import { markAllNotificationsAsRead, markNotificationAsRead } from '@/service/notifications';
import {
    applyMarkAllAsReadToCaches,
    applyMarkOneAsReadToCaches,
    snapshotNotificationCaches,
} from './notificationReadCache';
import { useNotificationCacheSync, type OptimisticContext } from './useNotificationCacheSync';

export const useMarkNotificationsAsRead = () => {
    const queryClient = useQueryClient();
    const {
        cancelCountAndDropdownRefetches,
        refreshCountAndDropdownKeepingPages,
        rollbackAndNotify,
    } = useNotificationCacheSync();

    const markOneMutation = useMutation<void, unknown, number, OptimisticContext>({
        mutationFn: markNotificationAsRead,
        onMutate: async (notificationId) => {
            await cancelCountAndDropdownRefetches();
            const snapshot = snapshotNotificationCaches(queryClient);
            applyMarkOneAsReadToCaches(queryClient, snapshot, notificationId);
            return { snapshot };
        },
        onError: (error, _notificationId, context) =>
            rollbackAndNotify(error, 'ERROR_MARK_NOTIFICATION_READ', context),
        onSuccess: refreshCountAndDropdownKeepingPages,
    });

    const markAllMutation = useMutation<void, unknown, void, OptimisticContext>({
        mutationFn: markAllNotificationsAsRead,
        onMutate: async () => {
            await cancelCountAndDropdownRefetches();
            const snapshot = snapshotNotificationCaches(queryClient);
            applyMarkAllAsReadToCaches(queryClient, snapshot);
            return { snapshot };
        },
        onError: (error, _variables, context) =>
            rollbackAndNotify(error, 'ERROR_MARK_ALL_NOTIFICATIONS_READ', context),
        onSuccess: refreshCountAndDropdownKeepingPages,
    });

    return { markOneMutation, markAllMutation };
};
