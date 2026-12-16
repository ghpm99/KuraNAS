import { render } from '@testing-library/react';
import {
    SettingsContextProvider,
    defaultSettingsConfiguration,
    type SettingsContextType,
} from '@/components/providers/settingsProvider/settingsContext';
import type { SettingsConfiguration } from '@/service/configuration';
import DocumentLanguageSync from './DocumentLanguageSync';
import { toLanguageTag, useAppLanguageTag } from './documentLanguage';

const renderWithSettings = (settings: Partial<SettingsConfiguration>, hasLoadedSettings = true) => {
    const contextValue: SettingsContextType = {
        settings: { ...defaultSettingsConfiguration, ...settings } as SettingsConfiguration,
        isLoading: false,
        isSaving: false,
        hasError: false,
        loadError: null,
        hasLoadedSettings,
        refresh: jest.fn(),
        saveSettings: jest.fn(),
    };
    return render(
        <SettingsContextProvider value={contextValue}>
            <DocumentLanguageSync />
        </SettingsContextProvider>
    );
};

describe('DocumentLanguageSync', () => {
    it('falls back to en-US when the settings carry no language group', () => {
        renderWithSettings({ language: undefined });

        expect(document.documentElement.lang).toBe('en-US');
    });

    it('follows the active language from the settings', () => {
        renderWithSettings({ language: { current: 'pt-BR', available: ['pt-BR', 'en-US'] } });

        expect(document.documentElement.lang).toBe('pt-BR');
    });

    it('keeps the language from index.html while the settings are still pending', () => {
        document.documentElement.lang = 'pt-BR';

        renderWithSettings({ language: undefined }, false);

        expect(document.documentElement.lang).toBe('pt-BR');
    });

    it('normalizes underscores into BCP-47 tags', () => {
        expect(toLanguageTag('pt_BR')).toBe('pt-BR');
        expect(toLanguageTag('  ')).toBe('en-US');
        expect(toLanguageTag(undefined)).toBe('en-US');
    });
});

describe('useAppLanguageTag', () => {
    const LanguageTagProbe = () => <span>{useAppLanguageTag()}</span>;

    it('uses the index.html language while the settings are pending', () => {
        document.documentElement.lang = 'pt-BR';
        const contextValue = {
            settings: { ...defaultSettingsConfiguration, language: undefined },
            hasLoadedSettings: false,
        } as unknown as SettingsContextType;

        const { container } = render(
            <SettingsContextProvider value={contextValue}>
                <LanguageTagProbe />
            </SettingsContextProvider>
        );

        expect(container.textContent).toBe('pt-BR');
    });

    it('falls back to en-US outside a settings provider', () => {
        const { container } = render(<LanguageTagProbe />);

        expect(container.textContent).toBe('en-US');
    });
});
