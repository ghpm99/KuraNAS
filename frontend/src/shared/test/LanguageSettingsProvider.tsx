import type { ReactNode } from 'react';
import {
    SettingsContextProvider,
    defaultSettingsConfiguration,
    type SettingsContextType,
} from '@/components/providers/settingsProvider/settingsContext';

type LanguageSettingsProviderProps = {
    languageTag: string;
    children: ReactNode;
};

export const LanguageSettingsProvider = ({
    languageTag,
    children,
}: LanguageSettingsProviderProps) => {
    const contextValue = {
        settings: {
            ...defaultSettingsConfiguration,
            language: { current: languageTag, available: [languageTag] },
        },
        hasLoadedSettings: true,
    } as unknown as SettingsContextType;
    return <SettingsContextProvider value={contextValue}>{children}</SettingsContextProvider>;
};
