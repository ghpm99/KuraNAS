export const defaultPasswordLength = 20;
export const minPasswordLength = 8;
export const maxPasswordLength = 64;

const lowercaseLetters = 'abcdefghijklmnopqrstuvwxyz';
const uppercaseLetters = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ';
const digits = '0123456789';
const symbols = '!@#$%^&*()-_=+[]{};:,.?';

const randomIntegerBelow = (exclusiveMaximum: number): number => {
    const range = 0x100000000;
    const largestUnbiasedBound = range - (range % exclusiveMaximum);
    const randomWord = new Uint32Array(1);
    let randomValue = range;
    while (randomValue >= largestUnbiasedBound) {
        crypto.getRandomValues(randomWord);
        randomValue = randomWord[0] ?? range;
    }
    return randomValue % exclusiveMaximum;
};

const pickRandomCharacter = (alphabet: string): string =>
    alphabet.charAt(randomIntegerBelow(alphabet.length));

const shuffleCharacters = (characters: string[]): string[] => {
    const shuffled = [...characters];
    for (let position = shuffled.length - 1; position > 0; position -= 1) {
        const swapPosition = randomIntegerBelow(position + 1);
        const displaced = shuffled[position] ?? '';
        shuffled[position] = shuffled[swapPosition] ?? '';
        shuffled[swapPosition] = displaced;
    }
    return shuffled;
};

const clampLength = (length: number): number =>
    Math.min(maxPasswordLength, Math.max(minPasswordLength, Math.floor(length)));

/**
 * Gera uma senha com a fonte criptográfica do navegador (`crypto.getRandomValues`), de 8 a 64
 * caracteres, com ao menos uma letra maiúscula, uma minúscula, um dígito e (se pedido) um símbolo.
 */
export const generatePassword = (length: number, includeSymbols: boolean): string => {
    const passwordLength = clampLength(length);
    const requiredAlphabets = [uppercaseLetters, lowercaseLetters, digits];
    if (includeSymbols) requiredAlphabets.push(symbols);
    const fullAlphabet = requiredAlphabets.join('');

    const requiredCharacters = requiredAlphabets.map(pickRandomCharacter);
    const remainingCharacters = Array.from(
        { length: passwordLength - requiredCharacters.length },
        () => pickRandomCharacter(fullAlphabet)
    );
    return shuffleCharacters([...requiredCharacters, ...remainingCharacters]).join('');
};
