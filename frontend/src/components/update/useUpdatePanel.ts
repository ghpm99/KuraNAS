import { useState } from 'react';
import { useMutation, useQuery } from '@tanstack/react-query';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDecimalNumber } from '@/shared/utils/formatDecimalNumber';
import useI18n from '@/components/i18n/provider/i18nContext';
import { settingsStaleTimeMs } from '@/components/providers/queryFreshness';
import { applyUpdate, getUpdateStatus } from '@/service/update';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { UpdateStatus } from '@/types/update';

type UpdateDetail = {
    label: string;
    value: string;
};

const FILE_SIZE_UNITS = ['B', 'KB', 'MB', 'GB'];

const formatFileSize = (bytes: number, languageTag: string): string => {
    if (!bytes || bytes <= 0) return '-';
    const unitIndex = Math.min(
        Math.floor(Math.log(bytes) / Math.log(1024)),
        FILE_SIZE_UNITS.length - 1
    );
    return `${formatDecimalNumber(bytes / Math.pow(1024, unitIndex), languageTag, 1)} ${FILE_SIZE_UNITS[unitIndex]}`;
};

export const useUpdatePanel = () => {
    const { t } = useI18n();
    const languageTag = useAppLanguageTag();
    const [isConfirmOpen, setIsConfirmOpen] = useState(false);

    const {
        data: updateStatus,
        isLoading: isCheckingUpdate,
        isError: isCheckFailed,
        error: checkError,
        refetch: refetchStatus,
    } = useQuery<UpdateStatus>({
        queryKey: ['updateStatus'],
        queryFn: getUpdateStatus,
        staleTime: settingsStaleTimeMs,
        refetchOnWindowFocus: false,
    });

    const {
        mutate: applyUpdateNow,
        isPending: isApplyingUpdate,
        isError: hasApplyFailed,
        error: applyError,
        data: applyResponse,
        isSuccess: hasApplySucceeded,
    } = useMutation({ mutationFn: applyUpdate });

    const updateDetails: UpdateDetail[] = updateStatus
        ? [
              { label: t('ABOUT_UPDATE_CURRENT'), value: updateStatus.current_version || '-' },
              { label: t('ABOUT_UPDATE_LATEST'), value: updateStatus.latest_version || '-' },
              { label: t('ABOUT_UPDATE_RELEASED'), value: updateStatus.release_date || '-' },
              { label: t('ABOUT_UPDATE_ASSET'), value: updateStatus.asset_name || '-' },
              {
                  label: t('ABOUT_UPDATE_SIZE'),
                  value: formatFileSize(updateStatus.asset_size, languageTag),
              },
          ]
        : [];

    const openConfirmation = () => setIsConfirmOpen(true);
    const closeConfirmation = () => setIsConfirmOpen(false);
    const confirmUpdate = () => {
        setIsConfirmOpen(false);
        applyUpdateNow();
    };

    return {
        t,
        updateStatus,
        updateDetails,
        isCheckingUpdate,
        isCheckFailed,
        checkErrorMessage: extractBackendErrorMessage(checkError) ?? t('ERROR_UPDATE_STATUS'),
        retryStatusCheck: () => void refetchStatus(),
        isConfirmOpen,
        openConfirmation,
        closeConfirmation,
        confirmUpdate,
        isApplyingUpdate,
        hasApplyFailed,
        applyErrorMessage: extractBackendErrorMessage(applyError) ?? t('ERROR_UPDATE_APPLY'),
        hasApplySucceeded,
        applySuccessMessage: applyResponse?.message ?? t('UPDATE_APPLIED'),
        isRestartRequired: applyResponse?.restart_required === true,
    };
};
