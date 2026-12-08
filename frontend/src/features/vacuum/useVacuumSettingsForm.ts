import { useMutation, useQueryClient } from '@tanstack/react-query';
import useI18n from '@/components/i18n/provider/i18nContext';
import useSectionAutoSave from '@/components/settings/useSectionAutoSave';
import { updateVacuumSettings } from '@/service/vacuum';
import type { VacuumSettingsChanges } from '@/types/vacuum';
import { invalidateVacuumQueries } from './invalidateVacuumQueries';
import type { SavedVacuumSettings } from './toSavedVacuumSettings';
import { vacuumQueryKeys } from './vacuumQueryKeys';

const vacuumSettingsFields: readonly string[] = ['address', 'device_id', 'local_key'];
const vacuumSettingsBlurOnlyFields: readonly string[] = ['local_key'];

const isVacuumSettingsFieldValueValid = (field: string, value: unknown): boolean =>
    field !== 'local_key' || value !== '';

const toStoredValues = (savedSettings: SavedVacuumSettings | null): VacuumSettingsChanges | null =>
    savedSettings && {
        address: savedSettings.address,
        device_id: savedSettings.deviceId,
        local_key: '',
    };

const resolveConnectionBlockedMessageKey = (
    savedSettings: SavedVacuumSettings | null,
    hasUnsavedChanges: boolean
): string | undefined => {
    if (savedSettings === null) return undefined;
    if (savedSettings.deviceId === '' || !savedSettings.hasLocalKey) {
        return 'VACUUM_SETTINGS_CONNECTION_NEEDS_SAVED_CREDENTIALS';
    }
    if (hasUnsavedChanges) return 'VACUUM_SETTINGS_CONNECTION_SAVE_FIRST';
    return undefined;
};

export const useVacuumSettingsForm = (savedSettings: SavedVacuumSettings | null) => {
    const { t } = useI18n();
    const queryClient = useQueryClient();

    const saveMutation = useMutation({
        mutationFn: (changes: VacuumSettingsChanges) => updateVacuumSettings(changes),
        onSuccess: (confirmedSettings) => {
            queryClient.setQueryData(vacuumQueryKeys.settings, confirmedSettings);
            void invalidateVacuumQueries(queryClient);
        },
    });

    const autoSave = useSectionAutoSave<VacuumSettingsChanges>({
        storedValues: toStoredValues(savedSettings),
        saveValues: saveMutation.mutateAsync,
        isFieldValueValid: isVacuumSettingsFieldValueValid,
        knownFields: vacuumSettingsFields,
        fallbackErrorMessage: t('CONNECTION_BANNER_UNAVAILABLE'),
        blurOnlyFields: vacuumSettingsBlurOnlyFields,
    });

    const address = autoSave.values?.address ?? '';
    const deviceId = autoSave.values?.device_id ?? '';
    const localKey = autoSave.values?.local_key ?? '';
    const hasUnsavedChanges =
        autoSave.saveStatus === 'saving' ||
        address !== savedSettings?.address ||
        deviceId !== savedSettings?.deviceId ||
        localKey !== '';

    return {
        address,
        deviceId,
        localKey,
        hasStoredLocalKey: savedSettings?.hasLocalKey === true,
        saveStatus: autoSave.saveStatus,
        sectionError: autoSave.sectionError,
        getFieldError: autoSave.getFieldError,
        connectionBlockedMessageKey: resolveConnectionBlockedMessageKey(
            savedSettings,
            hasUnsavedChanges
        ),
        changeAddress: (typedAddress: string) => autoSave.changeTextField('address', typedAddress),
        changeDeviceId: (typedDeviceId: string) =>
            autoSave.changeTextField('device_id', typedDeviceId),
        changeLocalKey: (typedLocalKey: string) =>
            autoSave.changeBlurOnlyField('local_key', typedLocalKey),
        flushPendingValues: autoSave.flushPendingValues,
        flushLocalKey: autoSave.flushBlurOnlyValues,
    };
};

export type VacuumSettingsFormState = ReturnType<typeof useVacuumSettingsForm>;
