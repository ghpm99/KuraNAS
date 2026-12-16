import {
    defaultPasswordLength,
    generatePassword,
    maxPasswordLength,
    minPasswordLength,
} from './generatePassword';

const symbolPattern = /[^A-Za-z0-9]/;

describe('generatePassword', () => {
    it('defaults to 20 characters with every character class', () => {
        const password = generatePassword(defaultPasswordLength, true);

        expect(password).toHaveLength(20);
        expect(password).toMatch(/[a-z]/);
        expect(password).toMatch(/[A-Z]/);
        expect(password).toMatch(/[0-9]/);
        expect(password).toMatch(symbolPattern);
    });

    it('leaves symbols out when asked', () => {
        for (let attempt = 0; attempt < 30; attempt += 1) {
            expect(generatePassword(30, false)).not.toMatch(symbolPattern);
        }
    });

    it('keeps the length between 8 and 64', () => {
        expect(generatePassword(3, true)).toHaveLength(minPasswordLength);
        expect(generatePassword(500, true)).toHaveLength(maxPasswordLength);
    });

    it('draws from the browser cryptographic source', () => {
        const randomSpy = jest.spyOn(crypto, 'getRandomValues');

        generatePassword(16, true);

        expect(randomSpy).toHaveBeenCalled();
        randomSpy.mockRestore();
    });

    it('produces a different password on each call', () => {
        expect(generatePassword(32, true)).not.toBe(generatePassword(32, true));
    });
});
