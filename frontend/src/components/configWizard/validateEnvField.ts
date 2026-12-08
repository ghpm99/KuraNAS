import { EnvField } from '@/service/configuration';

const TOKEN_KEY_BYTE_LENGTH = 32;
const MIN_PORT = 1;
const MAX_PORT = 65535;
const REQUIRED_FIELD_KEYS = ['ENTRY_POINT', 'DB_PORT'];
const INTEGER_PATTERN = /^[+-]?\d+$/;
const BASE64_PATTERN = /^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$/;

const isPositiveInteger = (text: string): boolean =>
    INTEGER_PATTERN.test(text) && Number(text) > 0;

const isValidPort = (text: string): boolean => {
    if (!INTEGER_PATTERN.test(text)) {
        return false;
    }
    const port = Number(text);
    return port >= MIN_PORT && port <= MAX_PORT;
};

const decodedBase64Length = (text: string): number | null => {
    if (!BASE64_PATTERN.test(text)) {
        return null;
    }
    const paddingLength = text.endsWith('==') ? 2 : text.endsWith('=') ? 1 : 0;
    return (text.length / 4) * 3 - paddingLength;
};

const isValidTokenKey = (text: string): boolean =>
    decodedBase64Length(text) === TOKEN_KEY_BYTE_LENGTH;

const hasValidOriginScheme = (origin: string): boolean =>
    origin === '*' || origin.startsWith('http://') || origin.startsWith('https://');

const validateAllowedOrigins = (trimmed: string): string | undefined => {
    if (trimmed === '') {
        return 'ERROR_ENV_ORIGINS_REQUIRED';
    }
    const origins = trimmed.split(',').map((origin) => origin.trim());
    return origins.every(hasValidOriginScheme) ? undefined : 'ERROR_ENV_ORIGINS_INVALID_SCHEME';
};

const validateStringField = (
    key: string,
    trimmed: string,
    shouldCheckOptional: boolean
): string | undefined => {
    if (REQUIRED_FIELD_KEYS.includes(key) && trimmed === '') {
        return 'ENV_VALIDATION_REQUIRED';
    }
    if (key === 'DB_PORT') {
        return isValidPort(trimmed) ? undefined : 'ERROR_ENV_PORT_OUT_OF_RANGE';
    }
    if (key === 'ALLOWED_ORIGINS' && shouldCheckOptional) {
        return validateAllowedOrigins(trimmed);
    }
    return undefined;
};

export const validateEnvField = (
    field: EnvField,
    currentValue: string,
    isEdited: boolean
): string | undefined => {
    const trimmed = currentValue.trim();
    const shouldCheckOptional = isEdited || trimmed !== '';

    if (field.kind === 'secret') {
        const isTokenKeyFilled = field.key === 'EMAIL_TOKEN_KEY' && trimmed !== '';
        return isTokenKeyFilled && !isValidTokenKey(trimmed)
            ? 'ERROR_ENV_TOKEN_KEY_INVALID'
            : undefined;
    }

    if (field.kind === 'bool') {
        const isBoolean = currentValue === 'true' || currentValue === 'false';
        return shouldCheckOptional && !isBoolean ? 'ERROR_ENV_BOOLEAN' : undefined;
    }

    if (field.kind === 'int') {
        return shouldCheckOptional && !isPositiveInteger(trimmed) ? 'ERROR_ENV_POSITIVE_INTEGER' : undefined;
    }

    return validateStringField(field.key, trimmed, shouldCheckOptional);
};
