import type { ReactNode } from 'react';
import SettingsSectionLoadError from './SettingsSectionLoadError';
import styles from './SettingsScreen.module.css';

type SettingsDraftSectionProps = {
    title: string;
    description: string;
    isUnavailable: boolean;
    loadError: unknown;
    onRetry: () => void;
    independentContent?: ReactNode;
    children: ReactNode;
};

const SettingsDraftSection = ({
    title,
    description,
    isUnavailable,
    loadError,
    onRetry,
    independentContent = null,
    children,
}: SettingsDraftSectionProps) => {
    return (
        <section className={styles.panel}>
            <div className={styles.panelHeader}>
                <h2 className={styles.panelTitle}>{title}</h2>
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
                children
            )}
        </section>
    );
};

export default SettingsDraftSection;
