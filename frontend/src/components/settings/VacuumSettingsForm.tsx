import { TextField } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { VacuumSettingsFormState } from '@/features/vacuum/useVacuumSettingsForm';
import SettingsFieldError from './SettingsFieldError';
import VacuumConnectionActions from './VacuumConnectionActions';
import VacuumSettingsHelp from './VacuumSettingsHelp';
import styles from './VacuumSettingsSection.module.css';

type VacuumSettingsFormProps = {
    form: VacuumSettingsFormState;
};

const VacuumSettingsForm = ({ form }: VacuumSettingsFormProps) => {
    const { t } = useI18n();

    return (
        <>
            <VacuumSettingsHelp />
            <div className={styles.fields}>
                <TextField
                    size="small"
                    label={t('VACUUM_SETTINGS_DEVICE_ID_LABEL')}
                    value={form.deviceId}
                    onChange={(event) => form.changeDeviceId(event.target.value)}
                    onBlur={form.flushPendingValues}
                    autoComplete="off"
                />
                <TextField
                    size="small"
                    type="password"
                    label={t('VACUUM_SETTINGS_LOCAL_KEY_LABEL')}
                    helperText={t(
                        form.hasStoredLocalKey
                            ? 'VACUUM_SETTINGS_LOCAL_KEY_STORED_HELP'
                            : 'VACUUM_SETTINGS_LOCAL_KEY_EMPTY_HELP'
                    )}
                    value={form.localKey}
                    onChange={(event) => form.changeLocalKey(event.target.value)}
                    onBlur={form.flushLocalKey}
                    autoComplete="new-password"
                />
                <TextField
                    size="small"
                    label={t('VACUUM_SETTINGS_ADDRESS_LABEL')}
                    helperText={t('VACUUM_SETTINGS_ADDRESS_HELP')}
                    value={form.address}
                    onChange={(event) => form.changeAddress(event.target.value)}
                    onBlur={form.flushPendingValues}
                    autoComplete="off"
                />
            </div>
            <SettingsFieldError message={form.sectionError} />
            <VacuumConnectionActions blockedMessageKey={form.connectionBlockedMessageKey} />
        </>
    );
};

export default VacuumSettingsForm;
