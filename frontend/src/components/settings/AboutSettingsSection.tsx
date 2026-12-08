import { appRoutes } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { AboutContext } from '@/components/providers/aboutProvider/AboutContext';
import Button from '@mui/material/Button';
import { useContext } from 'react';
import { Link } from 'react-router-dom';
import styles from './SettingsLinkedSection.module.css';

type AboutSettingsSectionProps = {
    className?: string;
};

const AboutSettingsSection = ({ className = '' }: AboutSettingsSectionProps) => {
    const { t } = useI18n();
    const serverVersion = useContext(AboutContext)?.version;

    return (
        <section className={`${styles.section} ${className}`}>
            <div className={styles.header}>
                <h2 className={styles.title}>{t('ABOUT')}</h2>
                <p className={styles.description}>{t('SETTINGS_ABOUT_DESCRIPTION')}</p>
            </div>
            <p className={styles.fact}>
                {t('ABOUT_RUNTIME_VERSION')}:{' '}
                {serverVersion ? serverVersion : t('SETTINGS_ABOUT_VERSION_UNKNOWN')}
            </p>
            <div className={styles.actions}>
                <Button component={Link} to={appRoutes.about} variant="outlined">
                    {t('SETTINGS_ABOUT_OPEN')}
                </Button>
            </div>
        </section>
    );
};

export default AboutSettingsSection;
