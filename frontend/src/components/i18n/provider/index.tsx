import { useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import { getTranslations } from '@/service/configuration';
import { I18nContextProvider, I18nContextType } from './i18nContext';
import { resolveBrowserLanguageTag, translateWithPlural, TranslationOptions } from './translateWithPlural';
import { fallbackCatalog } from './fallbackCatalog';
import { getTranslationRetryDelay, translationRetryCount } from './translationRetry';
import TranslationsLoadingGate from './TranslationsLoadingGate';
import { translationsStaleTimeMs } from '@/components/providers/queryFreshness';

const I18nProvider = ({ children }: { children: React.ReactNode }) => {
    const { data, isPending, failureCount } = useQuery({
        queryKey: ['configuration'],
        queryFn: getTranslations,
        staleTime: translationsStaleTimeMs,
        refetchOnWindowFocus: false,
        retry: translationRetryCount,
        retryDelay: getTranslationRetryDelay,
    });

    const isWaitingFirstResponse = Boolean(isPending) && !failureCount;

    const catalog = useMemo(() => ({ ...fallbackCatalog, ...data }), [data]);

    const t = (key: string, options?: TranslationOptions): string =>
        translateWithPlural(catalog, resolveBrowserLanguageTag(), key, options);

    const contextValue: I18nContextType = {
        t,
    };
    if (isWaitingFirstResponse) return <TranslationsLoadingGate />;

    return <I18nContextProvider value={contextValue}>{children}</I18nContextProvider>;
};

export default I18nProvider;
