import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import FormControlLabel from '@mui/material/FormControlLabel';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import JobDetailLink from '@/components/jobs/JobDetailLink';
import ErrorState from '@/components/errorState/errorState';
import useBackupSettings, {
    backupStatusKey,
    isBackupPending,
    isBackupStatus,
} from './useBackupSettings';
import SettingsFactSlot from './SettingsFactSlot';
import styles from './BackupSettingsSection.module.css';
import TestPathAction from './TestPathAction';

type BackupSettingsSectionProps = {
    className?: string;
};

const BackupSettingsSection = ({ className = '' }: BackupSettingsSectionProps) => {
    const {
        t,
        form,
        statusQuery,
        pendingQuery,
        isLoading,
        isSaving,
        hasLoadError,
        loadErrorMessage,
        refetchSettings,
        hasUnsavedChanges,
        setField,
        handleSave,
    } = useBackupSettings();

    const sectionClassName = `${className} ${styles.section}`.trim();

    const renderSettingsForm = () => {
        if (isLoading) {
            return <CircularProgress size={20} aria-label={t('LOADING')} />;
        }
        if (hasLoadError || form === null) {
            return (
                <ErrorState
                    title={t('SETTINGS_BACKUP_LOAD_ERROR')}
                    backendMessage={loadErrorMessage}
                    onRetry={() => void refetchSettings()}
                />
            );
        }
        return (
            <>
                <FormControlLabel
                    control={
                        <Switch
                            checked={form.enabled}
                            onChange={(_, checked) => setField('enabled', checked)}
                            disabled={isSaving}
                        />
                    }
                    label={t('SETTINGS_BACKUP_ENABLED')}
                />
                <TextField
                    size="small"
                    fullWidth
                    label={t('SETTINGS_BACKUP_DESTINATION')}
                    value={form.destination_path}
                    onChange={(event) => setField('destination_path', event.target.value)}
                    disabled={isSaving}
                />
                <TestPathAction
                    path={form.destination_path}
                    kind="backup_destination"
                    isDisabled={isSaving}
                />
                <div className={styles.numbers}>
                    <TextField
                        size="small"
                        type="number"
                        label={t('SETTINGS_BACKUP_RETENTION_DAYS')}
                        value={String(form.retention_days)}
                        onChange={(event) => setField('retention_days', Number(event.target.value))}
                        disabled={isSaving}
                    />
                    <TextField
                        size="small"
                        type="number"
                        label={t('SETTINGS_BACKUP_INTERVAL_HOURS')}
                        value={String(form.interval_hours)}
                        onChange={(event) => setField('interval_hours', Number(event.target.value))}
                        disabled={isSaving}
                    />
                </div>
                <div className={styles.actions}>
                    <Button
                        variant="contained"
                        onClick={() => void handleSave()}
                        disabled={isSaving || !hasUnsavedChanges}
                    >
                        {t('SETTINGS_BACKUP_SAVE')}
                    </Button>
                </div>
            </>
        );
    };

    return (
        <section className={sectionClassName}>
            <div className={styles.header}>
                <h2 className={styles.title}>{t('SETTINGS_BACKUP_TITLE')}</h2>
                <p className={styles.description}>{t('SETTINGS_BACKUP_DESCRIPTION')}</p>
            </div>
            <div className={styles.statusBlock}>
                <SettingsFactSlot
                    query={statusQuery}
                    isValid={isBackupStatus}
                    fallbackErrorKey="SETTINGS_BACKUP_STATUS_ERROR"
                    isRetryable
                >
                    {(status) => {
                        const lastRunAt = status.ended_at ?? status.started_at;
                        return (
                            <>
                                {status.has_run ? (
                                    <Chip
                                        variant="outlined"
                                        label={`${t('SETTINGS_BACKUP_LAST_RUN')}: ${t(backupStatusKey(status.status))}${
                                            lastRunAt
                                                ? ` · ${new Date(lastRunAt).toLocaleString()}`
                                                : ''
                                        }`}
                                    />
                                ) : (
                                    <Chip
                                        variant="outlined"
                                        label={t('SETTINGS_BACKUP_NEVER_RAN')}
                                    />
                                )}
                                <JobDetailLink jobId={status.job_id} />
                                {status.last_error ? (
                                    <Alert severity="error">{status.last_error}</Alert>
                                ) : null}
                            </>
                        );
                    }}
                </SettingsFactSlot>
            </div>
            <div className={styles.summary}>
                <SettingsFactSlot
                    query={pendingQuery}
                    isValid={isBackupPending}
                    fallbackErrorKey="SETTINGS_BACKUP_PENDING_ERROR"
                    isRetryable
                >
                    {({ pending_files }) => (
                        <Chip
                            variant="outlined"
                            label={t('SETTINGS_BACKUP_PENDING_FILES', {
                                count: String(pending_files),
                            })}
                        />
                    )}
                </SettingsFactSlot>
            </div>
            {renderSettingsForm()}
            <Alert severity="info">{t('SETTINGS_BACKUP_HELP')}</Alert>
        </section>
    );
};

export default BackupSettingsSection;
