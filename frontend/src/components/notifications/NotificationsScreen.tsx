import { Box, Button, CircularProgress, Tab, Tabs, Typography } from '@mui/material';
import { useInfiniteQuery, useQuery } from '@tanstack/react-query';
import { Bell, RefreshCw } from 'lucide-react';
import { useSnackbar } from 'notistack';
import { useMemo, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import ConfirmDialog from '@/components/confirmDialog/ConfirmDialog';
import EmptyState from '@/components/emptyState/emptyState';
import PageContainer from '@/components/layout/PageContainer';
import PageHeader from '@/components/layout/PageHeader';
import UiButton from '@/components/ui/Button/Button';
import ListFeedback from '@/components/listFeedback/ListFeedback';
import useI18n from '@/components/i18n/provider/i18nContext';
import useReloadInfiniteListFromStart from '@/shared/hooks/useReloadInfiniteListFromStart';
import useRetryFailedPage from '@/shared/hooks/useRetryFailedPage';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { getNotifications, getUnreadCount } from '@/service/notifications';
import type { Notification, NotificationCursor } from '@/types/notification';
import NotificationItem from './NotificationItem';
import {
    buildNotificationsFilterParams,
    parseNotificationsFilter,
    writeNotificationsFilter,
    type NotificationsFilter,
} from './notificationsFilter';
import { flattenUniqueNotifications } from './notificationReadCache';
import { resolveNotificationTargetRoute } from './notificationTargetRoute';
import { useManageNotifications } from './useManageNotifications';
import { useMarkNotificationsAsRead } from './useMarkNotificationsAsRead';

const PAGE_SIZE = 50;

export default function NotificationsScreen() {
    const { t } = useI18n();
    const navigate = useNavigate();
    const { enqueueSnackbar } = useSnackbar();
    const [searchParams, setSearchParams] = useSearchParams();
    const activeFilter = useMemo(() => parseNotificationsFilter(searchParams), [searchParams]);
    const notificationsQueryKey = useMemo(
        () => ['notifications-page', activeFilter],
        [activeFilter]
    );

    const notificationsQuery = useInfiniteQuery({
        queryKey: notificationsQueryKey,
        queryFn: ({ pageParam }) =>
            getNotifications({
                cursor: pageParam,
                pageSize: PAGE_SIZE,
                ...buildNotificationsFilterParams(activeFilter),
            }),
        initialPageParam: undefined as NotificationCursor | undefined,
        getNextPageParam: (lastPage) => lastPage?.next_cursor ?? undefined,
    });

    const unreadCountQuery = useQuery({
        queryKey: ['notifications-unread-count'],
        queryFn: getUnreadCount,
    });
    const hasUnreadNotifications = (unreadCountQuery.data?.unread_count ?? 0) > 0;

    const {
        data,
        isLoading,
        isError,
        isFetchNextPageError,
        error,
        refetch,
        fetchNextPage,
        hasNextPage,
        isFetchingNextPage,
        isRefetching,
    } = notificationsQuery;
    const isReloading = isRefetching && !isFetchingNextPage;

    const reloadFromStart = useReloadInfiniteListFromStart(
        notificationsQueryKey,
        notificationsQuery
    );

    const reload = async () => {
        const { isReloadFailed, reloadError } = await reloadFromStart();
        if (!isReloadFailed) return;
        enqueueSnackbar(
            extractBackendErrorMessage(reloadError) ?? t('NOTIFICATIONS_RELOAD_ERROR'),
            { variant: 'error' }
        );
    };

    const selectFilter = (filter: NotificationsFilter) =>
        setSearchParams((currentParams) => writeNotificationsFilter(currentParams, filter), {
            replace: true,
        });

    const retryFailedPage = useRetryFailedPage({ isFetchNextPageError, fetchNextPage, refetch });

    const { markOneMutation, markAllMutation } = useMarkNotificationsAsRead();

    const [notificationPendingDeletion, setNotificationPendingDeletion] =
        useState<Notification | null>(null);
    const [isClearReadConfirmOpen, setIsClearReadConfirmOpen] = useState(false);

    const { markOneAsUnreadMutation, deleteOneMutation, deleteReadMutation } =
        useManageNotifications({ onReadNotificationsDeleted: () => void reload() });

    const isItemMutationPending = (notificationId: number) =>
        [markOneMutation, markOneAsUnreadMutation, deleteOneMutation].some(
            (mutation) => mutation.isPending && mutation.variables === notificationId
        );

    const toggleReadState = (notification: Notification) =>
        notification.is_read
            ? markOneAsUnreadMutation.mutate(notification.id)
            : markOneMutation.mutate(notification.id);

    const confirmItemDeletion = () => {
        if (!notificationPendingDeletion) return;
        deleteOneMutation.mutate(notificationPendingDeletion.id);
        setNotificationPendingDeletion(null);
    };

    const confirmClearRead = () => {
        setIsClearReadConfirmOpen(false);
        deleteReadMutation.mutate();
    };

    const allNotifications = useMemo(() => flattenUniqueNotifications(data?.pages), [data?.pages]);

    const isListFullyLoaded = allNotifications.length > 0 && !hasNextPage && !isFetchNextPageError;

    const handleItemClick = (notification: Notification) => {
        const targetRoute = resolveNotificationTargetRoute(notification);
        if (!notification.is_read) {
            markOneMutation.mutate(notification.id);
        }
        if (targetRoute) {
            navigate(targetRoute);
        }
    };

    const renderEmptyState = () => {
        if (activeFilter !== 'all') {
            return (
                <EmptyState
                    title={t('NOTIFICATIONS_FILTER_EMPTY')}
                    icon={<Bell size={32} aria-hidden="true" />}
                    actions={
                        <UiButton onClick={() => selectFilter('all')}>
                            {t('NOTIFICATIONS_FILTER_CLEAR')}
                        </UiButton>
                    }
                />
            );
        }
        return (
            <EmptyState
                title={t('NO_NOTIFICATIONS')}
                icon={<Bell size={32} aria-hidden="true" />}
            />
        );
    };

    const renderBody = () => {
        if (isLoading) {
            return (
                <Box sx={{ display: 'flex', justifyContent: 'center', p: 4 }}>
                    <CircularProgress size={24} role="progressbar" aria-label={t('LOADING')} />
                </Box>
            );
        }
        return (
            <ListFeedback
                isEmpty={allNotifications.length === 0}
                isError={isError}
                isNextPageError={isFetchNextPageError}
                errorTitle={t('NOTIFICATIONS_LOAD_ERROR')}
                errorMessage={extractBackendErrorMessage(error)}
                onRetry={retryFailedPage}
                hasNextPage={hasNextPage}
                isFetchingNextPage={isFetchingNextPage}
                onLoadMore={() => void fetchNextPage()}
                emptyState={renderEmptyState()}
            >
                <Box sx={{ display: 'flex', flexDirection: 'column', gap: 0.5 }}>
                    {allNotifications.map((notification) => (
                        <NotificationItem
                            key={notification.id}
                            notification={notification}
                            onClick={() => handleItemClick(notification)}
                            onToggleRead={() => toggleReadState(notification)}
                            onDelete={() => setNotificationPendingDeletion(notification)}
                            isMenuDisabled={isItemMutationPending(notification.id)}
                        />
                    ))}
                </Box>
                {isListFullyLoaded ? (
                    <Typography
                        variant="body2"
                        color="text.secondary"
                        sx={{ textAlign: 'center', mt: 1.5 }}
                    >
                        {t('NOTIFICATIONS_TOTAL', { count: String(allNotifications.length) })}
                    </Typography>
                ) : null}
            </ListFeedback>
        );
    };

    return (
        <PageContainer>
            <PageHeader
                title={t('NOTIFICATIONS')}
                subtitle={t('NOTIFICATIONS_SUBTITLE')}
                actions={
                    <>
                        <Button
                            size="small"
                            startIcon={<RefreshCw size={14} />}
                            disabled={isLoading || isReloading}
                            onClick={() => void reload()}
                        >
                            {t('NOTIFICATIONS_RELOAD')}
                        </Button>
                        <Button
                            size="small"
                            onClick={() => markAllMutation.mutate()}
                            disabled={
                                markAllMutation.isPending ||
                                markOneMutation.isPending ||
                                !hasUnreadNotifications
                            }
                        >
                            {t('MARK_ALL_AS_READ')}
                        </Button>
                        <Button
                            size="small"
                            onClick={() => setIsClearReadConfirmOpen(true)}
                            disabled={deleteReadMutation.isPending}
                        >
                            {t('NOTIFICATIONS_CLEAR_READ')}
                        </Button>
                    </>
                }
            />

            <Tabs
                value={activeFilter}
                onChange={(_, selectedFilter: NotificationsFilter) => selectFilter(selectedFilter)}
                variant="scrollable"
                scrollButtons="auto"
                aria-label={t('NOTIFICATIONS')}
                sx={{ minHeight: 36, '& .MuiTab-root': { minHeight: 36, py: 0.5 } }}
            >
                <Tab label={t('ALL')} value="all" />
                <Tab label={t('UNREAD')} value="unread" />
                <Tab label={t('NOTIFICATION_TYPE_INFO')} value="info" />
                <Tab label={t('NOTIFICATION_TYPE_SUCCESS')} value="success" />
                <Tab label={t('NOTIFICATION_TYPE_WARNING')} value="warning" />
                <Tab label={t('NOTIFICATION_TYPE_ERROR')} value="error" />
            </Tabs>

            {renderBody()}

            <ConfirmDialog
                isOpen={notificationPendingDeletion !== null}
                title={t('NOTIFICATION_DELETE_CONFIRM_TITLE')}
                message={t('NOTIFICATION_DELETE_CONFIRM_MESSAGE')}
                confirmLabel={t('DELETE')}
                isDestructive
                onCancel={() => setNotificationPendingDeletion(null)}
                onConfirm={confirmItemDeletion}
            />
            <ConfirmDialog
                isOpen={isClearReadConfirmOpen}
                title={t('NOTIFICATIONS_CLEAR_READ_CONFIRM_TITLE')}
                message={t('NOTIFICATIONS_CLEAR_READ_CONFIRM_MESSAGE')}
                confirmLabel={t('NOTIFICATIONS_CLEAR_READ')}
                isDestructive
                onCancel={() => setIsClearReadConfirmOpen(false)}
                onConfirm={confirmClearRead}
            />
        </PageContainer>
    );
}
