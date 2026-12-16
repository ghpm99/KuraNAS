import { useEffect } from 'react';
import {
    useOptionalSettings,
    useSettings,
} from '@/components/providers/settingsProvider/settingsContext';

const fallbackLanguageTag = 'en-US';

export const toLanguageTag = (language: string | undefined): string => {
    const normalizedLanguage = language?.trim().replace(/_/g, '-');
    return normalizedLanguage || fallbackLanguageTag;
};

const readIndexLanguage = (): string | undefined => document.documentElement.lang || undefined;

export const useAppLanguageTag = (): string => {
    const settingsContext = useOptionalSettings();
    const currentLanguage = settingsContext?.settings.language?.current;
    const isSettingsPending = Boolean(settingsContext) && !settingsContext?.hasLoadedSettings;
    return toLanguageTag(currentLanguage ?? (isSettingsPending ? readIndexLanguage() : undefined));
};

export const useDocumentLanguage = () => {
    const { settings, hasLoadedSettings } = useSettings();
    const currentLanguage = settings.language?.current;

    useEffect(() => {
        if (!hasLoadedSettings) return;
        document.documentElement.lang = toLanguageTag(currentLanguage);
    }, [hasLoadedSettings, currentLanguage]);
};
