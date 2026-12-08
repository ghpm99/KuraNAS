import { settingsSections, type SettingsSectionDefinition } from './settingsSections';

type Translate = (key: string) => string;

export const normalizeSearchText = (text: string) =>
    text
        .normalize('NFD')
        .replace(/[̀-ͯ]/g, '')
        .toLowerCase()
        .trim();

const buildSearchableText = (
    section: SettingsSectionDefinition,
    translate: Translate
) =>
    normalizeSearchText(
        [
            translate(section.labelKey),
            translate(section.descriptionKey),
            section.searchKeywordsKey ? translate(section.searchKeywordsKey) : '',
        ].join(' ')
    );

export const findMatchingSettingsSectionIds = (
    query: string,
    translate: Translate
): ReadonlySet<string> => {
    const queryTerms = normalizeSearchText(query).split(/\s+/).filter(Boolean);
    const matchingSections = settingsSections.filter((section) => {
        const searchableText = buildSearchableText(section, translate);
        return queryTerms.every((term) => searchableText.includes(term));
    });
    return new Set(matchingSections.map((section) => section.id));
};
