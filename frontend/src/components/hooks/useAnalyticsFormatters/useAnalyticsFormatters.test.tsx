import type { ReactNode } from 'react';
import { renderHook } from '@testing-library/react';
import {
    SettingsContextProvider,
    defaultSettingsConfiguration,
    type SettingsContextType,
} from '@/components/providers/settingsProvider/settingsContext';
import { useAnalyticsFormatters } from './useAnalyticsFormatters';

const buildWrapper = (languageTag: string) => {
    const contextValue = {
        settings: {
            ...defaultSettingsConfiguration,
            language: { current: languageTag, available: ['pt-BR', 'en-US'] },
        },
        hasLoadedSettings: true,
    } as unknown as SettingsContextType;
    const Wrapper = ({ children }: { children: ReactNode }) => (
        <SettingsContextProvider value={contextValue}>{children}</SettingsContextProvider>
    );
    return Wrapper;
};

describe('useAnalyticsFormatters', () => {
    it('uses the decimal separator of pt-BR', () => {
        const { result } = renderHook(() => useAnalyticsFormatters(), {
            wrapper: buildWrapper('pt-BR'),
        });

        expect(result.current.formatBytes(1536)).toBe('1,5 KB');
        expect(result.current.formatPercent(12.34)).toBe('12,3%');
    });

    it('keeps the dotted output in en-US', () => {
        const { result } = renderHook(() => useAnalyticsFormatters(), {
            wrapper: buildWrapper('en-US'),
        });

        expect(result.current.formatBytes(1536)).toBe('1.5 KB');
        expect(result.current.formatPercent(12.34)).toBe('12.3%');
    });
});
