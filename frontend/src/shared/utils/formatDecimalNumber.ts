/**
 * Formata um número com casas decimais fixas segundo o idioma informado (`00/RN-44`).
 */
export const formatDecimalNumber = (
    numericValue: number,
    languageTag: string,
    fractionDigits: number
): string =>
    new Intl.NumberFormat(languageTag, {
        minimumFractionDigits: fractionDigits,
        maximumFractionDigits: fractionDigits,
    }).format(numericValue);
