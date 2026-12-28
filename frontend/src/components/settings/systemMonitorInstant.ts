export const formatIncidentInstant = (isoTimestamp: string, languageTag?: string): string =>
    new Intl.DateTimeFormat(languageTag, { dateStyle: 'short', timeStyle: 'medium' }).format(
        new Date(isoTimestamp)
    );
