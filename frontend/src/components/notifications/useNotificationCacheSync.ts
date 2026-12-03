import { useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import useI18n from '@/components/i18n/provider/i18nContext';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import {
    NOTIFICATIONS_DROPDOWN_KEY,
    NOTIFICATIONS_PAGE_KEY,
    NOTIFICATIONS_UNREAD_COUNT_KEY,
    restoreNotificationCaches,
    type NotificationCachesSnapshot,
} from './notificationReadCache';

export interface OptimisticContext {
    snapshot: NotificationCachesSnapshot;
}

export const useNotificationCacheSync = () => {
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

    const refreshCountAndDropdown = async () => {
        await Promise.all([
            queryClient.invalidateQueries({ queryKey: NOTIFICATIONS_UNREAD_COUNT_KEY }),
            queryClient.invalidateQueries({ queryKey: NOTIFICATIONS_DROPDOWN_KEY }),
        ]);
    };

    const notifyError = (error: unknown, fallbackMessageKey: string) => {
        enqueueSnackbar(extractBackendErrorMessage(error) ?? t(fallbackMessageKey), {
            variant: 'error',
        });
    };

    const rollbackAndNotify = (
        error: unknown,
        fallbackMessageKey: string,
        context: OptimisticContext | undefined
    ) => {
        restoreNotificationCaches(queryClient, context?.snapshot);
        notifyError(error, fallbackMessageKey);
    };

    return {
        cancelCountAndDropdownRefetches,
        refreshCountAndDropdownKeepingPages,
        refreshCountAndDropdown,
        notifyError,
        rollbackAndNotify,
    };
};
