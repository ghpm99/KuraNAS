import { Box, Button, CircularProgress, Tab, Tabs, Typography } from '@mui/material';
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Bell, RefreshCw } from 'lucide-react';
import { useSnackbar } from 'notistack';
import { useMemo } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import EmptyState from '@/components/emptyState/emptyState';
import PageContainer from '@/components/layout/PageContainer';
import PageHeader from '@/components/layout/PageHeader';
import UiButton from '@/components/ui/Button/Button';
import ListFeedback from '@/components/listFeedback/ListFeedback';
import useI18n from '@/components/i18n/provider/i18nContext';
import useReloadInfiniteListFromStart from '@/shared/hooks/useReloadInfiniteListFromStart';
import useRetryFailedPage from '@/shared/hooks/useRetryFailedPage';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import {
    getNotifications,
    getUnreadCount,
    markAllNotificationsAsRead,
    markNotificationAsRead,
} from '@/service/notifications';
import type { Notification } from '@/types/notification';
import NotificationItem from './NotificationItem';
import {
    buildNotificationsFilterParams,
    parseNotificationsFilter,
    writeNotificationsFilter,
    type NotificationsFilter,
} from './notificationsFilter';
import { resolveNotificationTargetRoute } from './notificationTargetRoute';

const PAGE_SIZE = 50;

export default function NotificationsScreen() {
    const { t } = useI18n();
    const navigate = useNavigate();
    const queryClient = useQueryClient();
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
                page: pageParam,
                pageSize: PAGE_SIZE,
                ...buildNotificationsFilterParams(activeFilter),
            }),
        initialPageParam: 1,
        getNextPageParam: (lastPage) =>
            lastPage?.pagination?.has_next ? lastPage.pagination.page + 1 : undefined,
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

    const invalidateNotificationQueries = async () => {
        await Promise.all([
            queryClient.invalidateQueries({ queryKey: ['notifications-page'] }),
            queryClient.invalidateQueries({ queryKey: ['notifications-unread-count'] }),
            queryClient.invalidateQueries({ queryKey: ['notifications'] }),
        ]);
    };

    const markOneMutation = useMutation({
        mutationFn: markNotificationAsRead,
        onSuccess: invalidateNotificationQueries,
    });

    const markAllMutation = useMutation({
        mutationFn: markAllNotificationsAsRead,
        onSuccess: invalidateNotificationQueries,
    });

    const allNotifications = data?.pages.flatMap((page) => page?.items ?? []) ?? [];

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
                            disabled={markAllMutation.isPending || !hasUnreadNotifications}
                        >
                            {t('MARK_ALL_AS_READ')}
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
        </PageContainer>
    );
}
