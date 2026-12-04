import Alert from '@mui/material/Alert';
import AlertTitle from '@mui/material/AlertTitle';
import useI18n from '@/components/i18n/provider/i18nContext';
import { backupRecoveryPathsFor } from './backupRecoveryPaths';
import styles from './BackupRecoveryHelp.module.css';

type BackupRecoveryHelpProps = {
    destinationPath?: string;
    retentionDays?: number;
};

const BackupRecoveryHelp = ({ destinationPath, retentionDays }: BackupRecoveryHelpProps) => {
    const { t } = useI18n();
    const configuredDestination = destinationPath?.trim() ?? '';
    const destinationLabel =
        configuredDestination || t('SETTINGS_BACKUP_RECOVERY_DESTINATION_PLACEHOLDER');
    const { currentCopiesPath, versionsPath } = backupRecoveryPathsFor(
        destinationLabel,
        t('SETTINGS_BACKUP_RECOVERY_ROOT_PLACEHOLDER'),
        t('SETTINGS_BACKUP_RECOVERY_STAMP_PLACEHOLDER')
    );
    const hasKnownRetention = typeof retentionDays === 'number' && Number.isFinite(retentionDays);

    return (
        <Alert severity="info">
            <AlertTitle>{t('SETTINGS_BACKUP_RECOVERY_TITLE')}</AlertTitle>
            <ol className={styles.steps}>
                <li>
                    {t('SETTINGS_BACKUP_RECOVERY_STEP_OPEN', { destination: destinationLabel })}
                </li>
                <li>{t('SETTINGS_BACKUP_RECOVERY_STEP_CURRENT', { path: currentCopiesPath })}</li>
                <li>
                    {t('SETTINGS_BACKUP_RECOVERY_STEP_VERSIONS', { path: versionsPath })}
                    {hasKnownRetention
                        ? ` ${t('SETTINGS_BACKUP_RECOVERY_RETENTION', { days: String(retentionDays) })}`
                        : ''}
                </li>
                <li>{t('SETTINGS_BACKUP_RECOVERY_STEP_COPY_BACK')}</li>
            </ol>
            <p className={styles.note}>{t('SETTINGS_BACKUP_RECOVERY_DESTINATION_NOTE')}</p>
        </Alert>
    );
};

export default BackupRecoveryHelp;
