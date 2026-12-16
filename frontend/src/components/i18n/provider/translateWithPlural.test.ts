import ptBrCatalog from '../../../../../backend/translations/pt-BR.json';
import enUsCatalog from '../../../../../backend/translations/en-US.json';
import { translateWithPlural } from './translateWithPlural';

const ptBr = (key: string, count: number | string) =>
    translateWithPlural(ptBrCatalog, 'pt-BR', key, { count: String(count) });
const enUs = (key: string, count: number | string) =>
    translateWithPlural(enUsCatalog, 'en-US', key, { count: String(count) });

describe('translateWithPlural', () => {
    it('uses the _ONE and _OTHER variants in pt-BR', () => {
        expect(ptBr('IMAGES_FOLDERS_SUMMARY', 0)).toBe('0 pastas');
        expect(ptBr('IMAGES_FOLDERS_SUMMARY', 1)).toBe('1 pasta');
        expect(ptBr('IMAGES_FOLDERS_SUMMARY', 2)).toBe('2 pastas');
    });

    it('uses the _ONE and _OTHER variants in en-US', () => {
        expect(enUs('IMAGES_FOLDERS_SUMMARY', 0)).toBe('0 folders');
        expect(enUs('IMAGES_FOLDERS_SUMMARY', 1)).toBe('1 folder');
        expect(enUs('IMAGES_FOLDERS_SUMMARY', 5)).toBe('5 folders');
    });

    it('accepts a count given as a numeric string', () => {
        expect(ptBr('IMAGES_PHOTOS_COUNT', '1')).toBe('1 foto');
    });

    it('falls back to the base key when the plural variant is missing', () => {
        const catalog = { ITEMS: '{{count}} coisas' };
        expect(translateWithPlural(catalog, 'pt-BR', 'ITEMS', { count: '1' })).toBe('1 coisas');
    });

    it('falls back to the base key when count is not numeric', () => {
        const catalog = { ITEMS: '{{count}} coisas', ITEMS_ONE: '{{count}} coisa' };
        expect(translateWithPlural(catalog, 'pt-BR', 'ITEMS', { count: 'muitas' })).toBe('muitas coisas');
    });

    it('does not apply plural variants when count is absent', () => {
        const catalog = { GREETING: 'Ola {{name}}', GREETING_ONE: 'um' };
        expect(translateWithPlural(catalog, 'pt-BR', 'GREETING', { name: 'Ana' })).toBe('Ola Ana');
    });

    it('returns the key when it is missing', () => {
        expect(translateWithPlural({}, 'pt-BR', 'MISSING', { count: '1' })).toBe('MISSING');
    });

    it('replaces every occurrence of a placeholder', () => {
        const catalog = { TWICE: '{{name}} e {{name}}' };
        expect(translateWithPlural(catalog, 'en-US', 'TWICE', { name: 'A' })).toBe('A e A');
    });

    it('keeps the music playlist preview singular and plural', () => {
        expect(ptBr('MUSIC_PLAYLIST_RULE_PREVIEW_COUNT', 1)).toBe('1 faixa na playlist');
        expect(enUs('MUSIC_PLAYLIST_RULE_PREVIEW_COUNT', 3)).toBe('3 tracks in the playlist');
    });
});
