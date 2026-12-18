import Button from '@mui/material/Button';
import CircularProgress from '@mui/material/CircularProgress';
import FormControlLabel from '@mui/material/FormControlLabel';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import AutoShutdownLastRun from './AutoShutdownLastRun';
import SettingsFieldError from './SettingsFieldError';
import SettingsSaveStatus from './SettingsSaveStatus';
import SettingsSectionLoadError from './SettingsSectionLoadError';
import useAutoShutdownSettings from './useAutoShutdownSettings';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import {
    isGracePeriodInRange,
    maxGracePeriodSeconds,
    minGracePeriodSeconds,
} from './autoShutdownGraceRange';
import { inputTextFromNumber, numberFromInput } from './wholeNumberRange';
import styles from './AutoShutdownSettingsSection.module.css';

type AutoShutdownSettingsSectionProps = {
    className?: string;
};

const AutoShutdownSettingsSection = ({ className = '' }: AutoShutdownSettingsSectionProps) => {
    const {
        t,
        form,
        nextRunAt,
        suggestion,
        isLoading,
        isSuggesting,
        hasError,
        loadError,
        retryLoad,
        saveStatus,
        sectionError,
        getFieldError,
        changeField,
        changeTextField,
        flushPendingValues,
        handleSuggest,
    } = useAutoShutdownSettings();

    const appLanguageTag = useAppLanguageTag();
    const nextExecution = formatDateTime(nextRunAt ?? undefined, appLanguageTag);
    const sectionClassName = `${className} ${styles.section}`.trim();

    if (isLoading || hasError || form === null) {
        return (
            <section className={sectionClassName}>
                <div className={styles.header}>
                    <h2 className={styles.title}>{t('SETTINGS_AUTO_SHUTDOWN_TITLE')}</h2>
                    <p className={styles.description}>{t('SETTINGS_AUTO_SHUTDOWN_DESCRIPTION')}</p>
                </div>
                {hasError ? (
                    <SettingsSectionLoadError
                        error={loadError}
                        fallbackMessageKey="SETTINGS_AUTO_SHUTDOWN_LOAD_ERROR"
                        onRetry={retryLoad}
                    />
                ) : (
                    <CircularProgress size={20} />
                )}
            </section>
        );
    }

    const isGracePeriodInvalid = !isGracePeriodInRange(form.grace_period_seconds);
    const timeError = getFieldError('time');
    const gracePeriodError = getFieldError('grace_period_seconds');

    return (
        <section className={sectionClassName}>
            <div className={styles.header}>
                <div className={styles.titleRow}>
                    <h2 className={styles.title}>{t('SETTINGS_AUTO_SHUTDOWN_TITLE')}</h2>
                    <SettingsSaveStatus status={saveStatus} />
                </div>
                <p className={styles.description}>{t('SETTINGS_AUTO_SHUTDOWN_DESCRIPTION')}</p>
            </div>
            <FormControlLabel
                control={
                    <Switch
                        checked={form.enabled}
                        onChange={(_, checked) => changeField('enabled', checked)}
                    />
                }
                label={t('SETTINGS_AUTO_SHUTDOWN_ENABLE_LABEL')}
            />
            <div className={styles.fields}>
                <TextField
                    size="small"
                    type="time"
                    label={t('SETTINGS_AUTO_SHUTDOWN_TIME_LABEL')}
                    value={form.time}
                    onChange={(event) => changeTextField('time', event.target.value)}
                    onBlur={flushPendingValues}
                    error={timeError !== undefined}
                    helperText={timeError}
                    disabled={!form.enabled}
                    slotProps={{
                        inputLabel: { shrink: true },
                    }}
                />
                <TextField
                    size="small"
                    type="number"
                    label={t('SETTINGS_AUTO_SHUTDOWN_GRACE_LABEL')}
                    error={isGracePeriodInvalid || gracePeriodError !== undefined}
                    helperText={
                        gracePeriodError ??
                        (isGracePeriodInvalid
                            ? t('SETTINGS_AUTO_SHUTDOWN_GRACE_INVALID', {
                                  min: String(minGracePeriodSeconds),
                                  max: String(maxGracePeriodSeconds),
                              })
                            : t('SETTINGS_AUTO_SHUTDOWN_GRACE_HELPER'))
                    }
                    slotProps={{
                        htmlInput: { min: minGracePeriodSeconds, max: maxGracePeriodSeconds },
                    }}
                    value={inputTextFromNumber(form.grace_period_seconds)}
                    onChange={(event) =>
                        changeTextField(
                            'grace_period_seconds',
                            numberFromInput(event.target.value)
                        )
                    }
                    onBlur={flushPendingValues}
                    disabled={!form.enabled}
                />
            </div>
            <p className={styles.description}>{t('SETTINGS_AUTO_SHUTDOWN_WARNING_NOTICE')}</p>
            <p className={styles.description}>
                {nextExecution
                    ? t('SETTINGS_AUTO_SHUTDOWN_NEXT_RUN', {
                          dateTime: nextExecution,
                      })
                    : t('SETTINGS_AUTO_SHUTDOWN_NEXT_RUN_NONE')}
            </p>
            <AutoShutdownLastRun scheduleVersion={nextRunAt} />
            <div className={styles.suggestRow}>
                <Button
                    variant="outlined"
                    onClick={() => void handleSuggest()}
                    disabled={isSuggesting}
                >
                    {t('SETTINGS_AUTO_SHUTDOWN_SUGGEST_BUTTON')}
                </Button>
                {suggestion ? (
                    <p className={styles.suggestHint}>
                        {suggestion.available
                            ? t('SETTINGS_AUTO_SHUTDOWN_SUGGESTION', {
                                  time: suggestion.time,
                                  count: String(suggestion.sample_size),
                              })
                            : t('SETTINGS_AUTO_SHUTDOWN_SUGGESTION_EMPTY')}
                    </p>
                ) : null}
            </div>
            <SettingsFieldError message={sectionError} />
        </section>
    );
};

export default AutoShutdownSettingsSection;
