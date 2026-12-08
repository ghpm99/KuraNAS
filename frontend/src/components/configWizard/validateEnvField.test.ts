import { EnvField } from '@/service/configuration';
import { validateEnvField } from './validateEnvField';

const buildField = (key: string, kind: EnvField['kind']): EnvField => ({
    key,
    group: 'general',
    kind,
    value: '',
    configured: false,
    dangerous: false,
});

const validTokenKey = btoa('a'.repeat(32));

describe('components/configWizard/validateEnvField', () => {
    it.each([
        ['LOG_MAX_SIZE_MB', 'int', '0', true, 'ERROR_ENV_POSITIVE_INTEGER'],
        ['LOG_MAX_SIZE_MB', 'int', 'abc', true, 'ERROR_ENV_POSITIVE_INTEGER'],
        ['LOG_MAX_SIZE_MB', 'int', '', true, 'ERROR_ENV_POSITIVE_INTEGER'],
        ['LOG_MAX_SIZE_MB', 'int', '', false, undefined],
        ['LOG_MAX_SIZE_MB', 'int', '50', true, undefined],
        ['ENABLE_WORKERS', 'bool', 'maybe', true, 'ERROR_ENV_BOOLEAN'],
        ['ENABLE_WORKERS', 'bool', 'true', true, undefined],
        ['DB_PORT', 'string', '', false, 'ENV_VALIDATION_REQUIRED'],
        ['DB_PORT', 'string', '0', true, 'ERROR_ENV_PORT_OUT_OF_RANGE'],
        ['DB_PORT', 'string', '65536', true, 'ERROR_ENV_PORT_OUT_OF_RANGE'],
        ['DB_PORT', 'string', '65535', true, undefined],
        ['ENTRY_POINT', 'string', '  ', true, 'ENV_VALIDATION_REQUIRED'],
        ['ENTRY_POINT', 'string', '/data', false, undefined],
        ['ALLOWED_ORIGINS', 'string', '', true, 'ERROR_ENV_ORIGINS_REQUIRED'],
        ['ALLOWED_ORIGINS', 'string', '', false, undefined],
        ['ALLOWED_ORIGINS', 'string', 'ftp://x', true, 'ERROR_ENV_ORIGINS_INVALID_SCHEME'],
        ['ALLOWED_ORIGINS', 'string', 'http://a, https://b, *', true, undefined],
        ['EMAIL_TOKEN_KEY', 'secret', 'short', true, 'ERROR_ENV_TOKEN_KEY_INVALID'],
        ['EMAIL_TOKEN_KEY', 'secret', btoa('a'.repeat(16)), true, 'ERROR_ENV_TOKEN_KEY_INVALID'],
        ['EMAIL_TOKEN_KEY', 'secret', '', true, undefined],
        ['EMAIL_TOKEN_KEY', 'secret', validTokenKey, true, undefined],
        ['DB_PASSWORD', 'secret', 'anything', true, undefined],
    ] as const)('%s (%s) with %j edited=%s yields %s', (key, kind, value, isEdited, expected) => {
        expect(validateEnvField(buildField(key, kind), value, isEdited)).toBe(expected);
    });
});
