export const isWholeNumberInRange = (candidate: number, min: number, max: number): boolean =>
    Number.isInteger(candidate) && candidate >= min && candidate <= max;

export const numberFromInput = (inputText: string): number =>
    inputText === '' ? Number.NaN : Number(inputText);

export const inputTextFromNumber = (candidate: number): string =>
    Number.isNaN(candidate) ? '' : String(candidate);
