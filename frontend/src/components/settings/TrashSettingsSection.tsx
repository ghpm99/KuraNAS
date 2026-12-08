import { appRoutes } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import TrashRetentionField from '@/components/trash/TrashRetentionField';
import Button from '@mui/material/Button';
import { Link } from 'react-router-dom';
import styles from './SettingsLinkedSection.module.css';

type TrashSettingsSectionProps = {
    className?: string;
};

const TrashSettingsSection = ({ className = '' }: TrashSettingsSectionProps) => {
    const { t } = useI18n();

    return (
        <section className={`${styles.section} ${className}`}>
            <div className={styles.header}>
                <h2 className={styles.title}>{t('TRASH_PAGE_TITLE')}</h2>
                <p className={styles.description}>{t('TRASH_PAGE_DESCRIPTION')}</p>
            </div>
            <TrashRetentionField />
            <div className={styles.actions}>
                <Button component={Link} to={appRoutes.trash} variant="outlined">
                    {t('SETTINGS_TRASH_OPEN')}
                </Button>
            </div>
        </section>
    );
};

export default TrashSettingsSection;
