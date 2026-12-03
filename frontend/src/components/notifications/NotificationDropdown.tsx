import { Box, Button, Divider, Typography } from '@mui/material';
import { useNavigate } from 'react-router-dom';
import { appRoutes } from '@/app/routes';
import { useNotifications } from '@/components/providers/notificationProvider/notificationContext';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { Notification } from '@/types/notification';
import InProgressJobsSection from './InProgressJobsSection';
import NotificationItem from './NotificationItem';
import { resolveNotificationTargetRoute } from './notificationTargetRoute';

interface NotificationDropdownProps {
    onClose: () => void;
}

export default function NotificationDropdown({ onClose }: NotificationDropdownProps) {
    const { t } = useI18n();
    const navigate = useNavigate();
    const { notifications, unreadCount, isMarkingAllAsRead, markAsRead, markAllAsRead } = useNotifications();

    const handleViewAll = () => {
        onClose();
        navigate(appRoutes.notifications);
    };

    const handleItemClick = async (notification: Notification) => {
        const targetRoute = resolveNotificationTargetRoute(notification);
        const markingAsRead = notification.is_read ? undefined : markAsRead(notification.id);
        if (targetRoute) {
            onClose();
            navigate(targetRoute);
        }
        await markingAsRead;
    };

    return (
        <Box
            sx={{
                width: 'min(360px, calc(100vw - 32px))',
                maxHeight: 440,
                display: 'flex',
                flexDirection: 'column',
            }}
        >
            <Box
                sx={{
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    p: 2,
                    pb: 1,
                }}
            >
                <Typography variant="subtitle2" sx={{ fontWeight: 600 }}>
                    {t('NOTIFICATIONS')}
                </Typography>
                {unreadCount > 0 && (
                    <Button
                        size="small"
                        onClick={markAllAsRead}
                        disabled={isMarkingAllAsRead}
                        sx={{ textTransform: 'none', fontSize: '0.75rem' }}
                    >
                        {t('MARK_ALL_AS_READ')}
                    </Button>
                )}
            </Box>
            <Divider />
            <Box sx={{ flex: 1, overflow: 'auto', py: 0.5 }}>
                {notifications.length === 0 ? (
                    <Box sx={{ p: 3, textAlign: 'center' }}>
                        <Typography
                            variant="body2"
                            sx={{
                                color: 'text.secondary',
                            }}
                        >
                            {t('NO_NOTIFICATIONS')}
                        </Typography>
                    </Box>
                ) : (
                    notifications.map((notification) => (
                        <NotificationItem
                            key={notification.id}
                            notification={notification}
                            onClick={() => handleItemClick(notification)}
                        />
                    ))
                )}
            </Box>
            <Divider />
            <InProgressJobsSection onNavigate={onClose} />
            <Divider />
            <Box sx={{ p: 1, textAlign: 'center' }}>
                <Button
                    size="small"
                    onClick={handleViewAll}
                    sx={{ textTransform: 'none', fontSize: '0.75rem' }}
                >
                    {t('VIEW_ALL_NOTIFICATIONS')}
                </Button>
            </Box>
        </Box>
    );
}
