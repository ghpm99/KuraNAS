const padTwoDigits = (number: number): string => String(number).padStart(2, '0');

export const toDiaryDayKey = (date: Date): string =>
    `${date.getFullYear()}-${padTwoDigits(date.getMonth() + 1)}-${padTwoDigits(date.getDate())}`;

export const parseDiaryDayKey = (dayKey: string): Date => {
    const [year = 0, month = 1, day = 1] = dayKey.split('-').map(Number);
    return new Date(year, month - 1, day);
};

export const shiftDiaryDay = (dayKey: string, days: number): string => {
    const day = parseDiaryDayKey(dayKey);
    day.setDate(day.getDate() + days);
    return toDiaryDayKey(day);
};
