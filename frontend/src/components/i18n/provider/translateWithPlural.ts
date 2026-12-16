export type TranslationOptions = Record<string, string>;

const countOptionName = 'count';

const parseCount = (options?: TranslationOptions): number | null => {
    const rawCount = options?.[countOptionName];
    if (rawCount === undefined || rawCount.trim() === '') return null;
    const parsedCount = Number(rawCount);
    return Number.isFinite(parsedCount) ? parsedCount : null;
};

const pluralSuffixFor = (count: number, languageTag: string): string => {
    if (count === 0) return '_OTHER';
    return new Intl.PluralRules(languageTag).select(count) === 'one' ? '_ONE' : '_OTHER';
};

const readDocumentLanguageTag = (): string =>
    (typeof document !== 'undefined' && document.documentElement.lang) || '';

const readBrowserLanguageTag = (): string =>
    (typeof navigator !== 'undefined' && navigator.language) || '';

/**
 * Language tag for plural rules: the document `lang`, which the app sets from its language
 * setting, falling back to the browser language and then to en-US.
 */
export const resolvePluralLanguageTag = (): string =>
    readDocumentLanguageTag() || readBrowserLanguageTag() || 'en-US';

const interpolate = (template: string, options?: TranslationOptions): string =>
    Object.entries(options ?? {}).reduce(
        (translated, [placeholder, replacement]) =>
            translated.split(`{{${placeholder}}}`).join(replacement),
        template
    );

/**
 * Resolves `key` in `catalog` and interpolates `{{var}}` placeholders. When `options.count`
 * is numeric, prefers `KEY_ONE` / `KEY_OTHER` (chosen by Intl.PluralRules for `languageTag`)
 * (zero always uses `_OTHER`) and falls back to `KEY`. Returns the key itself when nothing is found.
 */
export const translateWithPlural = (
    catalog: Record<string, string>,
    languageTag: string,
    key: string,
    options?: TranslationOptions
): string => {
    const count = parseCount(options);
    const pluralKey = count === null ? undefined : `${key}${pluralSuffixFor(count, languageTag)}`;
    const template = (pluralKey && catalog[pluralKey]) || catalog[key];
    if (!template) return key;
    return interpolate(template, options);
};
