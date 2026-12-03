import { appRoutes, buildJobDetailUrl, buildOpenDownloadUrl, buildOpenFileUrl } from '@/app/routes';
import type { Notification } from '@/types/notification';

const settingsSectionByScreenId: Readonly<Record<string, string>> = {
    backup: 'backup',
    tiering: 'tiering',
    indexing: 'indexing',
    auto_shutdown: 'auto-shutdown',
    ytdlp: 'yt-dlp',
};

const plainSettingsScreenIds: ReadonlySet<string> = new Set(['trash', 'update']);

const buildSettingsSectionUrl = (sectionId: string): string => `${appRoutes.settings}#${sectionId}`;

const resolveScreenRoute = (screenId: string): string | undefined => {
    const sectionId = settingsSectionByScreenId[screenId];
    if (sectionId) return buildSettingsSectionUrl(sectionId);
    if (plainSettingsScreenIds.has(screenId)) return appRoutes.settings;
    return undefined;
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

export const resolveNotificationTargetRoute = (notification: Notification): string | undefined => {
    const { target_type: targetType, target_id: targetId } = notification;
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
        case 'email_message':
            return buildSettingsSectionUrl('email');
        case 'screen':
            return resolveScreenRoute(targetId);
        default:
            return undefined;
    }
};
