import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { extractBackendErrorField } from '@/shared/utils/extractBackendErrorField';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { textInputDebounceMs, type SettingsGroupSaveStatus } from './useSettingsAutoSave';

type UseSectionAutoSaveParams<Values extends object> = {
    storedValues: Values | null;
    saveValues: (values: Values) => Promise<unknown>;
    isFieldValueValid: (field: keyof Values & string, value: unknown) => boolean;
    knownFields: readonly string[];
    fallbackErrorMessage: string;
};

const sectionErrorKey = '';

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

const useSectionAutoSave = <Values extends object>({
    storedValues,
    saveValues,
    isFieldValueValid,
    knownFields,
    fallbackErrorMessage,
}: UseSectionAutoSaveParams<Values>) => {
    const [pendingValues, setPendingValues] = useState<Record<string, unknown>>({});
    const [saveStatus, setSaveStatus] = useState<SettingsGroupSaveStatus>('idle');
    const [saveErrors, setSaveErrors] = useState<Record<string, string>>({});
    const pendingValuesRef = useRef<Record<string, unknown>>({});
    const inFlightSaveCountRef = useRef(0);
    const debounceTimersRef = useRef<Record<string, ReturnType<typeof setTimeout>>>({});
    const latestInputsRef = useRef({
        storedValues,
        saveValues,
        isFieldValueValid,
        knownFields,
        fallbackErrorMessage,
    });

    useEffect(() => {
        latestInputsRef.current = {
            storedValues,
            saveValues,
            isFieldValueValid,
            knownFields,
            fallbackErrorMessage,
        };
    }, [fallbackErrorMessage, isFieldValueValid, knownFields, saveValues, storedValues]);

    const replacePendingValues = useCallback((nextPendingValues: Record<string, unknown>) => {
        pendingValuesRef.current = nextPendingValues;
        setPendingValues(nextPendingValues);
    }, []);

    const commitPendingValues = useCallback(async () => {
        const latestInputs = latestInputsRef.current;
        if (latestInputs.storedValues === null) {
            return;
        }
        const savableValues: Record<string, unknown> = {};
        for (const [field, value] of Object.entries(pendingValuesRef.current)) {
            if (latestInputs.isFieldValueValid(field as keyof Values & string, value)) {
                savableValues[field] = value;
            }
        }
        if (Object.keys(savableValues).length === 0) {
            return;
        }
        const valuesToSave = { ...latestInputs.storedValues, ...savableValues } as Values;
        inFlightSaveCountRef.current += 1;
        setSaveStatus('saving');

        const finishSave = (finalStatus: SettingsGroupSaveStatus) => {
            inFlightSaveCountRef.current -= 1;
            replacePendingValues(withoutValuesEqualTo(pendingValuesRef.current, savableValues));
            if (inFlightSaveCountRef.current === 0) {
                setSaveStatus(finalStatus);
            }
        };

        try {
            await latestInputs.saveValues(valuesToSave);
            finishSave('saved');
        } catch (error) {
            const rejectedField = extractBackendErrorField(error);
            const errorKey =
                rejectedField !== undefined &&
                latestInputsRef.current.knownFields.includes(rejectedField)
                    ? rejectedField
                    : sectionErrorKey;
            const errorMessage =
                extractBackendErrorMessage(error) ?? latestInputsRef.current.fallbackErrorMessage;
            setSaveErrors((currentErrors) => ({ ...currentErrors, [errorKey]: errorMessage }));
            finishSave('idle');
        }
    }, [replacePendingValues]);

    const setPendingField = useCallback(
        (field: string, value: unknown) => {
            setSaveErrors((currentErrors) => {
                const remainingErrors = { ...currentErrors };
                delete remainingErrors[sectionErrorKey];
                delete remainingErrors[field];
                return remainingErrors;
            });
            replacePendingValues({ ...pendingValuesRef.current, [field]: value });
        },
        [replacePendingValues]
    );

    const changeField = useCallback(
        <Field extends keyof Values & string>(field: Field, value: Values[Field]) => {
            setPendingField(field, value);
            void commitPendingValues();
        },
        [commitPendingValues, setPendingField]
    );

    const changeTextField = useCallback(
        <Field extends keyof Values & string>(field: Field, value: Values[Field]) => {
            setPendingField(field, value);
            clearTimeout(debounceTimersRef.current[field]);
            delete debounceTimersRef.current[field];
            if (!latestInputsRef.current.isFieldValueValid(field, value)) {
                return;
            }
            debounceTimersRef.current[field] = setTimeout(() => {
                delete debounceTimersRef.current[field];
                void commitPendingValues();
            }, textInputDebounceMs);
        },
        [commitPendingValues, setPendingField]
    );

    const flushPendingValues = useCallback(() => {
        const timers = debounceTimersRef.current;
        for (const field of Object.keys(timers)) {
            clearTimeout(timers[field]);
            delete timers[field];
        }
        void commitPendingValues();
    }, [commitPendingValues]);

    useEffect(() => {
        const timers = debounceTimersRef.current;
        return () => {
            const hasPendingText = Object.keys(timers).length > 0;
            for (const field of Object.keys(timers)) {
                clearTimeout(timers[field]);
            }
            if (hasPendingText) {
                void commitPendingValues();
            }
        };
    }, [commitPendingValues]);

    const values = useMemo(
        () => (storedValues === null ? null : ({ ...storedValues, ...pendingValues } as Values)),
        [pendingValues, storedValues]
    );

    const getFieldError = useCallback(
        (field: keyof Values & string): string | undefined => saveErrors[field],
        [saveErrors]
    );

    return {
        values,
        saveStatus,
        sectionError: saveErrors[sectionErrorKey],
        changeField,
        changeTextField,
        flushPendingValues,
        getFieldError,
    };
};

export default useSectionAutoSave;
