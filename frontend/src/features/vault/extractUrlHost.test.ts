import { extractUrlHost } from './extractUrlHost';

describe('extractUrlHost', () => {
    it('returns an empty host when there is no address', () => {
        expect(extractUrlHost(undefined)).toBe('');
        expect(extractUrlHost('  ')).toBe('');
    });

    it('extracts the host without scheme, path and www', () => {
        expect(extractUrlHost('https://www.exemplo.com.br/entrar?x=1')).toBe('exemplo.com.br');
    });

    it('accepts an address typed without scheme', () => {
        expect(extractUrlHost('banco.example.com/conta')).toBe('banco.example.com');
    });
});
