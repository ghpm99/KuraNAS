import type { InfiniteData, QueryClient, QueryKey } from '@tanstack/react-query';
import type {
    Notification,
    NotificationsPage as ServerNotificationsPage,
    UnreadCount,
} from '@/types/notification';

export const NOTIFICATIONS_PAGE_KEY = ['notifications-page'] as const;
export const NOTIFICATIONS_DROPDOWN_KEY = ['notifications'] as const;
export const NOTIFICATIONS_UNREAD_COUNT_KEY = ['notifications-unread-count'] as const;

type NotificationsPage = ServerNotificationsPage | undefined;
type NotificationPages = InfiniteData<NotificationsPage>;

export interface NotificationCachesSnapshot {
    pageEntries: Array<[QueryKey, NotificationPages | undefined]>;
    dropdownEntries: Array<[QueryKey, NotificationsPage]>;
    unreadCountEntries: Array<[QueryKey, UnreadCount | undefined]>;
}

const isUnreadFilterKey = (queryKey: QueryKey) => queryKey[1] === 'unread';

const mapPageItems = (
    page: NotificationsPage,
    transform: (items: Notification[]) => Notification[]
): NotificationsPage => (page ? { ...page, items: transform(page.items ?? []) } : page);

const mapPages = (
    pages: NotificationPages | undefined,
    transform: (page: NotificationsPage) => NotificationsPage
): NotificationPages | undefined =>
    pages ? { ...pages, pages: pages.pages.map(transform) } : pages;

const markItemsAsRead = (items: Notification[]) =>
    items.map((notification) =>
        notification.is_read ? notification : { ...notification, is_read: true }
    );

const closePagination = (page: NotificationsPage): NotificationsPage =>
    page
        ? { ...page, pagination: { ...page.pagination, has_next: false }, next_cursor: null }
        : page;

export const snapshotNotificationCaches = (
    queryClient: QueryClient
): NotificationCachesSnapshot => ({
    pageEntries: queryClient.getQueriesData<NotificationPages>({
        queryKey: NOTIFICATIONS_PAGE_KEY,
    }),
    dropdownEntries: queryClient.getQueriesData<NotificationsPage>({
        queryKey: NOTIFICATIONS_DROPDOWN_KEY,
    }),
    unreadCountEntries: queryClient.getQueriesData<UnreadCount>({
        queryKey: NOTIFICATIONS_UNREAD_COUNT_KEY,
    }),
});

export const restoreNotificationCaches = (
    queryClient: QueryClient,
    snapshot: NotificationCachesSnapshot | undefined
) => {
    if (!snapshot) return;
    [...snapshot.pageEntries, ...snapshot.dropdownEntries, ...snapshot.unreadCountEntries].forEach(
        ([queryKey, cachedData]) => queryClient.setQueryData(queryKey, cachedData)
    );
};

const isNotificationUnreadInSnapshot = (
    snapshot: NotificationCachesSnapshot,
    notificationId: number
) => {
    const cachedItems = [
        ...snapshot.pageEntries.flatMap(([, pages]) =>
            (pages?.pages ?? []).flatMap((page) => page?.items ?? [])
        ),
        ...snapshot.dropdownEntries.flatMap(([, page]) => page?.items ?? []),
    ];
    return cachedItems.some(
        (notification) => notification.id === notificationId && !notification.is_read
    );
};

const isNotificationReadInSnapshot = (
    snapshot: NotificationCachesSnapshot,
    notificationId: number
) => {
    const cachedItems = [
        ...snapshot.pageEntries.flatMap(([, pages]) =>
            (pages?.pages ?? []).flatMap((page) => page?.items ?? [])
        ),
        ...snapshot.dropdownEntries.flatMap(([, page]) => page?.items ?? []),
    ];
    return cachedItems.some(
        (notification) => notification.id === notificationId && notification.is_read
    );
};

const incrementUnreadCount = (queryClient: QueryClient) =>
    queryClient.setQueriesData<UnreadCount>(
        { queryKey: NOTIFICATIONS_UNREAD_COUNT_KEY },
        (cachedCount) =>
            cachedCount
                ? { ...cachedCount, unread_count: cachedCount.unread_count + 1 }
                : cachedCount
    );

const decrementUnreadCount = (queryClient: QueryClient) =>
    queryClient.setQueriesData<UnreadCount>(
        { queryKey: NOTIFICATIONS_UNREAD_COUNT_KEY },
        (cachedCount) =>
            cachedCount
                ? { ...cachedCount, unread_count: Math.max(0, cachedCount.unread_count - 1) }
                : cachedCount
    );

export const applyMarkOneAsReadToCaches = (
    queryClient: QueryClient,
    snapshot: NotificationCachesSnapshot,
    notificationId: number
) => {
    snapshot.pageEntries.forEach(([queryKey]) => {
        queryClient.setQueryData<NotificationPages | undefined>(queryKey, (pages) =>
            mapPages(pages, (page) =>
                mapPageItems(page, (items) =>
                    isUnreadFilterKey(queryKey)
                        ? items.filter((notification) => notification.id !== notificationId)
                        : items.map((notification) =>
                              notification.id === notificationId
                                  ? { ...notification, is_read: true }
                                  : notification
                          )
                )
            )
        );
    });
    queryClient.setQueriesData<NotificationsPage>(
        { queryKey: NOTIFICATIONS_DROPDOWN_KEY },
        (page) =>
            mapPageItems(page, (items) =>
                items.map((notification) =>
                    notification.id === notificationId
                        ? { ...notification, is_read: true }
                        : notification
                )
            )
    );
    if (isNotificationUnreadInSnapshot(snapshot, notificationId)) {
        decrementUnreadCount(queryClient);
    }
};

export const applyMarkOneAsUnreadToCaches = (
    queryClient: QueryClient,
    snapshot: NotificationCachesSnapshot,
    notificationId: number
) => {
    const markAsUnread = (items: Notification[]) =>
        items.map((notification) =>
            notification.id === notificationId ? { ...notification, is_read: false } : notification
        );
    snapshot.pageEntries.forEach(([queryKey]) => {
        queryClient.setQueryData<NotificationPages | undefined>(queryKey, (pages) =>
            mapPages(pages, (page) => mapPageItems(page, markAsUnread))
        );
    });
    queryClient.setQueriesData<NotificationsPage>(
        { queryKey: NOTIFICATIONS_DROPDOWN_KEY },
        (page) => mapPageItems(page, markAsUnread)
    );
    if (isNotificationReadInSnapshot(snapshot, notificationId)) {
        incrementUnreadCount(queryClient);
    }
};

export const applyDeleteOneToCaches = (
    queryClient: QueryClient,
    snapshot: NotificationCachesSnapshot,
    notificationId: number
) => {
    const withoutDeleted = (items: Notification[]) =>
        items.filter((notification) => notification.id !== notificationId);
    snapshot.pageEntries.forEach(([queryKey]) => {
        queryClient.setQueryData<NotificationPages | undefined>(queryKey, (pages) =>
            mapPages(pages, (page) => mapPageItems(page, withoutDeleted))
        );
    });
    queryClient.setQueriesData<NotificationsPage>(
        { queryKey: NOTIFICATIONS_DROPDOWN_KEY },
        (page) => mapPageItems(page, withoutDeleted)
    );
    if (isNotificationUnreadInSnapshot(snapshot, notificationId)) {
        decrementUnreadCount(queryClient);
    }
};

export const applyMarkAllAsReadToCaches = (
    queryClient: QueryClient,
    snapshot: NotificationCachesSnapshot
) => {
    snapshot.pageEntries.forEach(([queryKey]) => {
        queryClient.setQueryData<NotificationPages | undefined>(queryKey, (pages) =>
            mapPages(pages, (page) =>
                isUnreadFilterKey(queryKey)
                    ? closePagination(mapPageItems(page, () => []))
                    : mapPageItems(page, markItemsAsRead)
            )
        );
    });
    queryClient.setQueriesData<NotificationsPage>(
        { queryKey: NOTIFICATIONS_DROPDOWN_KEY },
        (page) => mapPageItems(page, markItemsAsRead)
    );
    queryClient.setQueriesData<UnreadCount>(
        { queryKey: NOTIFICATIONS_UNREAD_COUNT_KEY },
        (cachedCount) => (cachedCount ? { ...cachedCount, unread_count: 0 } : cachedCount)
    );
};

export const flattenUniqueNotifications = (
    pages: ReadonlyArray<NotificationsPage> | undefined
): Notification[] => {
    const notificationsById = new Map<number, Notification>();
    (pages ?? []).forEach((page) =>
        (page?.items ?? []).forEach((notification) => {
            if (!notificationsById.has(notification.id)) {
                notificationsById.set(notification.id, notification);
            }
        })
    );
    return [...notificationsById.values()];
};
