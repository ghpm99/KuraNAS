import { MenuItem, TextField } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { VacuumCloudSettingsFormState } from '@/features/vacuum/useVacuumCloudSettingsForm';
import { vacuumCloudRegionOptions } from '@/features/vacuum/vacuumCloudRegions';
import SettingsFieldError from './SettingsFieldError';
import VacuumCloudSettingsHelp from './VacuumCloudSettingsHelp';
import VacuumCloudTestAction from './VacuumCloudTestAction';
import styles from './VacuumSettingsSection.module.css';

type VacuumCloudSettingsFormProps = {
    form: VacuumCloudSettingsFormState;
};

const VacuumCloudSettingsForm = ({ form }: VacuumCloudSettingsFormProps) => {
    const { t } = useI18n();
    const isRegionKnown = vacuumCloudRegionOptions.some(({ region }) => region === form.region);

    return (
        <>
            <VacuumCloudSettingsHelp />
            <div className={styles.fields}>
                <TextField
                    label={t('VACUUM_CLOUD_SETTINGS_ACCESS_ID_LABEL')}
                    value={form.accessId}
                    onChange={(event) => form.changeAccessId(event.target.value)}
                    onBlur={form.flushPendingValues}
                    autoComplete="off"
                />
                <TextField
                    type="password"
                    label={t('VACUUM_CLOUD_SETTINGS_ACCESS_SECRET_LABEL')}
                    helperText={t(
                        form.hasStoredAccessSecret
                            ? 'VACUUM_CLOUD_SETTINGS_ACCESS_SECRET_STORED_HELP'
                            : 'VACUUM_CLOUD_SETTINGS_ACCESS_SECRET_EMPTY_HELP'
                    )}
                    value={form.accessSecret}
                    onChange={(event) => form.changeAccessSecret(event.target.value)}
                    onBlur={form.flushAccessSecret}
                    autoComplete="new-password"
                />
                <TextField
                    select
                    label={t('VACUUM_CLOUD_SETTINGS_REGION_LABEL')}
                    value={isRegionKnown ? form.region : ''}
                    onChange={(event) => form.changeRegion(event.target.value)}
                >
                    {vacuumCloudRegionOptions.map(({ region, labelKey }) => (
                        <MenuItem key={region} value={region} className={styles.touchTarget}>
                            {t(labelKey)}
                        </MenuItem>
                    ))}
                </TextField>
            </div>
            <SettingsFieldError message={form.sectionError} />
            <VacuumCloudTestAction blockedMessageKey={form.testBlockedMessageKey} />
        </>
    );
};

export default VacuumCloudSettingsForm;
