import { useCallback } from 'react';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatRelativeDate } from '@/shared/utils/formatRelativeDate';

/**
 * Devolve `formatRelativeDate` já vinculada ao idioma reativo do app, com identidade estável por idioma.
 */
export const useFormatRelativeDate = (): ((
    isoTimestamp: string | undefined,
    now?: Date
) => string) => {
    const languageTag = useAppLanguageTag();
    return useCallback(
        (isoTimestamp: string | undefined, now?: Date) =>
            formatRelativeDate(isoTimestamp, languageTag, now),
        [languageTag]
    );
};
