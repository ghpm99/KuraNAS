import type { DownloadItem } from '@/types/downloads';

const ANDROID_PLATFORM = 'android';
const LEGACY_ANDROID_ID = 'android-legacy';

export const isAndroidDevice = (userAgent: string): boolean => /android/i.test(userAgent);

export const isRecommendedForAndroidDevice = (item: DownloadItem): boolean =>
    item.platform === ANDROID_PLATFORM && item.id !== LEGACY_ANDROID_ID;

export const orderForDevice = (items: DownloadItem[], isOnAndroidDevice: boolean): DownloadItem[] => {
    if (!isOnAndroidDevice) {
        return items;
    }
    const recommendedItems = items.filter(isRecommendedForAndroidDevice);
    const otherItems = items.filter((item) => !isRecommendedForAndroidDevice(item));
    return [...recommendedItems, ...otherItems];
};
