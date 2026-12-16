import Alert from '@mui/material/Alert';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import FormControlLabel from '@mui/material/FormControlLabel';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import JobDetailLink from '@/components/jobs/JobDetailLink';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import { useFormatRelativeDate } from '@/shared/hooks/useFormatRelativeDate';
import ErrorState from '@/components/errorState/errorState';
import useBackupSettings, {
    backupStatusKey,
    isBackupPending,
    isBackupStatus,
} from './useBackupSettings';
import SettingsFactSlot from './SettingsFactSlot';
import StorageRunReportBlock from './StorageRunReportBlock';
import styles from './BackupSettingsSection.module.css';
import BackupRecoveryHelp from './BackupRecoveryHelp';
import BackupRunNowAction from './BackupRunNowAction';
import { isRunInProgress } from './runStatusPolling';
import TestPathAction from './TestPathAction';
import {
    isIntervalHoursValid,
    isRetentionDaysValid,
    maxIntervalHours,
    maxRetentionDays,
    minIntervalHours,
    minRetentionDays,
} from './backupSettingsRanges';
import SettingsFieldError from './SettingsFieldError';
import SettingsSaveStatus from './SettingsSaveStatus';
import { inputTextFromNumber, numberFromInput } from './wholeNumberRange';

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
        hasLoadError,
        loadErrorMessage,
        refetchSettings,
        saveStatus,
        sectionError,
        getFieldError,
        changeField,
        changeTextField,
        flushPendingValues,
        lastRunReportQuery,
    } = useBackupSettings();

    const appLanguageTag = useAppLanguageTag();
    const formatRelativeDate = useFormatRelativeDate();
    const isBackupRunInProgress =
        isBackupStatus(statusQuery.data) && isRunInProgress(statusQuery.data.status);
    const sectionClassName = `${className} ${styles.section}`.trim();

    const rangeFieldProps = (
        isValid: boolean,
        serverMessage: string | undefined,
        min: number,
        max: number
    ) => ({
        error: !isValid || serverMessage !== undefined,
        helperText:
            serverMessage ??
            (isValid
                ? undefined
                : t('SETTINGS_NUMBER_OUT_OF_RANGE', { min: String(min), max: String(max) })),
        slotProps: { htmlInput: { min, max } },
    });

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
                            onChange={(_, checked) => changeField('enabled', checked)}
                        />
                    }
                    label={t('SETTINGS_BACKUP_ENABLED')}
                />
                <TextField
                    size="small"
                    fullWidth
                    label={t('SETTINGS_BACKUP_DESTINATION')}
                    value={form.destination_path}
                    onChange={(event) => changeTextField('destination_path', event.target.value)}
                    onBlur={flushPendingValues}
                    error={getFieldError('destination_path') !== undefined}
                    helperText={getFieldError('destination_path')}
                />
                <TestPathAction path={form.destination_path} kind="backup_destination" />
                <div className={styles.numbers}>
                    <TextField
                        size="small"
                        type="number"
                        label={t('SETTINGS_BACKUP_RETENTION_DAYS')}
                        value={inputTextFromNumber(form.retention_days)}
                        onChange={(event) =>
                            changeTextField('retention_days', numberFromInput(event.target.value))
                        }
                        onBlur={flushPendingValues}
                        {...rangeFieldProps(
                            isRetentionDaysValid(form.retention_days),
                            getFieldError('retention_days'),
                            minRetentionDays,
                            maxRetentionDays
                        )}
                    />
                    <TextField
                        size="small"
                        type="number"
                        label={t('SETTINGS_BACKUP_INTERVAL_HOURS')}
                        value={inputTextFromNumber(form.interval_hours)}
                        onChange={(event) =>
                            changeTextField('interval_hours', numberFromInput(event.target.value))
                        }
                        onBlur={flushPendingValues}
                        {...rangeFieldProps(
                            isIntervalHoursValid(form.interval_hours),
                            getFieldError('interval_hours'),
                            minIntervalHours,
                            maxIntervalHours
                        )}
                    />
                </div>
                <SettingsFieldError message={sectionError} />
            </>
        );
    };

    return (
        <section className={sectionClassName}>
            <div className={styles.header}>
                <div className={styles.titleRow}>
                    <h2 className={styles.title}>{t('SETTINGS_BACKUP_TITLE')}</h2>
                    {form === null ? null : <SettingsSaveStatus status={saveStatus} />}
                </div>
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
                        const lastRunLabel = formatRelativeDate(
                            status.ended_at ?? status.started_at ?? undefined
                        );
                        return (
                            <>
                                {status.has_run ? (
                                    <Chip
                                        variant="outlined"
                                        label={`${t('SETTINGS_BACKUP_LAST_RUN')}: ${t(backupStatusKey(status.status))}${
                                            lastRunLabel ? ` · ${lastRunLabel}` : ''
                                        }`}
                                    />
                                ) : (
                                    <Chip
                                        variant="outlined"
                                        label={t('SETTINGS_BACKUP_NEVER_RAN')}
                                    />
                                )}
                                {status.next_run_at ? (
                                    <Chip
                                        variant="outlined"
                                        label={t('SETTINGS_RUN_REPORT_NEXT_RUN', {
                                            date: formatDateTime(
                                                status.next_run_at,
                                                appLanguageTag
                                            ),
                                        })}
                                    />
                                ) : null}
                                <JobDetailLink jobId={status.job_id} />
                                {status.last_error ? (
                                    <Alert severity="error">{status.last_error}</Alert>
                                ) : null}
                            </>
                        );
                    }}
                </SettingsFactSlot>
                <BackupRunNowAction isRunInProgress={isBackupRunInProgress} />
                <StorageRunReportBlock query={lastRunReportQuery} kind="backup" />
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
            <BackupRecoveryHelp
                destinationPath={form?.destination_path}
                retentionDays={form?.retention_days}
            />
        </section>
    );
};

export default BackupSettingsSection;
