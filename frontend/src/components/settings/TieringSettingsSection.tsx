import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import FormControlLabel from '@mui/material/FormControlLabel';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import JobDetailLink from '@/components/jobs/JobDetailLink';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import { formatRelativeDate } from '@/shared/utils/formatRelativeDate';
import { formatSize } from '@/utils';
import ErrorState from '@/components/errorState/errorState';
import useTieringSettings, {
    isTieringStatus,
    isTieringUsage,
    tieringStatusKey,
} from './useTieringSettings';
import SettingsFactSlot from './SettingsFactSlot';
import StorageRunReportBlock from './StorageRunReportBlock';
import styles from './TieringSettingsSection.module.css';
import TestPathAction from './TestPathAction';
import {
    BYTES_PER_MIB,
    bytesToMib,
    isIntervalHoursValid,
    isMinAgeDaysValid,
    isMinSizeMibValid,
    maxIntervalHours,
    maxMinAgeDays,
    maxMinSizeMib,
    minIntervalHours,
    minMinAgeDays,
    minMinSizeMib,
} from './tieringSettingsRanges';
import { inputTextFromNumber, numberFromInput } from './wholeNumberRange';

type TieringSettingsSectionProps = {
    className?: string;
};

const TieringSettingsSection = ({ className = '' }: TieringSettingsSectionProps) => {
    const {
        t,
        form,
        statusQuery,
        usageQuery,
        isLoading,
        isSaving,
        hasLoadError,
        loadErrorMessage,
        refetchSettings,
        hasUnsavedChanges,
        isFormValid,
        serverFieldErrors,
        setField,
        handleSave,
        lastRunReportQuery,
    } = useTieringSettings();

    const appLanguageTag = useAppLanguageTag();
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
                    title={t('SETTINGS_TIERING_LOAD_ERROR')}
                    backendMessage={loadErrorMessage}
                    onRetry={() => void refetchSettings()}
                />
            );
        }
        const minSizeMib = bytesToMib(form.min_size_bytes);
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
                    label={t('SETTINGS_TIERING_ENABLED')}
                />
                <TextField
                    size="small"
                    fullWidth
                    label={t('SETTINGS_TIERING_COLD_DIR')}
                    value={form.cold_dir_path}
                    onChange={(event) => setField('cold_dir_path', event.target.value)}
                    disabled={isSaving}
                />
                <TestPathAction path={form.cold_dir_path} kind="cold_tier" isDisabled={isSaving} />
                <div className={styles.numbers}>
                    <TextField
                        size="small"
                        type="number"
                        label={t('SETTINGS_TIERING_MIN_AGE_DAYS')}
                        value={inputTextFromNumber(form.min_age_days)}
                        onChange={(event) =>
                            setField('min_age_days', numberFromInput(event.target.value))
                        }
                        disabled={isSaving}
                        {...rangeFieldProps(
                            isMinAgeDaysValid(form.min_age_days),
                            serverFieldErrors.min_age_days,
                            minMinAgeDays,
                            maxMinAgeDays
                        )}
                    />
                    <TextField
                        size="small"
                        type="number"
                        label={t('SETTINGS_TIERING_MIN_SIZE_MIB')}
                        value={inputTextFromNumber(minSizeMib)}
                        onChange={(event) =>
                            setField(
                                'min_size_bytes',
                                numberFromInput(event.target.value) * BYTES_PER_MIB
                            )
                        }
                        disabled={isSaving}
                        {...rangeFieldProps(
                            isMinSizeMibValid(minSizeMib),
                            serverFieldErrors.min_size_bytes,
                            minMinSizeMib,
                            maxMinSizeMib
                        )}
                    />
                    <TextField
                        size="small"
                        type="number"
                        label={t('SETTINGS_TIERING_INTERVAL_HOURS')}
                        value={inputTextFromNumber(form.interval_hours)}
                        onChange={(event) =>
                            setField('interval_hours', numberFromInput(event.target.value))
                        }
                        disabled={isSaving}
                        {...rangeFieldProps(
                            isIntervalHoursValid(form.interval_hours),
                            serverFieldErrors.interval_hours,
                            minIntervalHours,
                            maxIntervalHours
                        )}
                    />
                </div>
                <div className={styles.actions}>
                    <Button
                        variant="contained"
                        onClick={() => void handleSave()}
                        disabled={isSaving || !hasUnsavedChanges || !isFormValid}
                    >
                        {t('SETTINGS_TIERING_SAVE')}
                    </Button>
                </div>
            </>
        );
    };

    return (
        <section className={sectionClassName}>
            <div className={styles.header}>
                <h2 className={styles.title}>{t('SETTINGS_TIERING_TITLE')}</h2>
                <p className={styles.description}>{t('SETTINGS_TIERING_DESCRIPTION')}</p>
            </div>
            <div className={styles.statusBlock}>
                <SettingsFactSlot
                    query={statusQuery}
                    isValid={isTieringStatus}
                    fallbackErrorKey="SETTINGS_TIERING_STATUS_ERROR"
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
                                        label={`${t('SETTINGS_TIERING_LAST_RUN')}: ${t(tieringStatusKey(status.status))}${
                                            lastRunLabel ? ` · ${lastRunLabel}` : ''
                                        }`}
                                    />
                                ) : (
                                    <Chip
                                        variant="outlined"
                                        label={t('SETTINGS_TIERING_NEVER_RAN')}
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
                <StorageRunReportBlock query={lastRunReportQuery} kind="tiering" />
            </div>
            <div className={styles.summary}>
                <SettingsFactSlot
                    query={usageQuery}
                    isValid={isTieringUsage}
                    fallbackErrorKey="SETTINGS_TIERING_USAGE_ERROR"
                    isRetryable
                >
                    {(usage) => (
                        <>
                            <Chip
                                variant="outlined"
                                label={t('SETTINGS_TIERING_HOT_USAGE', {
                                    count: String(usage.hot_files),
                                    size: formatSize(usage.hot_bytes),
                                })}
                            />
                            <Chip
                                variant="outlined"
                                label={t('SETTINGS_TIERING_COLD_USAGE', {
                                    count: String(usage.cold_files),
                                    size: formatSize(usage.cold_bytes),
                                })}
                            />
                        </>
                    )}
                </SettingsFactSlot>
            </div>
            {renderSettingsForm()}
            <Alert severity="info">{t('SETTINGS_TIERING_HELP')}</Alert>
        </section>
    );
};

export default TieringSettingsSection;
