import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDecimalNumber } from '@/shared/utils/formatDecimalNumber';

export const useAnalyticsFormatters = () => {
    const languageTag = useAppLanguageTag();

    const formatBytes = (value: number): string => {
        if (!Number.isFinite(value) || value <= 0) return '0 B';
        const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];
        const exponent = Math.min(Math.floor(Math.log(value) / Math.log(1024)), units.length - 1);
        const size = value / 1024 ** exponent;
        return `${formatDecimalNumber(size, languageTag, size >= 100 || exponent === 0 ? 0 : 1)} ${units[exponent]}`;
    };

    const formatPercent = (value: number): string =>
        `${formatDecimalNumber(value, languageTag, 1)}%`;

    const formatDate = (value: string): string => {
        if (!value) return '-';
        const date = new Date(value);
        if (Number.isNaN(date.getTime())) return '-';
        return new Intl.DateTimeFormat(languageTag, {
            year: 'numeric',
            month: 'short',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit',
        }).format(date);
    };

    return { formatBytes, formatPercent, formatDate };
};
