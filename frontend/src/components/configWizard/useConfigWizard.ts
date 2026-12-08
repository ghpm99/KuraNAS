import useI18n from '@/components/i18n/provider/i18nContext';
import {
    EnvConfig,
    EnvField,
    EnvTestResult,
    getEnvConfig,
    testEnvDatabase,
    testEnvPath,
    updateEnvConfig,
} from '@/service/configuration';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import { useMemo, useState } from 'react';
import { classifyEnvLoadFailure } from './classifyEnvLoadFailure';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { validateEnvField } from './validateEnvField';

export const ENV_STEP_GROUPS = ['general', 'database', 'access', 'email', 'ai', 'workers'] as const;

const STEP_TITLE_KEYS: Record<string, string> = {
    general: 'ENV_STEP_GENERAL',
    database: 'ENV_STEP_DATABASE',
    access: 'ENV_STEP_ACCESS',
    email: 'ENV_STEP_EMAIL',
    ai: 'ENV_STEP_AI',
    workers: 'ENV_STEP_WORKERS',
};

const ENV_QUERY_KEY = ['envConfig'];

const withoutKey = <T>(record: Record<string, T>, key: string): Record<string, T> => {
    if (!(key in record)) {
        return record;
    }
    return Object.fromEntries(Object.entries(record).filter(([entryKey]) => entryKey !== key));
};

const extractRejectedFieldKey = (error: unknown): string | undefined => {
    const rejectedField = (error as { response?: { data?: { field?: unknown } } } | null)?.response
        ?.data?.field;
    return typeof rejectedField === 'string' ? rejectedField : undefined;
};

export const generateTokenKey = (): string => {
    const bytes = new Uint8Array(32);
    crypto.getRandomValues(bytes);
    let binary = '';
    bytes.forEach((value) => {
        binary += String.fromCharCode(value);
    });
    return btoa(binary);
};

export const useConfigWizard = () => {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const queryClient = useQueryClient();

    const { data, isLoading, isError, error, refetch } = useQuery<EnvConfig>({
        queryKey: ENV_QUERY_KEY,
        queryFn: getEnvConfig,
        retry: false,
        refetchOnWindowFocus: false,
    });

    const [activeStep, setActiveStep] = useState(0);
    const [changes, setChanges] = useState<Record<string, string>>({});
    const [confirmed, setConfirmed] = useState(false);
    const [dbTestResult, setDbTestResult] = useState<EnvTestResult | null>(null);
    const [pathTestResults, setPathTestResults] = useState<Record<string, EnvTestResult>>({});
    const [serverFieldMessages, setServerFieldMessages] = useState<Record<string, string>>({});

    const [savedResult, setSavedResult] = useState<{ backupPath?: string } | null>(null);

    const fields = useMemo(() => data?.fields ?? [], [data]);

    const fieldMap = useMemo(() => {
        const map: Record<string, EnvField> = {};
        fields.forEach((field) => {
            map[field.key] = field;
        });
        return map;
    }, [fields]);

    const steps = useMemo(
        () => [
            ...ENV_STEP_GROUPS.map((group) => ({ group, title: t(STEP_TITLE_KEYS[group] ?? group) })),
            { group: 'review', title: t('ENV_STEP_REVIEW') },
        ],
        [t]
    );

    const fieldsByGroup = useMemo(() => {
        const map: Record<string, EnvField[]> = {};
        fields.forEach((field) => {
            const list = map[field.group] ?? [];
            list.push(field);
            map[field.group] = list;
        });
        return map;
    }, [fields]);

    const setField = (key: string, value: string) => {
        setChanges((previous) => ({ ...previous, [key]: value }));
        setServerFieldMessages((previous) => withoutKey(previous, key));
        setPathTestResults((previous) => withoutKey(previous, key));
        if (key.startsWith('DB_')) {
            setDbTestResult(null);
        }
    };

    const fieldValue = (field: EnvField): string => {
        const change = changes[field.key];
        if (change !== undefined) {
            return change;
        }
        return field.kind === 'secret' ? '' : field.value;
    };

    const describeChange = (key: string): string | undefined => {
        const field = fieldMap[key];
        if (!field) {
            return undefined;
        }
        const label = t(`ENV_FIELD_${key}`);
        if (field.kind === 'secret') {
            return t('ENV_REVIEW_CHANGE', {
                label,
                oldValue: field.configured
                    ? t('ENV_REVIEW_SECRET_CONFIGURED')
                    : t('ENV_REVIEW_SECRET_NOT_CONFIGURED'),
                newValue: field.configured
                    ? t('ENV_REVIEW_SECRET_CHANGED')
                    : t('ENV_REVIEW_SECRET_CONFIGURED'),
            });
        }
        return t('ENV_REVIEW_CHANGE', {
            label,
            oldValue: field.value === '' ? t('ENV_REVIEW_EMPTY_VALUE') : field.value,
            newValue: fieldValue(field) === '' ? t('ENV_REVIEW_EMPTY_VALUE') : fieldValue(field),
        });
    };

    const valueForKey = (key: string): string => {
        const field = fieldMap[key];
        if (!field) {
            return changes[key] ?? '';
        }
        return fieldValue(field);
    };

    const fieldErrorMessage = (field: EnvField): string | undefined => {
        const serverMessage = serverFieldMessages[field.key];
        if (serverMessage !== undefined) {
            return serverMessage;
        }
        const messageKey = validateEnvField(
            field,
            fieldValue(field),
            changes[field.key] !== undefined
        );
        return messageKey === undefined ? undefined : t(messageKey);
    };

    const pendingChanges = useMemo(
        () =>
            Object.keys(changes).filter((key) => {
                const field = fieldMap[key];
                if (!field) {
                    return false;
                }
                if (field.kind === 'secret') {
                    return changes[key] !== '';
                }
                return changes[key] !== field.value;
            }),
        [changes, fieldMap]
    );

    const changedDangerous = useMemo(
        () => pendingChanges.some((key) => fieldMap[key]?.dangerous),
        [pendingChanges, fieldMap]
    );

    const currentGroup = steps[activeStep]?.group;
    const isCurrentStepValid = (fieldsByGroup[currentGroup ?? ''] ?? []).every(
        (field) => fieldErrorMessage(field) === undefined
    );
    const shouldWarnAboutFailedDbTest = currentGroup === 'database' && dbTestResult?.ok === false;

    const isLastStep = activeStep === steps.length - 1;
    const goNext = () => {
        if (!isCurrentStepValid) {
            return;
        }
        setActiveStep((step) => Math.min(step + 1, steps.length - 1));
    };
    const goBack = () => setActiveStep((step) => Math.max(step - 1, 0));

    const updateMutation = useMutation({
        mutationFn: () => updateEnvConfig({ changes, confirmed }),
        onSuccess: (config) => {
            queryClient.setQueryData(ENV_QUERY_KEY, config);
            setChanges({});
            setConfirmed(false);
            setSavedResult({ backupPath: config.backup_path });
            enqueueSnackbar(t('ENV_RESTART_REQUIRED'), { variant: 'warning' });
        },
        onError: (error) => {
            const message = extractBackendErrorMessage(error) ?? t('ERROR_ENV_UPDATE_FAILED');
            const rejectedField = fieldMap[extractRejectedFieldKey(error) ?? ''];
            if (rejectedField) {
                setServerFieldMessages((previous) => ({ ...previous, [rejectedField.key]: message }));
                const rejectedStep = steps.findIndex((step) => step.group === rejectedField.group);
                setActiveStep(rejectedStep);
            }
            enqueueSnackbar(message, { variant: 'error' });
        },
    });

    const describeTestFailure = (error: unknown): EnvTestResult => ({
        ok: false,
        message: extractBackendErrorMessage(error) ?? t('ENV_TEST_REQUEST_FAILED'),
    });

    const runDbTest = async () => {
        try {
            const result = await testEnvDatabase({
                host: valueForKey('DB_HOST'),
                port: valueForKey('DB_PORT'),
                user: valueForKey('DB_USER'),
                name: valueForKey('DB_NAME'),
                password: changes['DB_PASSWORD'] ?? '',
            });
            setDbTestResult(result);
        } catch (error) {
            setDbTestResult(describeTestFailure(error));
        }
    };

    const runPathTest = async (key: string) => {
        try {
            const result = await testEnvPath({ path: valueForKey(key) });
            setPathTestResults((previous) => ({ ...previous, [key]: result }));
        } catch (error) {
            setPathTestResults((previous) => ({ ...previous, [key]: describeTestFailure(error) }));
        }
    };

    const save = () => {
        if (pendingChanges.length === 0) {
            return;
        }
        updateMutation.mutate();
    };

    return {
        t,
        isLoading,
        isError,
        loadFailureKind: classifyEnvLoadFailure(error),
        loadFailureMessage: extractBackendErrorMessage(error),
        reload: () => void refetch(),
        restartRequired: data?.restart_required ?? false,
        steps,
        activeStep,
        fieldsByGroup,
        fieldValue,
        setField,
        confirmed,
        setConfirmed,
        changedDangerous,
        pendingChanges,
        describeChange,
        fieldMap,
        isLastStep,
        goNext,
        goBack,
        isCurrentStepValid,
        fieldErrorMessage,
        shouldWarnAboutFailedDbTest,
        dbTestResult,
        pathTestResults,
        runDbTest,
        runPathTest,
        save,
        savedResult,
        isSaving: updateMutation.isPending,
    };
};

export default useConfigWizard;
