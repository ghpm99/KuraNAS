import { Alert } from '@mui/material';
import type { ReactNode } from 'react';
import SettingsSaveStatus from './SettingsSaveStatus';
import SettingsSectionLoadError from './SettingsSectionLoadError';
import type { SettingsGroupSaveStatus } from './useSettingsAutoSave';
import styles from './SettingsScreen.module.css';

type SettingsGroupSectionProps = {
    title: string;
    description: string;
    isUnavailable: boolean;
    loadError: unknown;
    onRetry: () => void;
    saveStatus?: SettingsGroupSaveStatus;
    saveErrorMessage?: string;
    independentContent?: ReactNode;
    children: ReactNode;
};

const SettingsGroupSection = ({
    title,
    description,
    isUnavailable,
    loadError,
    onRetry,
    saveStatus = 'idle',
    saveErrorMessage,
    independentContent = null,
    children,
}: SettingsGroupSectionProps) => {
    return (
        <section className={styles.panel}>
            <div className={styles.panelHeader}>
                <div className={styles.panelTitleRow}>
                    <h2 className={styles.panelTitle}>{title}</h2>
                    {isUnavailable ? null : <SettingsSaveStatus status={saveStatus} />}
                </div>
                <p className={styles.panelDescription}>{description}</p>
            </div>
            {independentContent}
            {isUnavailable ? (
                <SettingsSectionLoadError
                    error={loadError}
                    fallbackMessageKey="SETTINGS_LOAD_ERROR"
                    onRetry={onRetry}
                />
            ) : (
                <>
                    {saveErrorMessage ? <Alert severity="error">{saveErrorMessage}</Alert> : null}
                    {children}
                </>
            )}
        </section>
    );
};

export default SettingsGroupSection;
