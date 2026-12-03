import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import useI18n from '@/components/i18n/provider/i18nContext';
import {
    deleteNotification,
    deleteReadNotifications,
    markNotificationAsUnread,
} from '@/service/notifications';
import type { DeletedNotificationsCount } from '@/types/notification';
import {
    applyDeleteOneToCaches,
    applyMarkOneAsUnreadToCaches,
    snapshotNotificationCaches,
} from './notificationReadCache';
import { useNotificationCacheSync, type OptimisticContext } from './useNotificationCacheSync';

interface UseManageNotificationsOptions {
    onReadNotificationsDeleted: () => void;
}

export const useManageNotifications = ({
    onReadNotificationsDeleted,
}: UseManageNotificationsOptions) => {
    const queryClient = useQueryClient();
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const {
        cancelCountAndDropdownRefetches,
        refreshCountAndDropdownKeepingPages,
        refreshCountAndDropdown,
        notifyError,
        rollbackAndNotify,
    } = useNotificationCacheSync();

    const markOneAsUnreadMutation = useMutation<void, unknown, number, OptimisticContext>({
        mutationFn: markNotificationAsUnread,
        onMutate: async (notificationId) => {
            await cancelCountAndDropdownRefetches();
            const snapshot = snapshotNotificationCaches(queryClient);
            applyMarkOneAsUnreadToCaches(queryClient, snapshot, notificationId);
            return { snapshot };
        },
        onError: (error, _notificationId, context) =>
            rollbackAndNotify(error, 'ERROR_MARK_NOTIFICATION_UNREAD', context),
        onSuccess: refreshCountAndDropdownKeepingPages,
    });

    const deleteOneMutation = useMutation<void, unknown, number, OptimisticContext>({
        mutationFn: deleteNotification,
        onMutate: async (notificationId) => {
            await cancelCountAndDropdownRefetches();
            const snapshot = snapshotNotificationCaches(queryClient);
            applyDeleteOneToCaches(queryClient, snapshot, notificationId);
            return { snapshot };
        },
        onError: (error, _notificationId, context) =>
            rollbackAndNotify(error, 'ERROR_DELETE_NOTIFICATION', context),
        onSuccess: refreshCountAndDropdownKeepingPages,
    });

    const deleteReadMutation = useMutation<DeletedNotificationsCount, unknown, void>({
        mutationFn: deleteReadNotifications,
        onError: (error) => notifyError(error, 'ERROR_DELETE_READ_NOTIFICATIONS'),
        onSuccess: async ({ deleted }) => {
            enqueueSnackbar(t('NOTIFICATIONS_READ_CLEARED', { count: String(deleted) }), {
                variant: 'success',
            });
            await refreshCountAndDropdown();
            onReadNotificationsDeleted();
        },
    });

    return { markOneAsUnreadMutation, deleteOneMutation, deleteReadMutation };
};
