import { useMutation, useQueryClient } from '@tanstack/react-query';
import useI18n from '@/components/i18n/provider/i18nContext';
import useSectionAutoSave from '@/components/settings/useSectionAutoSave';
import { updateVacuumCloudSettings } from '@/service/vacuum';
import type { VacuumCloudSettingsChanges } from '@/types/vacuum';
import { invalidateVacuumQueries } from './invalidateVacuumQueries';
import type { SavedVacuumCloudSettings } from './toSavedVacuumCloudSettings';
import { vacuumQueryKeys } from './vacuumQueryKeys';

const vacuumCloudSettingsFields: readonly string[] = ['access_id', 'access_secret', 'region'];
const vacuumCloudSettingsBlurOnlyFields: readonly string[] = ['access_secret'];

const isVacuumCloudSettingsFieldValueValid = (field: string, value: unknown): boolean =>
    field !== 'access_secret' || value !== '';

const toStoredValues = (
    savedSettings: SavedVacuumCloudSettings | null
): VacuumCloudSettingsChanges | null =>
    savedSettings && {
        access_id: savedSettings.accessId,
        access_secret: '',
        region: savedSettings.region,
    };

const resolveTestBlockedMessageKey = (
    savedSettings: SavedVacuumCloudSettings | null,
    hasUnsavedChanges: boolean
): string | undefined => {
    if (savedSettings === null) return undefined;
    const isCloudConfigured =
        savedSettings.accessId !== '' &&
        savedSettings.region !== '' &&
        savedSettings.hasAccessSecret;
    if (!isCloudConfigured) return 'VACUUM_CLOUD_SETTINGS_TEST_NEEDS_SAVED_CREDENTIALS';
    if (hasUnsavedChanges) return 'VACUUM_CLOUD_SETTINGS_TEST_SAVE_FIRST';
    return undefined;
};

export const useVacuumCloudSettingsForm = (savedSettings: SavedVacuumCloudSettings | null) => {
    const { t } = useI18n();
    const queryClient = useQueryClient();

    const saveMutation = useMutation({
        mutationFn: (changes: VacuumCloudSettingsChanges) => updateVacuumCloudSettings(changes),
        onSuccess: (confirmedSettings) => {
            queryClient.setQueryData(vacuumQueryKeys.cloudSettings, confirmedSettings);
            void invalidateVacuumQueries(queryClient);
        },
    });

    const autoSave = useSectionAutoSave<VacuumCloudSettingsChanges>({
        storedValues: toStoredValues(savedSettings),
        saveValues: saveMutation.mutateAsync,
        isFieldValueValid: isVacuumCloudSettingsFieldValueValid,
        knownFields: vacuumCloudSettingsFields,
        fallbackErrorMessage: t('CONNECTION_BANNER_UNAVAILABLE'),
        blurOnlyFields: vacuumCloudSettingsBlurOnlyFields,
    });

    const accessId = autoSave.values?.access_id ?? '';
    const accessSecret = autoSave.values?.access_secret ?? '';
    const region = autoSave.values?.region ?? '';
    const hasUnsavedChanges =
        autoSave.saveStatus === 'saving' ||
        accessId !== savedSettings?.accessId ||
        region !== savedSettings?.region ||
        accessSecret !== '';

    return {
        accessId,
        accessSecret,
        region,
        hasStoredAccessSecret: savedSettings?.hasAccessSecret === true,
        saveStatus: autoSave.saveStatus,
        sectionError: autoSave.sectionError,
        getFieldError: autoSave.getFieldError,
        testBlockedMessageKey: resolveTestBlockedMessageKey(savedSettings, hasUnsavedChanges),
        changeAccessId: (typedAccessId: string) =>
            autoSave.changeTextField('access_id', typedAccessId),
        changeAccessSecret: (typedAccessSecret: string) =>
            autoSave.changeBlurOnlyField('access_secret', typedAccessSecret),
        changeRegion: (selectedRegion: string) => autoSave.changeField('region', selectedRegion),
        flushPendingValues: autoSave.flushPendingValues,
        flushAccessSecret: autoSave.flushBlurOnlyValues,
    };
};

export type VacuumCloudSettingsFormState = ReturnType<typeof useVacuumCloudSettingsForm>;
