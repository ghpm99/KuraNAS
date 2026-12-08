import type { DownloadItem } from '@/types/downloads';

const LEGACY_ANDROID_ID = 'android-legacy';

const INSTALL_STEP_KEYS_BY_KIND: Record<string, string[]> = {
    android: [
        'DOWNLOADS_INSTALL_ANDROID_STEP_1',
        'DOWNLOADS_INSTALL_ANDROID_STEP_2',
        'DOWNLOADS_INSTALL_ANDROID_STEP_3',
    ],
    'android-legacy': [
        'DOWNLOADS_INSTALL_ANDROID_LEGACY_STEP_1',
        'DOWNLOADS_INSTALL_ANDROID_LEGACY_STEP_2',
        'DOWNLOADS_INSTALL_ANDROID_LEGACY_STEP_3',
    ],
    browser: [
        'DOWNLOADS_INSTALL_BROWSER_STEP_1',
        'DOWNLOADS_INSTALL_BROWSER_STEP_2',
        'DOWNLOADS_INSTALL_BROWSER_STEP_3',
        'DOWNLOADS_INSTALL_BROWSER_STEP_4',
    ],
};

const PLATFORM_LABEL_KEYS: Record<string, string> = {
    android: 'DOWNLOADS_PLATFORM_ANDROID',
    browser: 'DOWNLOADS_PLATFORM_BROWSER',
};

const resolveInstallKind = (item: DownloadItem): string =>
    item.id === LEGACY_ANDROID_ID ? LEGACY_ANDROID_ID : item.platform;

export const getInstallStepKeys = (item: DownloadItem): string[] =>
    INSTALL_STEP_KEYS_BY_KIND[resolveInstallKind(item)] ?? [];

export const getPlatformLabelKey = (platform: string): string | undefined =>
    PLATFORM_LABEL_KEYS[platform];
