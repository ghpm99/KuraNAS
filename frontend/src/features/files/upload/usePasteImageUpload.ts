import { useEffect } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { pastedImageEntries } from './pastedImageEntries';
import type { UploadEntry } from './uploadQueueTypes';

const isEditableTarget = (target: EventTarget | null): boolean => {
    if (!(target instanceof HTMLElement)) return false;
    return (
        ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName) ||
        target.isContentEditable ||
        target.closest('[contenteditable]:not([contenteditable="false"])') !== null
    );
};

/**
 * Sends images pasted from the clipboard through `uploadEntries` while mounted.
 * Pastes into editable fields, or without images, are left untouched.
 */
const usePasteImageUpload = (uploadEntries: (entries: UploadEntry[]) => Promise<void> | void) => {
    const { t } = useI18n();

    useEffect(() => {
        const handlePaste = (event: ClipboardEvent) => {
            if (isEditableTarget(event.target)) return;
            const entries = pastedImageEntries(event.clipboardData, t, new Date());
            if (entries.length === 0) return;
            event.preventDefault();
            void uploadEntries(entries);
        };
        document.addEventListener('paste', handlePaste);
        return () => document.removeEventListener('paste', handlePaste);
    }, [t, uploadEntries]);
};

export default usePasteImageUpload;
