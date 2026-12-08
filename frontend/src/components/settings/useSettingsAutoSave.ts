import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type {
    SettingsConfiguration,
    SettingsGroupName,
    SettingsUpdateGroups,
    UpdateSettingsConfigurationRequest,
} from '@/service/configuration';
import { extractBackendErrorField } from '@/shared/utils/extractBackendErrorField';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { isScanIntervalHoursValid } from './scanIntervalHours';
import { pickSettingsGroup } from './settingsGroupValues';

export const textInputDebounceMs = 800;

export type SettingsGroupSaveStatus = 'idle' | 'saving' | 'saved';

type GroupValues<Group extends SettingsGroupName> = SettingsUpdateGroups[Group];

type PendingGroups = { [Group in SettingsGroupName]?: Partial<GroupValues<Group>> };

type SettingsGroupsValues = { [Group in SettingsGroupName]: GroupValues<Group> };

type UseSettingsAutoSaveParams = {
    settings: SettingsConfiguration;
    saveSettings: (request: UpdateSettingsConfigurationRequest) => Promise<unknown>;
    fallbackErrorMessage: string;
};

const settingsGroupNames: readonly SettingsGroupName[] = [
    'indexing',
    'captures',
    'ai',
    'players',
    'appearance',
    'language',
];

const fieldsWithoutControl = new Set(['indexing.scan_on_startup']);

const isSavableValue = (group: SettingsGroupName, field: string, value: unknown): boolean => {
    if (group === 'indexing' && field === 'scan_interval_hours') {
        return isScanIntervalHoursValid(value as number);
    }
    return true;
};

const splitPendingValues = (group: SettingsGroupName, pendingValues: Record<string, unknown>) => {
    const savableValues: Record<string, unknown> = {};
    for (const [field, value] of Object.entries(pendingValues)) {
        if (isSavableValue(group, field, value)) {
            savableValues[field] = value;
        }
    }
    return savableValues;
};

const withoutValuesEqualTo = (
    pendingValues: Record<string, unknown>,
    sentValues: Record<string, unknown>
): Record<string, unknown> => {
    const remainingValues: Record<string, unknown> = {};
    for (const [field, value] of Object.entries(pendingValues)) {
        if (!Object.is(sentValues[field], value)) {
            remainingValues[field] = value;
        }
    }
    return remainingValues;
};

const buildFieldTimerKey = (group: SettingsGroupName, field: string) => `${group}.${field}`;

const resolveErrorKey = (group: SettingsGroupName, errorField: string | undefined): string => {
    const isKnownField =
        errorField !== undefined &&
        errorField.startsWith(`${group}.`) &&
        !fieldsWithoutControl.has(errorField);
    return isKnownField ? errorField : group;
};

const useSettingsAutoSave = ({
    settings,
    saveSettings,
    fallbackErrorMessage,
}: UseSettingsAutoSaveParams) => {
    const [pendingGroups, setPendingGroups] = useState<PendingGroups>({});
    const [saveStatuses, setSaveStatuses] = useState<
        Partial<Record<SettingsGroupName, SettingsGroupSaveStatus>>
    >({});
    const [saveErrors, setSaveErrors] = useState<Record<string, string>>({});
    const pendingGroupsRef = useRef<PendingGroups>({});
    const inFlightSaveCountsRef = useRef<Partial<Record<SettingsGroupName, number>>>({});
    const debounceTimersRef = useRef<Record<string, ReturnType<typeof setTimeout>>>({});
    const latestInputsRef = useRef({ settings, saveSettings, fallbackErrorMessage });

    useEffect(() => {
        latestInputsRef.current = { settings, saveSettings, fallbackErrorMessage };
    }, [fallbackErrorMessage, saveSettings, settings]);

    const replacePendingValues = useCallback(
        (group: SettingsGroupName, pendingValues: Record<string, unknown>) => {
            const nextPendingGroups = { ...pendingGroupsRef.current, [group]: pendingValues };
            pendingGroupsRef.current = nextPendingGroups;
            setPendingGroups(nextPendingGroups);
        },
        []
    );

    const clearSaveErrors = useCallback((group: SettingsGroupName, field: string) => {
        setSaveErrors((currentErrors) => {
            const remainingErrors = { ...currentErrors };
            delete remainingErrors[group];
            delete remainingErrors[buildFieldTimerKey(group, field)];
            return remainingErrors;
        });
    }, []);

    const commitGroup = useCallback(
        async (group: SettingsGroupName) => {
            const pendingValues = (pendingGroupsRef.current[group] ?? {}) as Record<
                string,
                unknown
            >;
            const savableValues = splitPendingValues(group, pendingValues);
            if (Object.keys(savableValues).length === 0) {
                return;
            }
            const { settings: latestSettings, saveSettings: latestSave } = latestInputsRef.current;
            const groupValues = { ...pickSettingsGroup(latestSettings, group), ...savableValues };
            const inFlightCounts = inFlightSaveCountsRef.current;
            inFlightCounts[group] = (inFlightCounts[group] ?? 0) + 1;
            setSaveStatuses((current) => ({ ...current, [group]: 'saving' }));

            const finishSave = (finalStatus: SettingsGroupSaveStatus) => {
                const remainingSaves = (inFlightCounts[group] ?? 1) - 1;
                inFlightCounts[group] = remainingSaves;
                replacePendingValues(
                    group,
                    withoutValuesEqualTo(
                        (pendingGroupsRef.current[group] ?? {}) as Record<string, unknown>,
                        savableValues
                    )
                );
                if (remainingSaves === 0) {
                    setSaveStatuses((current) => ({ ...current, [group]: finalStatus }));
                }
            };

            try {
                await latestSave({ [group]: groupValues });
                finishSave('saved');
            } catch (error) {
                const errorKey = resolveErrorKey(group, extractBackendErrorField(error));
                const errorMessage =
                    extractBackendErrorMessage(error) ??
                    latestInputsRef.current.fallbackErrorMessage;
                setSaveErrors((current) => ({ ...current, [errorKey]: errorMessage }));
                finishSave('idle');
            }
        },
        [replacePendingValues]
    );

    const setPendingField = useCallback(
        (group: SettingsGroupName, field: string, value: unknown) => {
            clearSaveErrors(group, field);
            replacePendingValues(group, {
                ...(pendingGroupsRef.current[group] ?? {}),
                [field]: value,
            });
        },
        [clearSaveErrors, replacePendingValues]
    );

    const changeField = useCallback(
        <Group extends SettingsGroupName, Field extends keyof GroupValues<Group> & string>(
            group: Group,
            field: Field,
            value: GroupValues<Group>[Field]
        ) => {
            setPendingField(group, field, value);
            void commitGroup(group);
        },
        [commitGroup, setPendingField]
    );

    const changeTextField = useCallback(
        <Group extends SettingsGroupName, Field extends keyof GroupValues<Group> & string>(
            group: Group,
            field: Field,
            value: GroupValues<Group>[Field]
        ) => {
            setPendingField(group, field, value);
            const timerKey = buildFieldTimerKey(group, field);
            clearTimeout(debounceTimersRef.current[timerKey]);
            delete debounceTimersRef.current[timerKey];
            if (!isSavableValue(group, field, value)) {
                return;
            }
            debounceTimersRef.current[timerKey] = setTimeout(() => {
                delete debounceTimersRef.current[timerKey];
                void commitGroup(group);
            }, textInputDebounceMs);
        },
        [commitGroup, setPendingField]
    );

    const flushGroup = useCallback(
        (group: SettingsGroupName) => {
            const timers = debounceTimersRef.current;
            for (const timerKey of Object.keys(timers)) {
                if (timerKey.startsWith(`${group}.`)) {
                    clearTimeout(timers[timerKey]);
                    delete timers[timerKey];
                }
            }
            void commitGroup(group);
        },
        [commitGroup]
    );

    useEffect(() => {
        const timers = debounceTimersRef.current;
        return () => {
            const groupsWithPendingText = new Set(
                Object.keys(timers).map((timerKey) => timerKey.split('.')[0] as SettingsGroupName)
            );
            for (const timerKey of Object.keys(timers)) {
                clearTimeout(timers[timerKey]);
            }
            groupsWithPendingText.forEach((group) => void commitGroup(group));
        };
    }, [commitGroup]);

    const values = useMemo(() => {
        const mergedValues: Record<string, unknown> = {};
        for (const group of settingsGroupNames) {
            mergedValues[group] = {
                ...pickSettingsGroup(settings, group),
                ...pendingGroups[group],
            };
        }
        return mergedValues as SettingsGroupsValues;
    }, [pendingGroups, settings]);

    const getSaveStatus = useCallback(
        (group: SettingsGroupName): SettingsGroupSaveStatus => saveStatuses[group] ?? 'idle',
        [saveStatuses]
    );

    const getGroupError = useCallback(
        (group: SettingsGroupName): string | undefined => saveErrors[group],
        [saveErrors]
    );

    const getFieldError = useCallback(
        (group: SettingsGroupName, field: string): string | undefined =>
            saveErrors[buildFieldTimerKey(group, field)],
        [saveErrors]
    );

    return {
        values,
        changeField,
        changeTextField,
        flushGroup,
        getSaveStatus,
        getGroupError,
        getFieldError,
    };
};

export default useSettingsAutoSave;
