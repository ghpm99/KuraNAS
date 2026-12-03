export const NOTIFICATION_TYPE_FILTER_VALUES = ['info', 'success', 'warning', 'error'] as const;

export type NotificationsFilter =
    'all' | 'unread' | (typeof NOTIFICATION_TYPE_FILTER_VALUES)[number];

const TYPE_PARAM = 'type';
const IS_READ_PARAM = 'is_read';

const isKnownType = (
    rawType: string | null
): rawType is Exclude<NotificationsFilter, 'all' | 'unread'> =>
    rawType !== null && (NOTIFICATION_TYPE_FILTER_VALUES as readonly string[]).includes(rawType);

export const parseNotificationsFilter = (searchParams: URLSearchParams): NotificationsFilter => {
    const rawType = searchParams.get(TYPE_PARAM);
    if (isKnownType(rawType)) return rawType;
    if (searchParams.get(IS_READ_PARAM) === 'false') return 'unread';
    return 'all';
};

export const writeNotificationsFilter = (
    currentParams: URLSearchParams,
    filter: NotificationsFilter
): URLSearchParams => {
    const nextParams = new URLSearchParams(currentParams);
    nextParams.delete(TYPE_PARAM);
    nextParams.delete(IS_READ_PARAM);
    if (filter === 'unread') nextParams.set(IS_READ_PARAM, 'false');
    else if (filter !== 'all') nextParams.set(TYPE_PARAM, filter);
    return nextParams;
};

export const buildNotificationsFilterParams = (filter: NotificationsFilter) => {
    if (filter === 'all') return {};
    if (filter === 'unread') return { is_read: false };
    return { type: filter };
};
