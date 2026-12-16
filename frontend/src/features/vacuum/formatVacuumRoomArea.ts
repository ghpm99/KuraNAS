import { formatDecimalNumber } from '@/shared/utils/formatDecimalNumber';

const areaFractionDigits = 1;

export const formatVacuumRoomArea = (area: number | undefined, languageTag: string): string => {
    const safeArea = typeof area === 'number' && Number.isFinite(area) ? Math.max(0, area) : 0;
    return formatDecimalNumber(safeArea, languageTag, areaFractionDigits);
};
