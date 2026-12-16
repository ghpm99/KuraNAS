import { formatDecimalNumber } from '@/shared/utils/formatDecimalNumber';

const sizeFractionDigits = 2;

/**
 * Formata bytes na maior unidade cabível, com separador decimal do idioma informado.
 */
export const formatSize = (size: number, languageTag: string): string => {
    if (size < 1024) return `${size} B`;
    const units = ['KB', 'MB', 'GB', 'TB'];
    let unitIndex = -1;
    let formattedSize = size;

    do {
        formattedSize /= 1024;
        unitIndex++;
    } while (formattedSize >= 1024 && unitIndex < units.length - 1);

    return `${formatDecimalNumber(formattedSize, languageTag, sizeFractionDigits)} ${units[unitIndex]}`;
};
