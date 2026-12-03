import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import useI18n from '@/components/i18n/provider/i18nContext';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { markAllNotificationsAsRead, markNotificationAsRead } from '@/service/notifications';
import {
    applyMarkAllAsReadToCaches,
    applyMarkOneAsReadToCaches,
    NOTIFICATIONS_DROPDOWN_KEY,
    NOTIFICATIONS_PAGE_KEY,
    NOTIFICATIONS_UNREAD_COUNT_KEY,
    restoreNotificationCaches,
    snapshotNotificationCaches,
    type NotificationCachesSnapshot,
} from './notificationReadCache';

interface OptimisticContext {
    snapshot: NotificationCachesSnapshot;
}

export const useMarkNotificationsAsRead = () => {
    const queryClient = useQueryClient();
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();

    const cancelCountAndDropdownRefetches = () =>
        Promise.all([
            queryClient.cancelQueries({ queryKey: NOTIFICATIONS_UNREAD_COUNT_KEY }),
            queryClient.cancelQueries({ queryKey: NOTIFICATIONS_DROPDOWN_KEY }),
        ]);

    const refreshCountAndDropdownKeepingPages = async () => {
        await Promise.all([
            queryClient.invalidateQueries({ queryKey: NOTIFICATIONS_UNREAD_COUNT_KEY }),
            queryClient.invalidateQueries({ queryKey: NOTIFICATIONS_DROPDOWN_KEY }),
            queryClient.invalidateQueries({
                queryKey: NOTIFICATIONS_PAGE_KEY,
                refetchType: 'none',
            }),
        ]);
    };

    const rollbackAndNotify = (
        error: unknown,
        fallbackMessageKey: string,
        context: OptimisticContext | undefined
    ) => {
        restoreNotificationCaches(queryClient, context?.snapshot);
        enqueueSnackbar(extractBackendErrorMessage(error) ?? t(fallbackMessageKey), {
            variant: 'error',
        });
    };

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
