import { findMatchingSettingsSectionIds, normalizeSearchText } from './settingsSearch';

const translations: Record<string, string> = {
    SETTINGS_SECTION_LANGUAGE: 'Idioma',
    SETTINGS_SECTION_LANGUAGE_DESCRIPTION: 'Língua da interface',
    SETTINGS_SEARCH_KEYWORDS_LANGUAGE: 'tradução, locale',
    SETTINGS_WEBDAV_TITLE: 'WebDAV',
    SETTINGS_WEBDAV_DESCRIPTION: 'Acesso pela rede',
};

const translate = (key: string) => translations[key] ?? '';

describe('settingsSearch', () => {
    it('removes accents and case', () => {
        expect(normalizeSearchText('  LÍNGUA Tradução ')).toBe('lingua traducao');
    });

    it('matches the translated label ignoring case', () => {
        expect(findMatchingSettingsSectionIds('IDIOMA', translate)).toEqual(new Set(['language']));
    });

    it('matches the translated description ignoring accents', () => {
        expect(findMatchingSettingsSectionIds('lingua', translate)).toEqual(new Set(['language']));
        expect(findMatchingSettingsSectionIds('ACESSO', translate)).toEqual(new Set(['webdav']));
    });

    it('matches the translated keywords', () => {
        expect(findMatchingSettingsSectionIds('traducao', translate)).toEqual(
            new Set(['language'])
        );
    });

    it('requires every typed term to match', () => {
        expect(findMatchingSettingsSectionIds('idioma rede', translate).size).toBe(0);
        expect(findMatchingSettingsSectionIds('acesso rede', translate)).toEqual(
            new Set(['webdav'])
        );
    });

    it('matches every section for an empty query', () => {
        expect(findMatchingSettingsSectionIds('   ', translate).size).toBeGreaterThan(10);
    });
});
