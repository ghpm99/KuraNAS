const pad = (part: number, length = 2): string => String(part).padStart(length, '0');

export const toLocalDateTimeInputValue = (isoTimestamp: string | null | undefined): string => {
    if (!isoTimestamp) return '';
    const instant = new Date(isoTimestamp);
    if (Number.isNaN(instant.getTime())) return '';
    const date = `${pad(instant.getFullYear(), 4)}-${pad(instant.getMonth() + 1)}-${pad(instant.getDate())}`;
    const time = `${pad(instant.getHours())}:${pad(instant.getMinutes())}`;
    return `${date}T${time}`;
};

export const fromLocalDateTimeInputValue = (inputValue: string): string | undefined => {
    if (!inputValue) return undefined;
    const instant = new Date(inputValue);
    if (Number.isNaN(instant.getTime())) return undefined;
    return instant.toISOString();
};

export const resolveEditedInstant = (
    inputValue: string,
    originalIsoTimestamp: string | null | undefined
): string | undefined => {
    const isUntouched =
        Boolean(originalIsoTimestamp) &&
        inputValue === toLocalDateTimeInputValue(originalIsoTimestamp);
    return isUntouched ? (originalIsoTimestamp as string) : fromLocalDateTimeInputValue(inputValue);
};
