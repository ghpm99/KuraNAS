import useI18n from '@/components/i18n/provider/i18nContext';
import { buildDownloadHref, getDownloads } from '@/service/downloads';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { useFormatSize } from '@/shared/hooks/useFormatSize';
import type { DownloadItem } from '@/types/downloads';
import { useQuery } from '@tanstack/react-query';
import {
    isAndroidDevice,
    isRecommendedForAndroidDevice,
    orderForDevice,
} from './downloadDeviceRecommendation';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

const COPY_FEEDBACK_TIMEOUT_MS = 2000;

export const useDownloadsScreen = () => {
    const { t } = useI18n();
    const formatSize = useFormatSize();
    const [copiedChecksumItemId, setCopiedChecksumItemId] = useState<string | null>(null);
    const copyFeedbackTimeoutRef = useRef<number | null>(null);

    const { data, isLoading, isError, error, refetch } = useQuery<DownloadItem[]>({
        queryKey: ['downloads'],
        queryFn: getDownloads,
        refetchOnWindowFocus: false,
    });

    const isOnAndroidDevice = useMemo(
        () => typeof navigator !== 'undefined' && isAndroidDevice(navigator.userAgent ?? ''),
        []
    );
    const items = useMemo(
        () => orderForDevice(data ?? [], isOnAndroidDevice),
        [data, isOnAndroidDevice]
    );
    const isRecommendedForDevice = useCallback(
        (item: DownloadItem) => isOnAndroidDevice && isRecommendedForAndroidDevice(item),
        [isOnAndroidDevice]
    );
    const errorMessage = isError ? (extractBackendErrorMessage(error) ?? t('DOWNLOADS_ERROR')) : '';

    useEffect(
        () => () => {
            if (copyFeedbackTimeoutRef.current !== null) {
                window.clearTimeout(copyFeedbackTimeoutRef.current);
            }
        },
        []
    );

    const copyChecksum = useCallback(async (item: DownloadItem) => {
        try {
            await navigator.clipboard.writeText(item.sha256);
        } catch {
            setCopiedChecksumItemId(null);
            return;
        }
        setCopiedChecksumItemId(item.id);
        if (copyFeedbackTimeoutRef.current !== null) {
            window.clearTimeout(copyFeedbackTimeoutRef.current);
        }
        copyFeedbackTimeoutRef.current = window.setTimeout(() => {
            setCopiedChecksumItemId(null);
            copyFeedbackTimeoutRef.current = null;
        }, COPY_FEEDBACK_TIMEOUT_MS);
    }, []);

    return {
        t,
        items,
        isLoading,
        isError,
        errorMessage,
        retry: () => void refetch(),
        isEmpty: !isLoading && !isError && items.length === 0,
        copiedChecksumItemId,
        copyChecksum,
        isRecommendedForDevice,
        formatSize,
        buildDownloadHref,
    };
};
