import type { DownloadItem } from '@/types/downloads';
import {
    isAndroidDevice,
    isRecommendedForAndroidDevice,
    orderForDevice,
} from './downloadDeviceRecommendation';

const extension = { id: 'browser-extension', platform: 'browser' } as DownloadItem;
const legacyAndroidApp = { id: 'android-legacy', platform: 'android' } as DownloadItem;
const androidApp = { id: 'android', platform: 'android' } as DownloadItem;

describe('downloadDeviceRecommendation', () => {
    it('detects Android phones by the user agent', () => {
        expect(
            isAndroidDevice('Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 Mobile')
        ).toBe(true);
        expect(isAndroidDevice('Mozilla/5.0 (Windows NT 10.0; Win64; x64)')).toBe(false);
    });

    it('recommends only the current Android app, not the legacy one', () => {
        expect(isRecommendedForAndroidDevice(androidApp)).toBe(true);
        expect(isRecommendedForAndroidDevice(legacyAndroidApp)).toBe(false);
        expect(isRecommendedForAndroidDevice(extension)).toBe(false);
    });

    it('puts the Android app first only on Android devices', () => {
        const serverOrder = [extension, legacyAndroidApp, androidApp];

        expect(orderForDevice(serverOrder, true)).toEqual([androidApp, extension, legacyAndroidApp]);
        expect(orderForDevice(serverOrder, false)).toEqual(serverOrder);
    });
});
