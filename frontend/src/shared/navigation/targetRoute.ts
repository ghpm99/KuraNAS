import { appRoutes, buildJobDetailUrl, buildOpenDownloadUrl, buildOpenEmailMessageUrl, buildOpenFileUrl } from '@/app/routes';
import type { NotificationTargetType } from '@/types/notification';

const settingsSectionByScreenId: Readonly<Record<string, string>> = {
    backup: 'backup',
    tiering: 'tiering',
    indexing: 'indexing',
    auto_shutdown: 'auto-shutdown',
    system_monitor: 'system-monitor',
    ytdlp: 'yt-dlp',
    trash: 'trash',
    update: 'update',
};

export const buildSettingsSectionUrl = (sectionId: string): string => `${appRoutes.settings}#${sectionId}`;

const resolveScreenRoute = (screenId: string): string | undefined => {
    const sectionId = settingsSectionByScreenId[screenId];
    return sectionId ? buildSettingsSectionUrl(sectionId) : undefined;
};

const resolveJobRoute = (jobId: string): string | undefined => {
    const numericJobId = Number(jobId);
    return Number.isInteger(numericJobId) && numericJobId > 0
        ? buildJobDetailUrl(numericJobId)
        : undefined;
};

const resolveFileRoute = (fileId: string): string | undefined =>
    /^\d+$/.test(fileId) ? buildOpenFileUrl(Number(fileId)) : undefined;

const resolveDownloadRoute = (downloadId: string): string | undefined =>
    /^\d+$/.test(downloadId) ? buildOpenDownloadUrl(Number(downloadId)) : undefined;

const resolveEmailMessageRoute = (messageId: string | null): string =>
    messageId !== null && /^[1-9][0-9]*$/.test(messageId) ? buildOpenEmailMessageUrl(Number(messageId)) : appRoutes.email;

export const resolveTargetRoute = (
    targetType: NotificationTargetType | null,
    targetId: string | null,
): string | undefined => {
    if (targetType === 'email_message') return resolveEmailMessageRoute(targetId);
    if (!targetType || !targetId) return undefined;

    switch (targetType) {
        case 'job':
            return resolveJobRoute(targetId);
        case 'file':
            return resolveFileRoute(targetId);
        case 'capture':
            return appRoutes.captures;
        case 'ingest_download':
            return resolveDownloadRoute(targetId);
        case 'takeout_import':
            return appRoutes.takeout;
        case 'email_account':
            return buildSettingsSectionUrl('email');
        case 'screen':
            return resolveScreenRoute(targetId);
        default:
            return undefined;
    }
};
