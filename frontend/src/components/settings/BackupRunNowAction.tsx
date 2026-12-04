import Button from '@mui/material/Button';
import useI18n from '@/components/i18n/provider/i18nContext';
import useBackupRunNow from './useBackupRunNow';

type BackupRunNowActionProps = {
    isRunInProgress: boolean;
};

const BackupRunNowAction = ({ isRunInProgress }: BackupRunNowActionProps) => {
    const { t } = useI18n();
    const { isRunning, runNow } = useBackupRunNow();

    return (
        <Button variant="outlined" onClick={runNow} disabled={isRunning || isRunInProgress}>
            {t('SETTINGS_BACKUP_RUN_NOW')}
        </Button>
    );
};

export default BackupRunNowAction;
