import useI18n from '@/components/i18n/provider/i18nContext';
import type { SettingsGroupSaveStatus } from './useSettingsAutoSave';
import styles from './SettingsScreen.module.css';

type SettingsSaveStatusProps = {
    status?: SettingsGroupSaveStatus;
};

const statusMessageKeys: Record<SettingsGroupSaveStatus, string | undefined> = {
    idle: undefined,
    saving: 'SETTINGS_SAVE_STATUS_SAVING',
    saved: 'SETTINGS_SAVE_STATUS_SAVED',
};

const SettingsSaveStatus = ({ status = 'idle' }: SettingsSaveStatusProps) => {
    const { t } = useI18n();
    const messageKey = statusMessageKeys[status];
    return (
        <span role="status" aria-live="polite" className={styles.saveStatus}>
            {messageKey ? t(messageKey) : null}
        </span>
    );
};

export default SettingsSaveStatus;
