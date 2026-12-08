import useI18n from '@/components/i18n/provider/i18nContext';
import UpdatePanel from '@/components/update/UpdatePanel';
import styles from './SettingsLinkedSection.module.css';

type UpdateSettingsSectionProps = {
    className?: string;
};

const UpdateSettingsSection = ({ className = '' }: UpdateSettingsSectionProps) => {
    const { t } = useI18n();

    return (
        <section className={`${styles.section} ${className}`}>
            <div className={styles.header}>
                <h2 className={styles.title}>{t('ABOUT_SECTION_UPDATE_TITLE')}</h2>
                <p className={styles.description}>{t('ABOUT_SECTION_UPDATE_DESCRIPTION')}</p>
            </div>
            <UpdatePanel />
        </section>
    );
};

export default UpdateSettingsSection;
