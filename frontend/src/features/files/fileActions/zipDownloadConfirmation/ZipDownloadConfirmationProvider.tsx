import { useCallback, useRef, useState, type ReactNode } from 'react';
import ConfirmDialog from '@/components/confirmDialog/ConfirmDialog';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { FilesZipDownloadSummary } from '@/service/files';
import { useFormatSize } from '@/shared/hooks/useFormatSize';
import {
    ZipDownloadConfirmationContext,
    type ConfirmLargeZip,
} from './zipDownloadConfirmationContext';

type ZipDownloadConfirmationProviderProps = {
    children: ReactNode;
};

/** Hosts the shared "download as zip?" dialog used by every download entry point. */
const ZipDownloadConfirmationProvider = ({ children }: ZipDownloadConfirmationProviderProps) => {
    const { t } = useI18n();
    const formatSize = useFormatSize();
    const [dialogSummary, setDialogSummary] = useState<FilesZipDownloadSummary | null>(null);
    const [isDialogOpen, setIsDialogOpen] = useState(false);
    const resolvePendingRef = useRef<((isConfirmed: boolean) => void) | null>(null);

    const confirmLargeZip = useCallback<ConfirmLargeZip>(
        (summary) =>
            new Promise<boolean>((resolve) => {
                resolvePendingRef.current?.(false);
                resolvePendingRef.current = resolve;
                setDialogSummary(summary);
                setIsDialogOpen(true);
            }),
        []
    );

    const settle = (isConfirmed: boolean) => {
        resolvePendingRef.current?.(isConfirmed);
        resolvePendingRef.current = null;
        setIsDialogOpen(false);
    };

    return (
        <ZipDownloadConfirmationContext.Provider value={confirmLargeZip}>
            {children}
            <ConfirmDialog
                isOpen={isDialogOpen}
                title={t('FILES_ZIP_CONFIRM_TITLE')}
                message={t('FILES_ZIP_CONFIRM_MESSAGE', {
                    count: String(dialogSummary?.fileCount ?? 0),
                    size: formatSize(dialogSummary?.totalSizeBytes ?? 0),
                })}
                confirmLabel={t('FILES_ZIP_CONFIRM_ACTION')}
                onCancel={() => settle(false)}
                onConfirm={() => settle(true)}
            />
        </ZipDownloadConfirmationContext.Provider>
    );
};

export default ZipDownloadConfirmationProvider;
