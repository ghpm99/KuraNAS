import { useCallback } from 'react';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatSize } from '@/shared/utils/formatSize';

/**
 * Devolve `formatSize` já vinculada ao idioma reativo do app, com identidade estável por idioma.
 */
export const useFormatSize = (): ((size: number) => string) => {
    const languageTag = useAppLanguageTag();
    return useCallback((size: number) => formatSize(size, languageTag), [languageTag]);
};
